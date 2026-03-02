function initializeBookmarksWidget(widgetContentElement) {
  if (widgetContentElement.bookmarksWidgetInitialized) return;

  widgetContentElement.addEventListener("click", (event) => {
    const actionTarget = event.target.closest("[data-bookmark-action]");
    if (!actionTarget) return;

    const action = actionTarget.dataset.bookmarkAction;
    if (action === "show-add-form") {
      widgetContentElement.classList.add("is-adding");
      const titleInput = widgetContentElement.querySelector(
        '.bookmark-add-form input[name="title"]',
      );
      if (titleInput) setTimeout(() => titleInput.focus(), 50);
    } else if (action === "hide-add-form") {
      widgetContentElement.classList.remove("is-adding");
    }
  });

  const addForm = widgetContentElement.querySelector(
    ".bookmark-add-form",
  );
  if (addForm) {
    addForm.addEventListener("htmx:afterRequest", (event) => {
      if (event.detail.successful) {
        widgetContentElement.classList.remove("is-adding");
        addForm.reset();
      }
    });
  }

  widgetContentElement.bookmarksWidgetInitialized = true;
  console.log(
    `Bookmarks widget ${widgetContentElement.id} initialized.`,
  );
}

function initializeAllBookmarksWidgets() {
  document
    .querySelectorAll(".bookmarks-content")
    .forEach(initializeBookmarksWidget);
}
document.addEventListener(
  "DOMContentLoaded",
  initializeAllBookmarksWidgets,
);
document.body.addEventListener("contentSwapped", (event) => {
  const target = event.detail.target;
  if (target.matches(".bookmarks-content")) {
    initializeBookmarksWidget(target);
  }
  target
    .querySelectorAll(".bookmarks-content")
    .forEach(initializeBookmarksWidget);
});
console.log("bookmarks.js loaded.");
