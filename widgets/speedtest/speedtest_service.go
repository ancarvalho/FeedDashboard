package speedtest

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"fmt"
	"reflect"
	"time"

	"github.com/a-h/templ"
	"github.com/showwin/speedtest-go/speedtest"
)

const (
	SpeedTestWidgetTypeString = "speed_test"
	maxHistory                = 60
)

var SpeedTestMeta = models.WidgetServiceMeta{
	TypeString:            SpeedTestWidgetTypeString,
	DisplayName:           "Speed Test",
	Description:           "Measures and tracks the internet connection speed of the server.",
	DataType:              reflect.TypeOf(SpeedTestData{}),
	ServiceFactory:        func() models.WidgetActor { return &SpeedTestService{} },
	ConfigFieldsFn:        func(any) []models.FormField { return nil },
	InitialDataFn:         getInitialData,
	DefaultUpdateInterval: 1 * time.Hour,
	DefaultGridColSpan:    1,
	IconName:              "brand-speedtest",
	StylesheetPath:        "speedtest/speedtest.css",
}

func init() {
	models.RegisterWidgetType(SpeedTestMeta)
}

type SpeedTestService struct {
	app.BaseActor
	Data SpeedTestData
}

func (s *SpeedTestService) GetMeta() models.WidgetServiceMeta {
	return SpeedTestMeta
}

// --- Actor Implementation ---

func (s *SpeedTestService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, SpeedTestMeta, store, notifier)

	if err := s.Data.Load(context.Background(), s.Store, config.SpecificConfigID); err != nil {
		s.Data = getInitialData().(SpeedTestData)
	} else {
		s.SetLastFetchTime(s.Data.LastFetchedAt)
	}
	return nil
}

func (s *SpeedTestService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	renderData := s.Data
	if data_any != nil {
		if d, ok := data_any.(SpeedTestData); ok {
			renderData = d
		}
	}

	avgDownload, avgUpload, avgPing := calculateAverages(renderData.History)
	return SpeedTestWidgetTemplate(s.Config.ID, renderData, avgDownload, avgUpload, avgPing), nil
}

func (s *SpeedTestService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return s.refresh(ctx)
}

// --- Internal Logic ---

func (s *SpeedTestService) refresh(ctx context.Context) (time.Duration, error) {
	s.Logger.Debug().Str("widget_id", s.Config.ID).Msg("Starting native Go speed test...")
	testCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	var speedtestClient = speedtest.New()
	serverList, err := speedtestClient.FetchServerListContext(testCtx)
	if err != nil {
		s.Logger.Err(err).Msg("Failed to fetch server list for speed test.")
		s.Data.FetchError = fmt.Sprintf("could not fetch server list: %v", err)
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	servers, err := serverList.FindServer([]int{})
	if err != nil {
		s.Logger.Err(err).Msg("Failed to find a suitable speed test server.")
		s.Data.FetchError = fmt.Sprintf("could not find a test server: %v", err)
		_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
		return 0, err
	}

	for _, server := range servers {
		err = server.PingTestContext(testCtx, nil)
		if err != nil {
			s.Logger.Err(err).Msg("Ping test failed.")
			s.Data.FetchError = fmt.Sprintf("Ping test failed: %v", err)
			_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			return 0, err
		}

		err = server.DownloadTestContext(testCtx)
		if err != nil {
			s.Logger.Err(err).Msg("Download test failed.")
			s.Data.FetchError = fmt.Sprintf("Download test failed: %v", err)
			_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			return 0, err
		}

		err = server.UploadTestContext(testCtx)
		if err != nil {
			s.Logger.Err(err).Msg("Upload test failed.")
			s.Data.FetchError = fmt.Sprintf("Upload test failed: %v", err)
			_ = s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID)
			return 0, err
		}

		newResult := TestResult{
			Timestamp: time.Now().Unix(),
			Download:  server.DLSpeed.Mbps(),
			Upload:    server.ULSpeed.Mbps(),
			Ping:      int(server.Latency.Milliseconds()),
		}

		s.Logger.Debug().Msgf("Latency: %s, Download: %s, Upload: %s\n", server.Latency, server.DLSpeed, server.ULSpeed)
		s.Data.History = append([]TestResult{newResult}, s.Data.History...)
		server.Context.Reset()
	}

	if len(s.Data.History) > maxHistory {
		s.Data.History = s.Data.History[:maxHistory]
	}

	s.Data.FetchError = "" // Clear previous error on success

	s.Data.LastFetchedAt = time.Now().Unix()

	if err := s.Data.Save(ctx, s.Store, s.Config.SpecificConfigID); err != nil {
		return 0, fmt.Errorf("failed to save data: %w", err)
	}

	comp, _ := s.Render(ctx, nil, nil)
	s.PushUpdate(comp)
	return 0, nil
}

func getInitialData() any {
	return SpeedTestData{
		History: []TestResult{},
	}
}

func calculateAverages(history []TestResult) (avgDown, avgUp float64, avgPing int) {
	if len(history) == 0 {
		return 0, 0, 0
	}

	count := 0
	var totalDown, totalUp float64
	var totalPing int

	for i := 0; i < len(history) && i < 10; i++ {
		totalDown += history[i].Download
		totalUp += history[i].Upload
		totalPing += history[i].Ping
		count++
	}

	avgDown = totalDown / float64(count)
	avgUp = totalUp / float64(count)
	avgPing = totalPing / count
	return
}

func getConfigurationFields(data_any any) []models.FormField {
	return nil // No specific configuration fields
}

var _ models.WidgetActor = (*SpeedTestService)(nil)
