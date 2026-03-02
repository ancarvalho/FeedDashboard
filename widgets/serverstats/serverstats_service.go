package serverstats

import (
	"context"
	"encoding/json"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const ServerStatsWidgetTypeString = "server_stats"

var ServerStatsMeta = models.WidgetServiceMeta{
	TypeString:            ServerStatsWidgetTypeString,
	DisplayName:           "Server Stats",
	Description:           "Monitors CPU, RAM, and disk usage for local or remote servers.",
	DataType:              reflect.TypeOf(ServerStatsData{}),
	ServiceFactory:        func() models.WidgetActor { return &ServerStatsService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "device-desktop-analytics",
	StylesheetPath:        "serverstats/serverstats.css",
}

func init() {
	models.RegisterWidgetType(ServerStatsMeta)
}

type ServerStatsService struct {
	app.BaseActor
	Data ServerStatsData
}

func (s *ServerStatsService) GetMeta() models.WidgetServiceMeta { return ServerStatsMeta }

// --- Actor Implementation ---

func (s *ServerStatsService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, ServerStatsMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(ServerStatsData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *ServerStatsService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(ServerStatsData); ok {
			renderData = d
		}
	}
	return ServerStatsWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *ServerStatsService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *ServerStatsService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Msg("Polling server stats...")
	serverConfigs, err := parseServersConfig(s.Data.ServersText)
	if err != nil {
		s.Data.FetchError = fmt.Sprintf("Config parse error: %v", err)
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	processor := func(ctx context.Context, index int, cfg ServerConfig) (ServerInfo, error) {
		if cfg.Type == "local" {
			info, errs := Collect(cfg.SystemInfoRequest)
			if len(errs) > 0 {
				s.Logger.Warn().Interface("errors", errs).Msg("Errors getting local system info")
			}
			return ServerInfo{
				Name:        cfg.Name,
				HideSwap:    cfg.HideSwap,
				IsReachable: true,
				Info:        info,
			}, nil
		}

		// Remote server
		info, err := fetchRemoteServerInfo(ctx, &cfg)
		result := ServerInfo{
			Name:        cfg.Name,
			HideSwap:    cfg.HideSwap,
			IsReachable: err == nil,
			Info:        info,
		}
		if err != nil {
			s.Logger.Warn().Err(err).Str("url", cfg.URL).Msg("Failed to fetch remote server info")
			if result.Info == nil {
				result.Info = &SystemInfo{Hostname: cfg.Name}
			}
		}
		return result, nil
	}

	results, _ := utils.NewParallelManager[ServerConfig, ServerInfo]().
		WithInputs(serverConfigs).
		WithProcessor(processor).
		Execute(ctx)

	s.Data.Results = results
	s.Data.FetchError = ""
	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func parseServersConfig(configText string) ([]ServerConfig, error) {
	lines := strings.Split(strings.ReplaceAll(configText, "\r\n", "\n"), "\n")
	var configs []ServerConfig
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ";")
		config := ServerConfig{
			TimeoutSeconds: 5, // Increased default timeout
			SystemInfoRequest: &SystemInfoRequest{
				Mountpoints: make(map[string]MointpointRequest),
			},
		}

		for _, part := range parts {
			part = strings.TrimSpace(part)
			kv := strings.SplitN(part, ":", 2)
			if len(kv) != 2 {
				return nil, fmt.Errorf("line %d: invalid format, expected key:value, got '%s'", i+1, part)
			}
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])

			switch key {
			case "type":
				config.Type = value
			case "name":
				config.Name = value
			case "url":
				config.URL = strings.TrimRight(value, "/")
			case "token":
				config.Token = value
			case "hide-swap":
				config.HideSwap, _ = strconv.ParseBool(value)
			case "timeout":
				if v, err := strconv.Atoi(value); err == nil && v > 0 {
					config.TimeoutSeconds = v
				}
			case "hide-mountpoints-by-default":
				config.SystemInfoRequest.HideMountpointsByDefault, _ = strconv.ParseBool(value)
			case "mount":
				mountParts := strings.Split(value, ",")
				if len(mountParts) == 0 || strings.TrimSpace(mountParts[0]) == "" {
					return nil, fmt.Errorf("line %d: 'mount' property must have a path (e.g., 'mount:/')", i+1)
				}
				path := strings.TrimSpace(mountParts[0])
				mountReq := MointpointRequest{}

				for _, propPart := range mountParts[1:] {
					propKv := strings.SplitN(propPart, ":", 2)
					if len(propKv) != 2 {
						continue
					}
					propKey := strings.TrimSpace(propKv[0])
					propVal := strings.TrimSpace(propKv[1])

					switch propKey {
					case "name":
						mountReq.Name = propVal
					case "hide":
						hideVal, err := strconv.ParseBool(propVal)
						if err == nil {
							mountReq.Hide = &hideVal
						}
					}
				}
				config.SystemInfoRequest.Mountpoints[path] = mountReq
			case "cpu-temp-sensor":
				config.SystemInfoRequest.CPUTempSensor = value
			}
		}

		if config.Type == "" {
			return nil, fmt.Errorf("line %d: 'type' is a required field (e.g., type:local or type:remote)", i+1)
		}
		if config.Type == "remote" && config.URL == "" {
			return nil, fmt.Errorf("line %d: 'url' is required for remote servers", i+1)
		}
		configs = append(configs, config)
	}
	return configs, nil
}

func fetchRemoteServerInfo(ctx context.Context, cfg *ServerConfig) (*SystemInfo, error) {
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	
	req, err := http.NewRequestWithContext(ctx, "GET", cfg.URL+"/api/sysinfo/all", nil)
	if err != nil {
		return nil, err
	}
	if cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
	}

	decoder := func(index int, resp *http.Response) (*SystemInfo, error) {
		var info SystemInfo
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			return nil, err
		}
		return &info, nil
	}

	return utils.NewParallelRequestManager[*SystemInfo, *SystemInfo]().
		WithRequest(req).
		WithDecoder(decoder).
		WithClient(&http.Client{Timeout: timeout}).
		ExecuteSingle(ctx)
}

func getInitialData() any {
	defaultConfig := `
	# Each server on a new line; properties separated by semicolons.
	#
	# Server Properties:
	#   type: local | remote  (required)
	#   name: <string>         (optional, display name)
	#   url: <http://...>      (required for remote)
	#   token: <string>        (optional for remote)
	#   hide-swap: true|false  (optional, default false)
	#   hide-mountpoints-by-default: true|false (optional, default false)
	#   mount: <path>, name:<name>, hide:<bool> (optional, repeatable)
	type:local; name:This Machine; hide-mountpoints-by-default:true; mount:/:, name:Root, hide:false
	# type:remote; name:Web Server; url:http://example.com; token:secret; hide-mountpoints-by-default:true; mount:/var/www, name:Web Root, hide:false
	`
	return ServerStatsData{ServersText: defaultConfig}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(ServerStatsData)
	return []models.FormField{
		{
			Name:         "servers_text",
			Label:        "Servers Configuration",
			Type:         "textarea",
			Rows:         10,
			Required:     true,
			DefaultValue: d.ServersText,
			HelpText:     "One server per line. Properties are key:value pairs separated by semicolons.",
		},
	}
}

var _ models.WidgetActor = (*ServerStatsService)(nil)
