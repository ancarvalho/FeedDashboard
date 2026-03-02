function initializeTabGroups(container) {
  const tabGroups = container.querySelectorAll(".tab-group");

  tabGroups.forEach((group) => {
    const tabs = Array.from(group.querySelectorAll('[role="tab"]'));
    if (tabs.length === 0 || group.dataset.tabsInitialized) return;
    group.dataset.tabsInitialized = "true";

    tabs.forEach((tab) => {
      tab.addEventListener("click", () => {
        activateTab(group, tab);
      });
    });
  });
}

function activateTab(group, tabToActivate) {
  const panels = group.querySelectorAll('[role="tabpanel"]');
  const tabs = group.querySelectorAll('[role="tab"]');

  const tabIndex = tabToActivate.dataset.tabIndex;

  tabs.forEach((t) => {
    t.classList.remove("active");
    t.setAttribute("aria-selected", "false");
  });
  tabToActivate.classList.add("active");
  tabToActivate.setAttribute("aria-selected", "true");

  panels.forEach((p) => {
    p.classList.toggle("active", p.dataset.tabIndex === tabIndex);
  });
}

function navigateTabs(direction) {
  const activeModal = document.querySelector("#mainModal:not(.hidden)");
  if (!activeModal) return;
  const group = activeModal.querySelector(".tab-group");
  if (!group) return;

  const tabs = Array.from(group.querySelectorAll('[role="tab"]'));
  if (tabs.length <= 1) return;

  const activeTab = group.querySelector('[role="tab"].active');
  const activeIndex = tabs.indexOf(activeTab);

  let nextIndex = (activeIndex + direction + tabs.length) % tabs.length;

  const nextTab = tabs[nextIndex];
  if (nextTab) {
    activateTab(group, nextTab);
    nextTab.dispatchEvent(new Event("click"));
  }
}

document.addEventListener("DOMContentLoaded", () => {
  if (window.dashboardApp && window.dashboardApp.shortcuts) {
    window.dashboardApp.shortcuts.register(
      "alt+arrowright",
      () => navigateTabs(1),
      "Next Tab (in modal)",
    );
    window.dashboardApp.shortcuts.register(
      "alt+arrowleft",
      () => navigateTabs(-1),
      "Previous Tab (in modal)",
    );
  }
});

document.body.addEventListener("htmx:afterSwap", (event) => {
  initializeTabGroups(event.detail.target);
});
