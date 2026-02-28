package models

import (
	"context"
	"database/sql"
	"reflect"
)

type WidgetStore interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	GetWidgetConfigsByExistingParentID(ctx context.Context, parentID string) ([]*WidgetConfig, error)
}

type Store interface {
	WidgetStore
	CreatePage(ctx context.Context, page *PageConfig) error
	GetPage(ctx context.Context, pageID string) (*PageConfig, error)
	GetPageByIDOrDefault(ctx context.Context, pageID string) (*PageConfig, error)
	GetAllPages(ctx context.Context) ([]*PageConfig, error)
	GetDefaultPage(ctx context.Context) (*PageConfig, error)
	UpdatePage(ctx context.Context, page *PageConfig) error
	DeletePage(ctx context.Context, pageID string) error
	UpdatePageOrders(ctx context.Context, orderedPageIDs []string) error
	SetDefaultPage(ctx context.Context, pageID string) error
	
	CreateWidgetConfig(ctx context.Context, config *WidgetConfig) error
	GetWidgetConfig(ctx context.Context, widgetID string) (*WidgetConfig, error)
	GetWidgetConfigsByParentID(ctx context.Context, pageID string, parentID *string) ([]*WidgetConfig, error)
	GetWidgetConfigsByExistingParentID(ctx context.Context, parentID string) ([]*WidgetConfig, error)
	GetWidgetConfigs(ctx context.Context) ([]*WidgetConfig, error)
	UpdateWidgetConfig(ctx context.Context, config *WidgetConfig) error
	DeleteWidgetConfig(ctx context.Context, widgetID string) error
	UpdateWidgetParentAndOrder(ctx context.Context, widgetID string, newPageID string, newParentID *string, orderedWidgetIDs []string) error
	UpdateWidgetOrdersForParent(ctx context.Context, pageID string, parentID *string, orderedWidgetIDs []string) error
	GetMaxWidgetOrderForParent(ctx context.Context, pageID string, parentID *string) (int, error)
	SaveSpecificWidgetData(ctx context.Context, widgetType string, specificDataID string, data_any interface{}) error
	GetSpecificWidgetDataRow(ctx context.Context, widgetType string, specificDataID string) (*sql.Row, error)
	DeleteSpecificWidgetData(ctx context.Context, widgetType string, specificDataID string) error
	GetWidgetLastFetchedAt(ctx context.Context, widgetType string, specificDataID string) (int64, error)
	MoveWidget(ctx context.Context, pageID string, widgetID string, newParentID *string, newOrder int) error
	
	// Import/Exoport
	GetAllDashboardData(ctx context.Context) (*DashboardExport, error)
	ImportData(ctx context.Context, data *DashboardExport) error
	
	
	EnsureSchema() error
	RegisterWidgetDataTable(widgetType string, dataType reflect.Type)

	// Notifications
	SaveNotification(ctx context.Context, n Notification) error
	GetNotifications(ctx context.Context, limit int) ([]Notification, error)
	MarkNotificationAsRead(ctx context.Context, id string) error
	MarkAllNotificationsAsRead(ctx context.Context) error
	ClearAllNotifications(ctx context.Context) error
	NotificationExists(ctx context.Context, id string) (bool, error)
}
