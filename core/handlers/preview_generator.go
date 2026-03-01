package handlers

import (
	"bytes"
	"context"
	"FeedDashboard/data"
	"FeedDashboard/models"
	"FeedDashboard/utils"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/a-h/templ"
)

func (h *WidgetActionHandlers) GenerateStaticPreviews(forceAll bool, specificType string) error {
	if !forceAll && specificType == "" {
		h.Logger.Debug().Msg("Static preview generation skipped (not explicitly requested)")
		return nil
	}

	h.Logger.Info().Msg("Starting static widget preview generation...")

	previewsDir := filepath.Join("static", "previews")
	if err := os.MkdirAll(previewsDir, 0755); err != nil {
		return fmt.Errorf("failed to create previews directory: %w", err)
	}

	availableWidgets := models.GetAllWidgetMetas()
	
	// Use a transient memory store for generation
	memStore, err := data.NewStore("file::memory:?mode=memory&cache=shared", h.Logger)
	if err != nil {
		return fmt.Errorf("failed to create memory store for generation: %w", err)
	}
	defer memStore.Close()

	if err := memStore.EnsureSchema(); err != nil {
		return fmt.Errorf("failed to ensure schema for generation store: %w", err)
	}

	ctx := context.Background()
	
	processor := func(ctx context.Context, index int, meta models.WidgetServiceMeta) (struct{}, error) {
		// Skip Layout widgets as they don't need a static preview
		if meta.IsLayout {
			return struct{}{}, nil
		}

		targetPath := filepath.Join(previewsDir, meta.TypeString+".html")
		forceThisOne := forceAll || (specificType != "" && meta.TypeString == specificType)
		
		if !forceThisOne {
			if _, err := os.Stat(targetPath); err == nil {
				h.Logger.Debug().Str("widget_type", meta.TypeString).Msg("Static preview already exists, skipping")
				return struct{}{}, nil
			}
		}

		h.Logger.Info().Str("widget_type", meta.TypeString).Msg("Generating static preview")

		// Per-widget timeout to avoid slow widgets (like speedtest) hanging the whole process
		widgetCtx, cancelWidget := context.WithTimeout(ctx, 30*time.Second)
		defer cancelWidget()

		mockCommonCfg := models.WidgetConfig{
			ID:               "preview-id",
			Name:             meta.DisplayName,
			Type:             meta.TypeString,
			SpecificConfigID: "preview-spec-id",
			GridColumnSpan:   meta.DefaultGridColSpan,
		}

		serviceInstance := meta.ServiceFactory()
		var renderData any = meta.InitialDataFn()

		if actor, ok := serviceInstance.(models.WidgetActor); ok {
			scopedStore := data.NewScopedStore(memStore, mockCommonCfg.Type, mockCommonCfg.SpecificConfigID)
			if err := actor.Init(mockCommonCfg, scopedStore, nil); err != nil {
				h.Logger.Err(err).Str("widget_type", meta.TypeString).Msg("Failed to init actor for preview generation")
				return struct{}{}, err
			}
			_ = actor.EnsureStorage(widgetCtx)

			// Force a fetch so we have real data in the static file
			refreshCtx, cancelRefresh := context.WithTimeout(widgetCtx, 25*time.Second)
			_, _ = actor.ForceRefresh(refreshCtx)
			cancelRefresh()

			renderData = nil
		}

		var childWidgets []templ.Component
		// No child widgets for static previews
		childWidgets = []templ.Component{}

		coreContent, err := serviceInstance.Render(widgetCtx, renderData, childWidgets)
		if err != nil {
			h.Logger.Err(err).Str("widget_type", meta.TypeString).Msg("Failed to render widget for static preview")
			return struct{}{}, err
		}

		var buf bytes.Buffer
		
		// Add asset tags before the widget content
		if meta.StylesheetPath != "" {
			resolvedPath := h.Assets.GetHashedPath(meta.StylesheetPath)
			fmt.Fprintf(&buf, "<link rel=\"stylesheet\" href=\"/static/%s\">\n", resolvedPath)
		}
		if meta.ScriptPath != "" {
			resolvedPath := h.Assets.GetHashedPath(meta.ScriptPath)
			fmt.Fprintf(&buf, "<script src=\"/static/%s\"></script>\n", resolvedPath)
		}

		if err := coreContent.Render(widgetCtx, &buf); err != nil {
			h.Logger.Err(err).Str("widget_type", meta.TypeString).Msg("Failed to render templ to buffer")
			return struct{}{}, err
		}

		if err := os.WriteFile(targetPath, buf.Bytes(), 0644); err != nil {
			h.Logger.Err(err).Str("widget_type", meta.TypeString).Msg("Failed to write static preview file")
			return struct{}{}, err
		}
		return struct{}{}, nil
	}

	_, _ = utils.NewParallelManager[models.WidgetServiceMeta, struct{}]().
		WithInputs(availableWidgets).
		WithProcessor(processor).
		WithMaxWorkers(5).
		Execute(ctx)

	h.Logger.Info().Msg("Static widget preview generation complete.")
	return nil
}
