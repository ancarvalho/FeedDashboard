document.addEventListener("DOMContentLoaded", () => {
  const initSearchWidget = (widget) => {
    if (widget.dataset.searchInitialized) return;
    widget.dataset.searchInitialized = "true";

    const input = widget.querySelector('[data-role="search-input"]');
    const defaultSearchUrl = widget.dataset.defaultSearchUrl;
    const newTab = widget.dataset.newTab === "true";
    const bangDisplay = widget.querySelector(
      '[data-role="search-bang-display"]',
    );

    const bangs = new Map();
    widget
      .querySelectorAll(".search-bangs-data > div")
      .forEach((el) => {
        bangs.set(el.dataset.shortcut, {
          title: el.dataset.title,
          url: el.dataset.url,
        });
      });

    const handleSearch = (query) => {
      let targetUrl = defaultSearchUrl;
      const queryParts = query.split(" ");
      const firstPart = queryParts[0];

      if (bangs.has(firstPart)) {
        const bang = bangs.get(firstPart);
        targetUrl = bang.url;
        query = queryParts.slice(1).join(" ");
      }

      const finalUrl = targetUrl.replace(
        "{QUERY}",
        encodeURIComponent(query),
      );

      if (newTab) {
        window.open(finalUrl, "_blank");
      } else {
        window.location.href = finalUrl;
      }
    };

    const updateBangDisplay = () => {
      const query = input.value;
      const firstPart = query.split(" ")[0];

      if (bangs.has(firstPart)) {
        const bang = bangs.get(firstPart);
        bangDisplay.textContent = bang.title;
      } else {
        bangDisplay.textContent = "";
      }
    };

    input.addEventListener("keydown", (e) => {
      if (e.key === "Enter" && input.value.trim() !== "") {
        handleSearch(input.value.trim());
      }
    });

    input.addEventListener("input", updateBangDisplay);
  };

  const initializeAll = (container) => {
    container
      .querySelectorAll(".search-widget-wrapper")
      .forEach(initSearchWidget);
  };

  initializeAll(document.body);

  if (window.dashboardApp && window.dashboardApp.shortcuts) {
    window.dashboardApp.shortcuts.register(
      "s",
      () => {
        const firstSearchInput =
          document.querySelector(".search-input");
        if (firstSearchInput) {
          firstSearchInput.focus();
        }
      },
      "Focus Search Bar",
    );
  }

  document.body.addEventListener("contentSwapped", (event) => {
    initializeAll(event.detail.target);
  });
});
