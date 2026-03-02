function initializeGroupWidgets(container) {
  const groupWidgets = container.querySelectorAll('.group-widget-body[data-display-mode="tabs"] .tab-group');

  groupWidgets.forEach((widget) => {
    const tabs = widget.querySelectorAll(".tab-item");
    const panels = widget.querySelectorAll(".tab-panel");

    const tabList = widget.querySelector(".tab-list");
    if (!tabList) return;

    tabList.addEventListener("click", (event) => {
      const clickedTab = event.target.closest(".tab-item");
      if (!clickedTab) return;

      const tabIndex = clickedTab.dataset.tabIndex;

      tabs.forEach((tab) => {
        tab.classList.remove("active");
        tab.setAttribute("aria-selected", "false");
      });
      panels.forEach((panel) => {
        panel.classList.remove("active");
      });

      clickedTab.classList.add("active");
      clickedTab.setAttribute("aria-selected", "true");

      const targetPanel = widget.querySelector(
        `.tab-panel[data-tab-index="${tabIndex}"]`,
      );
      if (targetPanel) {
        targetPanel.classList.add("active");
      }
    });
  });
}

document.body.addEventListener("contentSwapped", (e) => {
  const target = e.detail?.target || document;

  requestAnimationFrame(() => {
    initializeGroupWidgets(target);
  });
});

document.addEventListener("DOMContentLoaded", () => {
  initializeGroupWidgets(document);
});
