(function() {
    const STORAGE_KEY = 'dashboard_collapsed_widgets';

    function getCollapsedWidgets() {
        const stored = localStorage.getItem(STORAGE_KEY);
        return stored ? JSON.parse(stored) : {};
    }

    function saveCollapsedWidgets(collapsed) {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(collapsed));
    }

    function toggleWidgetCollapse(widgetId) {
        const widgetEl = document.getElementById(`widget-${widgetId}`);
        if (!widgetEl) return;

        const isCollapsed = widgetEl.classList.toggle('collapsed');
        const collapsed = getCollapsedWidgets();

        if (isCollapsed) {
            collapsed[widgetId] = true;
        } else {
            delete collapsed[widgetId];
        }

        saveCollapsedWidgets(collapsed);
    }

    function applyCollapsedState() {
        const collapsed = getCollapsedWidgets();
        Object.keys(collapsed).forEach(widgetId => {
            const widgetEl = document.getElementById(`widget-${widgetId}`);
            if (widgetEl) {
                widgetEl.classList.add('collapsed');
            }
        });
    }

    function toggleFullscreen(widgetId) {
        const widgetEl = document.getElementById(`widget-${widgetId}`);
        if (!widgetEl) return;

        const isFullscreen = widgetEl.classList.toggle('fullscreen');
        document.body.classList.toggle('widget-fullscreen-active', isFullscreen);
    }

    document.addEventListener('click', (e) => {
        const collapseBtn = e.target.closest('.collapse-toggle');
        if (collapseBtn) {
            const widgetId = collapseBtn.dataset.widgetId;
            toggleWidgetCollapse(widgetId);
            return;
        }

        const fullscreenBtn = e.target.closest('.fullscreen-toggle');
        if (fullscreenBtn) {
            const widgetId = fullscreenBtn.dataset.widgetId;
            toggleFullscreen(widgetId);
            return;
        }
    });

    // Close fullscreen on Escape
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
            const fullscreenWidget = document.querySelector('.widget.fullscreen');
            if (fullscreenWidget) {
                const widgetId = fullscreenWidget.id.replace('widget-', '');
                toggleFullscreen(widgetId);
            }
        }
    });

    document.addEventListener('DOMContentLoaded', applyCollapsedState);
    
    // Also re-apply after HTMX swaps if needed
    document.body.addEventListener('htmx:afterOnLoad', applyCollapsedState);
    document.body.addEventListener('contentSwapped', applyCollapsedState);

})();
