package monitor

// NO_GENERATE_APPLY_CONFIG

import (
	"bufio"
	"context"
	"errors"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const MonitorWidgetTypeString = "monitor"

var MonitorMeta = models.WidgetServiceMeta{
	TypeString:            MonitorWidgetTypeString,
	DisplayName:           "Site Monitor",
	Description:           "Checks the status and response time of websites.",
	DataType:              reflect.TypeOf(MonitorData{}),
	ServiceFactory:        func() models.WidgetActor { return &MonitorService{} },
	ConfigFieldsFn:        getConfigurationFields,
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 5 * time.Minute,
	DefaultGridColSpan:    1,
	IconName:              "activity",
	StylesheetPath:        "monitor/monitor.css",
}

func init() {
	models.RegisterWidgetType(MonitorMeta)
}

type MonitorService struct {
	app.BaseActor
	Data MonitorData
}

func (s *MonitorService) GetMeta() models.WidgetServiceMeta { return MonitorMeta }

// --- Actor Implementation ---

func (s *MonitorService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, MonitorMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(MonitorData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *MonitorService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(MonitorData); ok {
			renderData = d
		}
	}
	return MonitorWidgetTemplate(s.Config.ID, renderData), nil
}

func (s *MonitorService) ApplySpecificConfig(ctx context.Context, formData map[string]string) error {
	s.Data.Style = formData["style"]
	s.Data.ShowFailingOnly = formData["show_failing_only"] == "true" || formData["show_failing_only"] == "on"

	sitesText := formData["sites"]
	s.Data.SitesText = sitesText

	sites, err := parseSitesFromDelimitedText(sitesText)
	if err != nil {
		return err
	}
	s.Data.Sites = sites

	return s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
}

func (s *MonitorService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *MonitorService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Info().Str("widget_id", s.Config.ID).Msg("Checking sites")

	requests := make([]*http.Request, len(s.Data.Sites))
	for i, site := range s.Data.Sites {
		checkURL := site.URL
		if site.CheckURL != "" {
			checkURL = site.CheckURL
		}
		req, err := http.NewRequest(http.MethodGet, checkURL, nil)
		if err != nil {
			s.Logger.Err(err).Str("url", checkURL).Msg("Failed to create request")
			continue // Skip invalid URLs
		}
		if site.BasicAuthUser != "" || site.BasicAuthPass != "" {
			req.SetBasicAuth(site.BasicAuthUser, site.BasicAuthPass)
		}
		requests[i] = req
	}

	processor := func(parentCtx context.Context, index int, req *http.Request) (SiteStatus, error) {
		if req == nil {
			return SiteStatus{ConfigIndex: index, Error: "Invalid Request"}, nil
		}
		site := s.Data.Sites[index]
		timeout := time.Duration(site.TimeoutSeconds) * time.Second
		if timeout <= 0 {
			timeout = 5 * time.Second
		}

		ctx, cancel := context.WithTimeout(parentCtx, timeout)
		defer cancel()

		req = req.Clone(ctx)

		start := time.Now()
		resp, err := http.DefaultClient.Do(req)
		responseTime := time.Since(start)
		status := SiteStatus{ConfigIndex: index, ResponseTime: responseTime}

		if err != nil {
			status.Error = err.Error()
			if errors.Is(err, context.DeadlineExceeded) {
				status.TimedOut = true
			}
			return status, nil
		}
		defer resp.Body.Close()
		status.StatusCode = resp.StatusCode

		return status, nil
	}

	statuses, errs := utils.NewParallelManager[*http.Request, SiteStatus]().WithInputs(requests).WithProcessor(processor).Execute(ctx)

	s.Data.HasFailing = false
	for i := range statuses {
		status := &statuses[i]
		if errs[i] != nil {
			status.Error = errs[i].Error()
		}

		site := &s.Data.Sites[status.ConfigIndex]
		status.StatusStyle = statusCodeToStyle(status.StatusCode, site.AltStatusCodes)
		status.StatusText = statusCodeToText(status.StatusCode, site.AltStatusCodes)

		if status.StatusStyle != "ok" {
			s.Data.HasFailing = true
			status.FinalURL = site.ErrorURL
		}
		if status.FinalURL == "" {
			status.FinalURL = site.URL
		}
	}

	s.Data.Statuses = statuses

	if len(errs) > 0 {
		var errStrings []string
		for _, e := range errs {
			if e != nil {
				errStrings = append(errStrings, e.Error())
			}
		}
		s.Data.FetchError = strings.Join(errStrings, "; ")
	} else {
		s.Data.FetchError = ""
	}

	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	initialSites := []Site{
		{URL: "https://google.com", Title: "Google", IconName: "brand-google", TimeoutSeconds: 3},
		{URL: "https://github.com", Title: "GitHub", IconName: "brand-github", TimeoutSeconds: 5},
		{URL: "https://cloudflare.com", Title: "CloudFlare", IconName: "brand-cloudflare", TimeoutSeconds: 5},
	}
	return MonitorData{
		Style:           "default",
		ShowFailingOnly: false,
		Sites:           initialSites,
		SitesText:       formatSitesToDelimitedText(initialSites),
	}
}

func getConfigurationFields(data_any any) []models.FormField {
	d, _ := data_any.(MonitorData)
	sitesText := d.SitesText
	if sitesText == "" {
		sitesText = formatSitesToDelimitedText(d.Sites)
	}

	helpText := `
	Enter one site per line. Format: <strong>URL:https://example.com;Title:Example;IconName:brand-example;TimeoutSeconds:5</strong><br>
	All fields except URL are optional. Available keys: URL, Title, CheckURL, ErrorURL, IconName, AllowInsecure, TimeoutSeconds, BasicAuthUser, BasicAuthPass, AltStatusCodes.<br>
	Example: <code>URL:https://google.com;Title:Google;IconName:brand-google;TimeoutSeconds:3</code>
	`

	return []models.FormField{
		{
			Name: "style", Label: "Display Style", Type: "select", DefaultValue: d.Style,
			Options: []models.FormFieldOptionsItem{
				{Value: "default", Label: "Default"}, {Value: "compact", Label: "Compact"},
			},
		},
		{
			Name: "sites", Label: "Sites Configuration", Type: "textarea", Rows: 10,
			DefaultValue:            sitesText,
			HelpText:                helpText,
			ForceRefreshAfterChange: true,
		},
		{
			Name: "show_failing_only", Label: "Only Show Failing Sites", Type: "checkbox",
			DefaultValue:            d.ShowFailingOnly,
			ForceRefreshAfterChange: true,
		},
	}
}
func statusCodeToText(status int, altStatusCodes []int) string {
	if status == 200 || slices.Contains(altStatusCodes, status) {
		return "OK"
	}
	return http.StatusText(status)
}

func statusCodeToStyle(status int, altStatusCodes []int) string {
	if (status >= 200 && status < 400) || slices.Contains(altStatusCodes, status) {
		return "ok"
	}
	return "error"
}

func parseSitesFromDelimitedText(text string) ([]Site, error) {
	var sites []Site
	scanner := bufio.NewScanner(strings.NewReader(text))
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Split(line, ";")
		site := Site{}
		for _, part := range parts {
			kv := strings.SplitN(part, ":", 2)
			if len(kv) != 2 {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(kv[0]))
			value := strings.TrimSpace(kv[1])

			switch key {
			case "url":
				site.URL = value
			case "title":
				site.Title = value
			case "checkurl":
				site.CheckURL = value
			case "errorurl":
				site.ErrorURL = value
			case "iconname":
				site.IconName = value
			case "allowinsecure":
				site.AllowInsecure = value == "true" || value == "1" || value == "yes" || value == "on"
			case "timeoutseconds":
				if v, err := strconv.Atoi(value); err == nil {
					site.TimeoutSeconds = v
				}
			case "basicauthuser":
				site.BasicAuthUser = value
			case "basicauthpass":
				site.BasicAuthPass = value
			case "altstatuscodes":
				codeStrings := strings.Split(value, ",")
				for _, cs := range codeStrings {
					csTrimmed := strings.TrimSpace(cs)
					if csTrimmed == "" {
						continue
					}
					if code, err := strconv.Atoi(csTrimmed); err == nil {
						site.AltStatusCodes = append(site.AltStatusCodes, code)
					}
				}
			}
		}

		if site.URL == "" {
			return nil, fmt.Errorf("line %d: URL is missing", lineNumber)
		}

		if site.Title == "" {
			parsedUrl, err := url.Parse(site.URL)
			if err == nil {
				site.Title = parsedUrl.Host
			} else {
				site.Title = site.URL
			}
		}

		sites = append(sites, site)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading configuration: %w", err)
	}

	return sites, nil
}

func formatSitesToDelimitedText(sites []Site) string {
	var builder strings.Builder
	for _, site := range sites {
		if site.URL == "" {
			continue
		}
		if builder.Len() > 0 {
			builder.WriteString("\n")
		}

		var parts []string
		parts = append(parts, "URL:"+site.URL)

		if site.Title != "" {
			parts = append(parts, "Title:"+site.Title)
		}
		if site.CheckURL != "" {
			parts = append(parts, "CheckURL:"+site.CheckURL)
		}
		if site.ErrorURL != "" {
			parts = append(parts, "ErrorURL:"+site.ErrorURL)
		}
		if site.IconName != "" {
			parts = append(parts, "IconName:"+site.IconName)
		}
		if site.AllowInsecure {
			parts = append(parts, "AllowInsecure:true")
		}
		if site.TimeoutSeconds > 0 {
			parts = append(parts, "TimeoutSeconds:"+strconv.Itoa(site.TimeoutSeconds))
		}
		if site.BasicAuthUser != "" {
			parts = append(parts, "BasicAuthUser:"+site.BasicAuthUser)
		}
		if site.BasicAuthPass != "" {
			parts = append(parts, "BasicAuthPass:"+site.BasicAuthPass)
		}
		if len(site.AltStatusCodes) > 0 {
			var codes []string
			for _, c := range site.AltStatusCodes {
				codes = append(codes, strconv.Itoa(c))
			}
			parts = append(parts, "AltStatusCodes:"+strings.Join(codes, ","))
		}

		builder.WriteString(strings.Join(parts, ";"))
	}
	return builder.String()
}

var _ models.WidgetActor = (*MonitorService)(nil)
