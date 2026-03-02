document.addEventListener("DOMContentLoaded", () => {
  const mobileControls = document.getElementById("mobile-controls");
  const mainMenuToggler = document.getElementById(
    "mobile-main-menu-toggler",
  );
  const mainMenu = document.getElementById("mobile-main-menu");
  const widgetPager = document.getElementById("mobile-widget-pager");

  if (
    !mobileControls ||
    !mainMenuToggler ||
    !mainMenu ||
    !widgetPager
  ) {
    return;
  }

  let currentActiveWidgetIndex = 0;

  mainMenuToggler.addEventListener("click", () => {
    mobileControls.classList.toggle("menu-is-open");
  });

  mainMenu.addEventListener("click", (e) => {
    if (e.target.closest(".page-nav-item")) {
      setTimeout(
        () => mobileControls.classList.remove("menu-is-open"),
        150,
      );
    }
  });

  function updateWidgetPager() {
    const activePage = document.querySelector(
      ".dashboard-page-container.active",
    );
    if (!activePage) {
      mobileControls.classList.add("hidden");
      return;
    }

    if (window.getComputedStyle(mobileControls).display === "none") {
      const rootContainer = activePage.querySelector(
        ".dashboard-root-container",
      );
      if (rootContainer) {
        const rootWidgets = Array.from(rootContainer.children).filter(
          (el) => el.classList.contains("widget"),
        );
        rootWidgets.forEach((w) => {
          w.style.transform = "";
          w.classList.remove("is-paged-active");
        });
      }
      return;
    }

    mobileControls.classList.remove("hidden");

    const rootContainer = activePage.querySelector(
      ".dashboard-root-container",
    );
    if (!rootContainer) return;

    const rootWidgets = Array.from(rootContainer.children).filter(
      (el) => el.classList.contains("widget"),
    );

    const currentActiveButton = widgetPager.querySelector(
      ".mobile-pager-button.active",
    );
    const currentActiveWidgetId = currentActiveButton
      ? currentActiveButton.dataset.widgetTargetId
      : null;

    widgetPager.innerHTML = "";

    if (rootWidgets.length > 1) {
      rootWidgets.forEach((widget, index) => {
        const widgetId = widget.dataset.widgetId;
        const widgetTitle =
          widget.querySelector(".widget-title")?.textContent ||
          `Widget ${index + 1}`;
        const button = document.createElement("button");
        button.type = "button";
        button.className = "mobile-pager-button";
        button.dataset.widgetTargetId = widgetId;
        button.title = widgetTitle;
        button.innerHTML = `<img src="https://cdn.jsdelivr.net/npm/@tabler/icons@3.35.0/icons/outline/square.svg" class="icon icon-square" alt="" aria-hidden="true">`;
        button.addEventListener("click", () => setActiveWidget(index));
        widgetPager.appendChild(button);
      });
    } else {
      widgetPager.innerHTML = `<div class="mobile-pager-indicator">●</div>`;
    }

    mainMenuToggler.style.display = "flex";

    if (currentActiveWidgetId) {
      const newIndex = rootWidgets.findIndex(
        (w) => w.dataset.widgetId === currentActiveWidgetId,
      );
      if (newIndex !== -1) {
        currentActiveWidgetIndex = newIndex;
      }
    }

    if (currentActiveWidgetIndex >= rootWidgets.length) {
      currentActiveWidgetIndex = Math.max(0, rootWidgets.length - 1);
    }

    if (rootWidgets.length > 0) {
      setActiveWidget(currentActiveWidgetIndex);
    }
  }

  function setActiveWidget(index, direction = "next") {
    if (window.getComputedStyle(mobileControls).display === "none") {
      return;
    }

    const activePage = document.querySelector(
      ".dashboard-page-container.active",
    );
    if (!activePage) return;

    const rootContainer = activePage.querySelector(
      ".dashboard-root-container",
    );
    if (!rootContainer) return;

    const rootWidgets = Array.from(rootContainer.children).filter(
      (el) => el.classList.contains("widget"),
    );

    if (rootWidgets.length === 0) return;

    // Boundary wrap-around
    if (index < 0) index = rootWidgets.length - 1;
    if (index >= rootWidgets.length) index = 0;

    // Remove the early return to ensure initial load works
    // if (index === currentActiveWidgetIndex) return;

    currentActiveWidgetIndex = index;

    const pagerButtons = widgetPager.querySelectorAll(
      ".mobile-pager-button",
    );

    // Reset scroll to top before switching
    window.scrollTo({ top: 0, behavior: "instant" });

    rootWidgets.forEach((widget, i) => {
      if (i === index) {
        widget.classList.add("is-paged-active");
        widget.style.transform = "translateX(0)";
      } else {
        widget.classList.remove("is-paged-active");
        // Move other widgets out of view based on direction
        if (i < index) {
          widget.style.transform = "translateX(-20px)";
        } else {
          widget.style.transform = "translateX(20px)";
        }
      }
    });

    pagerButtons.forEach((button, i) => {
      button.classList.toggle("active", i === index);
    });
  }

  // --- SWIPE GESTURES ---

  // Helper to check if an element can scroll horizontally in a specific direction
  function canScrollHorizontal(el, direction) {
    if (!el || el === document.body || el.id === "main-content")
      return false;

    const style = window.getComputedStyle(el);
    const overflowX = style.getPropertyValue("overflow-x");
    const isScrollable = overflowX === "auto" || overflowX === "scroll";

    if (isScrollable && el.scrollWidth > el.clientWidth) {
      if (direction < 0) {
        // Checking if can scroll Right (finger moving Left)
        if (el.scrollLeft + el.clientWidth < el.scrollWidth - 5)
          return true;
      } else {
        // Checking if can scroll Left (finger moving Right)
        if (el.scrollLeft > 5) return true;
      }
    }

    return canScrollHorizontal(el.parentElement, direction);
  }

  // 1. Swipe on main content -> Alternate Widgets
  const mainContent = document.getElementById("main-content");
  let mainStartX = 0;
  let mainStartY = 0;
  let scrollableElement = null;

  mainContent.addEventListener(
    "touchstart",
    (e) => {
      mainStartX = e.changedTouches[0].screenX;
      mainStartY = e.changedTouches[0].screenY;
      scrollableElement = e.target;
    },
    { passive: true },
  );

  mainContent.addEventListener(
    "touchend",
    (e) => {
      const deltaX = e.changedTouches[0].screenX - mainStartX;
      const deltaY = e.changedTouches[0].screenY - mainStartY;

      // Horizontal swipe dominant and exceeds threshold
      if (
        Math.abs(deltaX) > 60 &&
        Math.abs(deltaX) > Math.abs(deltaY)
      ) {
        // If the element can still scroll in the swiped direction, don't switch tabs
        if (canScrollHorizontal(scrollableElement, deltaX)) return;

        if (deltaX < 0) {
          setActiveWidget(currentActiveWidgetIndex + 1, "next");
        } else {
          setActiveWidget(currentActiveWidgetIndex - 1, "prev");
        }
      }
    },
    { passive: true },
  );

  // 2. Swipe on bottom bar -> Alternate Pages
  const bottomBar = document.getElementById("mobile-bottom-bar");
  let barStartX = 0;

  bottomBar.addEventListener(
    "touchstart",
    (e) => {
      barStartX = e.changedTouches[0].screenX;
    },
    { passive: true },
  );

  bottomBar.addEventListener(
    "touchend",
    (e) => {
      const deltaX = e.changedTouches[0].screenX - barStartX;

      if (Math.abs(deltaX) > 60) {
        const pageLinks = Array.from(
          document.querySelectorAll(
            "#mobile-main-menu .page-nav-item",
          ),
        );
        const activeIndex = pageLinks.findIndex((link) =>
          link.classList.contains("active"),
        );

        if (activeIndex !== -1) {
          if (deltaX < 0) {
            // Next page with infinity wrap
            const nextIndex = (activeIndex + 1) % pageLinks.length;
            pageLinks[nextIndex].click();
          } else if (deltaX > 0) {
            // Previous page with infinity wrap
            const prevIndex =
              (activeIndex - 1 + pageLinks.length) % pageLinks.length;
            pageLinks[prevIndex].click();
          }
        }
      }
    },
    { passive: true },
  );

  document.body.addEventListener("pageSwitched", (e) => {
    currentActiveWidgetIndex = 0;
    updateWidgetPager();
  });

  document.body.addEventListener("contentSwapped", (e) => {
    const type = e.detail?.type;
    const target = e.detail?.target;

    if (!type || !target) return;

    if (type === "initialLoad" || target.id === "main-content") {
      currentActiveWidgetIndex = 0;
      updateWidgetPager();
      return;
    }

    if (
      [
        "widgetAdded",
        "widgetRemoved",
        "widgetMoved_dest",
        "widgetMoved_source",
        "widgetReordered",
        "widgetUpdated",
      ].includes(type)
    ) {
      if (
        target &&
        target.classList.contains("dashboard-root-container")
      ) {
        updateWidgetPager();
      }
    }
  });

  // Use Media Query listener instead of resize for better performance
  const mobileQuery = window.matchMedia("(max-width: 767px)");
  try {
    mobileQuery.addEventListener("change", () => updateWidgetPager());
  } catch (e) {
    // Fallback for older browsers
    mobileQuery.addListener(() => updateWidgetPager());
  }

  updateWidgetPager();
});
