package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	dockerContainerLabelName        = "org.opencontainers.image.title"
	dockerContainerLabelURL         = "org.opencontainers.image.url"
	dockerContainerLabelDescription = "org.opencontainers.image.description"

	dockerContainerLabelIcon    = "org.opencontainers.image.icon"
	dockerContainerLabelID      = "org.opencontainers.image.id"
	dockerContainerLabelParent  = "org.opencontainers.image.parent"
	dockerContainerLabelHide    = "org.opencontainers.image.hide"
	dockerContainerLabelSameTab = "org.opencontainers.image.same-tab"
)

const (
	dockerContainerStateIconOK     = "ok"
	dockerContainerStateIconPaused = "paused"
	dockerContainerStateIconWarn   = "warn"
	dockerContainerStateIconOther  = "other"
)

var dockerContainerStateIconPriorities = map[string]int{
	dockerContainerStateIconWarn:   0,
	dockerContainerStateIconOther:  1,
	dockerContainerStateIconPaused: 2,
	dockerContainerStateIconOK:     3,
}

type dockerContainerJsonResponse struct {
	Names  []string          `json:"Names"`
	Image  string            `json:"Image"`
	State  string            `json:"State"`
	Status string            `json:"Status"`
	Labels map[string]string `json:"Labels"`
}

func (c *dockerContainerJsonResponse) getLabel(key, def string) string {
	if v, ok := c.Labels[key]; ok && v != "" {
		return v
	}
	return def
}

type containerInfoList []ContainerInfo

func (c containerInfoList) sortByStateIconThenTitle() {
	p := &dockerContainerStateIconPriorities
	sort.SliceStable(c, func(a, b int) bool {
		if c[a].StateIcon != c[b].StateIcon {
			return (*p)[c[a].StateIcon] < (*p)[c[b].StateIcon]
		}
		return strings.ToLower(c[a].Name) < strings.ToLower(c[b].Name)
	})
}

func fetchDockerContainers(socketPath string, hideByDefault bool, runningOnly bool, formatNames bool) (containerInfoList, error) {
	apiContainers, err := fetchDockerContainersFromSource(socketPath, runningOnly)
	if err != nil {
		return nil, fmt.Errorf("fetching containers from source: %w", err)
	}

	parents, childrenMap := groupDockerContainerChildren(apiContainers, hideByDefault)
	resultContainers := make(containerInfoList, 0, len(parents))

	for i := range parents {
		parent := &parents[i]

		dc := ContainerInfo{
			Name:        deriveDockerContainerName(parent, formatNames),
			URL:         parent.getLabel(dockerContainerLabelURL, ""),
			Description: parent.getLabel(dockerContainerLabelDescription, ""),
			SameTab:     parent.getLabel(dockerContainerLabelSameTab, "false") == "true",
			Image:       parent.Image,
			State:       strings.ToLower(parent.State),
			StateText:   strings.ToLower(parent.Status),
			IconURL:     parent.getLabel(dockerContainerLabelIcon, "brand-docker"),
		}

		if idValue := parent.getLabel(dockerContainerLabelID, ""); idValue != "" {
			if children, ok := childrenMap[idValue]; ok {
				for j := range children {
					child := &children[j]
					dc.Children = append(dc.Children, ContainerInfo{
						Name:      deriveDockerContainerName(child, formatNames),
						StateText: child.Status,
						StateIcon: dockerContainerStateToStateIcon(strings.ToLower(child.State)),
					})
				}
			}
		}

		stateIconSupersededByChild := false
		for k := range dc.Children {
			if dc.Children[k].StateIcon == dockerContainerStateIconWarn {
				dc.StateIcon = dockerContainerStateIconWarn
				stateIconSupersededByChild = true
				break
			}
		}
		if !stateIconSupersededByChild {
			dc.StateIcon = dockerContainerStateToStateIcon(dc.State)
		}

		resultContainers = append(resultContainers, dc)
	}
	resultContainers.sortByStateIconThenTitle()
	return resultContainers, nil
}

func deriveDockerContainerName(container *dockerContainerJsonResponse, formatNames bool) string {
	if v := container.getLabel(dockerContainerLabelName, ""); v != "" {
		return v
	}
	if len(container.Names) == 0 || container.Names[0] == "" {
		return "n/a"
	}
	name := strings.TrimPrefix(container.Names[0], "/")
	if formatNames {
		name = strings.ReplaceAll(name, "_", " ")
		name = strings.ReplaceAll(name, "-", " ")
		return strings.Title(strings.ToLower(name))
	}
	return name
}

func dockerContainerStateToStateIcon(state string) string {
	switch state {
	case "running":
		return dockerContainerStateIconOK
	case "paused":
		return dockerContainerStateIconPaused
	case "exited", "restarting", "dead":
		return dockerContainerStateIconWarn
	default:
		return dockerContainerStateIconOther
	}
}

func groupDockerContainerChildren(containers []dockerContainerJsonResponse, hideByDefault bool) ([]dockerContainerJsonResponse, map[string][]dockerContainerJsonResponse) {
	parents := make([]dockerContainerJsonResponse, 0, len(containers))
	children := make(map[string][]dockerContainerJsonResponse)

	for i := range containers {
		container := &containers[i]
		hideLabel := container.getLabel(dockerContainerLabelHide, "")
		isHidden := hideByDefault
		if hideLabel != "" {
			isHidden = hideLabel == "true"
		}
		if isHidden {
			continue
		}

		parentLabel := container.getLabel(dockerContainerLabelParent, "")
		if parentLabel != "" {
			children[parentLabel] = append(children[parentLabel], *container)
		} else {
			parents = append(parents, *container)
		}
	}
	return parents, children
}

func fetchDockerContainersFromSource(source string, runningOnly bool) ([]dockerContainerJsonResponse, error) {
	var hostname string
	var client *http.Client

	if strings.HasPrefix(source, "tcp://") || strings.HasPrefix(source, "http://") {
		parsed, err := url.Parse(source)
		if err != nil {
			return nil, fmt.Errorf("parsing URL: %w", err)
		}
		client = &http.Client{}
		hostname = parsed.Host
	} else {
		hostname = "docker"
		client = &http.Client{
			Transport: &http.Transport{
				DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
					return net.Dial("unix", source)
				},
			},
		}
	}

	fetchAllQuery := "true"
	if runningOnly {
		fetchAllQuery = "false"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	requestURL := fmt.Sprintf("http://%s/containers/json?all=%s", hostname, fetchAllQuery)
	request, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("sending request to socket: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("non-200 response status from Docker socket: %s", response.Status)
	}

	var containers []dockerContainerJsonResponse
	if err := json.NewDecoder(response.Body).Decode(&containers); err != nil {
		return nil, fmt.Errorf("decoding response from Docker socket: %w", err)
	}

	return containers, nil
}
