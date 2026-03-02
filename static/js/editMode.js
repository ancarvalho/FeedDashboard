window.dashboardApp = window.dashboardApp || {};
let sortableInstances = [];

window.dashboardApp.setEditMode = (active) => {
  const body = document.body;
  const wasActive = body.classList.contains("editing-mode-active");

  if (active === wasActive) return;

  body.classList.toggle("editing-mode-active", active);
  localStorage.setItem("editModeActive", active);

  const desktopBtn = document.getElementById("toggle-edit-mode-btn");
  if (desktopBtn) {
    desktopBtn
      .querySelector(".icon-pencil")
      .classList.toggle("hidden", active);
    desktopBtn
      .querySelector(".icon-close")
      .classList.toggle("hidden", !active);
    const textEl = desktopBtn.querySelector("#edit-mode-text");
    if (textEl) textEl.textContent = active ? "Done" : "Edit";
  }

  const mobileBtn = document.getElementById(
    "toggle-edit-mode-btn-mobile",
  );
  if (mobileBtn) {
    mobileBtn
      .querySelector(".icon-pencil")
      .classList.toggle("hidden", active);
    mobileBtn
      .querySelector(".icon-close")
      .classList.toggle("hidden", !active);
  }

  if (active) {
    initializeSortables();
    body.dispatchEvent(new CustomEvent("editModeOn"));
  } else {
    destroySortables();
    body.dispatchEvent(new CustomEvent("editModeOff"));
  }
};

function initializeSortables() {
  destroySortables();
  const containers = document.querySelectorAll(".widget-container");
  containers.forEach((container) => {
    const sortable = new Sortable(container, {
      group: "shared-widgets",
      animation: 250, // Slightly slower for a smoother feel
      handle: ".drag-handle",
      ghostClass: "sortable-ghost-widget",
      chosenClass: "sortable-chosen-widget",
      dragClass: "sortable-drag-widget",
      swapThreshold: 0.65,
      invertSwap: true,
      onEnd: function (evt) {
        const widgetId = evt.item.dataset.widgetId;
        const newParentContainer = evt.to;
        const pageContainer = evt.to.closest(
          ".dashboard-page-container",
        );
        const currentPageId = pageContainer
          ? pageContainer.id.replace("page-container-", "")
          : null;

        if (currentPageId === null) {
          console.error(
            "Could not determine pageId for reorder operation.",
          );
          return;
        }

        const newParentId =
          newParentContainer.dataset.parentWidgetId || "";
        const newOrderInParent = evt.newDraggableIndex;
        const orderedIds = Array.from(newParentContainer.children)
          .map((child) => child.dataset.widgetId)
          .filter((id) => id);
        htmx
          .ajax("POST", "/widgets/reorder", {
            values: {
              widgetId: widgetId,
              newParentId: newParentId,
              newOrderInParent: newOrderInParent,
              "orderedIds[]": orderedIds,
              pageId: currentPageId,
            },
            swap: "none",
          })
          .catch((err) => {
            console.error("Reorder failed:", err);
          });
      },
    });
    sortableInstances.push(sortable);
  });
}

function destroySortables() {
  sortableInstances.forEach((instance) => instance.destroy());
  sortableInstances = [];
}
document.addEventListener("DOMContentLoaded", () => {
  const desktopToggleButton = document.getElementById(
    "toggle-edit-mode-btn",
  );
  const mobileToggleButton = document.getElementById(
    "toggle-edit-mode-btn-mobile",
  );

  const toggleHandler = () => {
    const isCurrentlyActive = document.body.classList.contains(
      "editing-mode-active",
    );
    window.dashboardApp.setEditMode(!isCurrentlyActive);
  };

  if (window.dashboardApp && window.dashboardApp.shortcuts) {
    window.dashboardApp.shortcuts.register(
      "e",
      toggleHandler,
      "Toggle Edit Mode",
    );
  }

  if (desktopToggleButton) {
    desktopToggleButton.addEventListener("click", toggleHandler);
  }
  if (mobileToggleButton) {
    mobileToggleButton.addEventListener("click", toggleHandler);
  }
  const savedState = localStorage.getItem("editModeActive") === "true";
  window.dashboardApp.setEditMode(savedState);
  document.body.addEventListener("contentSwapped", () => {
    if (document.body.classList.contains("editing-mode-active")) {
      initializeSortables();
    }
  });
});
