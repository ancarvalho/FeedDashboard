package device_control

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/app"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

const DeviceControlWidgetTypeString = "device"

var DeviceControlMeta = models.WidgetServiceMeta{
	TypeString:            DeviceControlWidgetTypeString,
	DisplayName:           "Remote Control",
	Description:           "Manage and control other connected devices on your network.",
	DataType:              reflect.TypeOf(DeviceControlData{}),
	ServiceFactory:        func() models.WidgetActor { return &DeviceControlService{} },
	InitialDataFn:         func() any { return DeviceControlData{} },
	DefaultGridColSpan:    1,
	DefaultUpdateInterval: 0,
	IconName:              "tabler:devices",
	ScriptPath:            "device_control/device_control.js",
	StylesheetPath:        "device_control/device_control.css",
}

func init() {
	models.RegisterWidgetType(DeviceControlMeta)
}

type DeviceControlService struct {
	app.BaseActor
	Data   DeviceControlData
}

type DeviceControlData struct {
}

func (s *DeviceControlService) GetMeta() models.WidgetServiceMeta { return DeviceControlMeta }

func (s *DeviceControlService) Init(config models.WidgetConfig, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) error {
	s.InitBaseWithStore(s.ForceRefresh, config, DeviceControlMeta, store, notifier)
	return nil
}

func (s *DeviceControlService) Render(ctx context.Context, data_any any, _ []templ.Component) (templ.Component, error) {
	return DeviceControlTemplate(s.Config.ID), nil
}

func (s *DeviceControlService) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	return &models.InteractionResponse{ToastMessage: "Interaction received"}, nil
}

func (s *DeviceControlService) UpdateConfig(ctx context.Context, config models.WidgetConfig) error {
	s.Config = config
	return nil
}

func (s *DeviceControlService) ForceRefresh(ctx context.Context) (time.Duration, error) {
	return 0, nil
}

var _ models.WidgetActor = (*DeviceControlService)(nil)
