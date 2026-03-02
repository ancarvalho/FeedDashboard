(function () {
  // In-memory set to track expanded widgets during the current session
  const expandedWidgets = new Set();

  function toggleWidgetExpanded(widgetId, isExpanded) {
    if (isExpanded) {
      expandedWidgets.add(widgetId);
    } else {
      expandedWidgets.delete(widgetId);
    }
  }

  function initializeCollapsibleLists(container) {
    const collapseContainers = container.querySelectorAll(
      "[data-collapse-container]",
    );

    collapseContainers.forEach((cont) => {
      const list = cont.querySelector("[data-collapsible-list]");
      const toggle = cont.querySelector("[data-collapse-toggle]");
      if (!list || !toggle || cont.dataset.collapsibleInitialized)
        return;
      cont.dataset.collapsibleInitialized = "true";

      // Try to extract widget ID from container ID (format: widget-content-UUID)
      let widgetId = cont.id;
      if (widgetId.startsWith("widget-content-")) {
        widgetId = widgetId.replace("widget-content-", "");
      }

      const collapseAfter = parseInt(cont.dataset.collapseAfter, 10);
      const showText = cont.dataset.showText || "Show More";
      const hideText = cont.dataset.hideText || "Show Less";
      const items = list.querySelectorAll("[data-item-index]");

      if (items.length <= collapseAfter || collapseAfter <= 0) {
        toggle.style.display = "none";
        return;
      }

      const hiddenCount = items.length - collapseAfter;
      const isInitiallyExpanded = expandedWidgets.has(widgetId);

      if (isInitiallyExpanded) {
        toggle.textContent = hideText;
        cont.dataset.isCollapsed = "false";
        // Items are visible by default in HTML
      } else {
        toggle.textContent = `${showText} (${hiddenCount} hidden)`;
        cont.dataset.isCollapsed = "true";

        items.forEach((item, index) => {
          if (index >= collapseAfter) {
            item.style.display = "none";
            item.classList.add("collapsed-item");
          }
        });
      }

      toggle.addEventListener("click", () => {
        const isCurrentlyCollapsed =
          cont.dataset.isCollapsed === "true";
        const newCollapsedState = !isCurrentlyCollapsed;

        if (newCollapsedState) {
          items.forEach((item, index) => {
            if (index >= collapseAfter) {
              item.classList.add("collapsed-item");
              
              // Fallback to display:none after a timeout in case transitionend doesn't fire
              const timeoutId = setTimeout(() => {
                  if (cont.dataset.isCollapsed === "true") {
                      item.style.display = "none";
                  }
              }, 400);

              item.addEventListener(
                "transitionend",
                () => {
                  clearTimeout(timeoutId);
                  if (cont.dataset.isCollapsed === "true") {
                    item.style.display = "none";
                  }
                },
                { once: true },
              );
            }
          });
          toggle.textContent = `${showText} (${hiddenCount} hidden)`;
        } else {
          const firstNewlyVisibleItem = list.querySelector(
            `[data-item-index="${collapseAfter}"]`,
          );

          items.forEach((item, index) => {
            if (index >= collapseAfter) {
              item.style.display = "";
            }
          });

          requestAnimationFrame(() => {
            items.forEach((item, index) => {
              if (index >= collapseAfter) {
                item.classList.remove("collapsed-item");
              }
            });

            if (firstNewlyVisibleItem) {
              const onTransitionEnd = () => {
                  firstNewlyVisibleItem.scrollIntoView({
                    behavior: "smooth",
                    block: "nearest",
                  });
              };
              firstNewlyVisibleItem.addEventListener("transitionend", onTransitionEnd, { once: true });
              // Safety fallback for scroll
              setTimeout(() => {
                  if (cont.dataset.isCollapsed === "false") {
                      onTransitionEnd();
                  }
              }, 400);
            }
          });
          toggle.textContent = hideText;
        }
        cont.dataset.isCollapsed = newCollapsedState;
        toggleWidgetExpanded(widgetId, !newCollapsedState);
      });
    });
  }

  function initializeUIForContainer(container) {
    if (!container) return;
    initializeCollapsibleLists(container);
  }

  document.body.addEventListener("pageSwitched", (e) => {
    const activePage = document.querySelector(
      ".dashboard-page-container.active",
    );
    initializeUIForContainer(activePage);
  });

  document.body.addEventListener("contentSwapped", (e) => {
    const container = e.detail?.target;
    initializeUIForContainer(container);
  });

  document.addEventListener("DOMContentLoaded", () => {
    const activePage = document.querySelector(
      ".dashboard-page-container.active",
    );
    initializeUIForContainer(activePage);
  });
})();
