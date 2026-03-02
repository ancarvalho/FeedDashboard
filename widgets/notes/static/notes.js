function initializeNotesWidget(widgetElement) {
  if (widgetElement.notesWidgetInitialized) {
    console.log(
      `Notes widget ${widgetElement.id} already initialized. Skipping.`,
    );
    return;
  }

  const listPane = widgetElement.querySelector(".note-list-pane");
  const detailPane = widgetElement.querySelector(".note-detail-pane");
  const widgetId = widgetElement.id.replace("widget-content-", "");

  if (!listPane || !detailPane) {
    console.error(
      `Notes widget ${widgetId} is missing its pane elements.`,
    );
    return;
  }

  let notesData = {};

  const loadData = () => {
    const dataScript = widgetElement.querySelector(
      'script[type="application/json"]',
    );
    if (dataScript) {
      try {
        notesData = JSON.parse(dataScript.textContent);
      } catch (e) {
        console.error(
          "Failed to parse notes data JSON for widget",
          widgetId,
          e,
        );
      }
    }
  };

  const findNoteById = (noteId) =>
    notesData.notes?.find((n) => n.id === noteId);

  const switchView = (view, noteId = null) => {
    if (view === "list") {
      listPane.classList.remove("is-hidden");
      detailPane.classList.add("is-hidden");
    } else {
      const note = findNoteById(noteId);
      if (!note && !(view === "edit" && noteId.startsWith("new-"))) {
        console.error(`Note ${noteId} not found.`);
        switchView("list");
        return;
      }

      const noteToRender = note || {
        id: noteId,
        title: "New Note",
        content: "",
      };
      renderDetailPane(noteToRender, view === "edit");
      listPane.classList.add("is-hidden");
      detailPane.classList.remove("is-hidden");
    }
  };

  const renderDetailPane = (note, isEditing) => {
    if (isEditing) {
      detailPane.innerHTML = `
        <div class="note-view-header">
            <button type="button" class="btn btn-ghost btn-sm" data-note-action="view" data-note-id="${note.id}">← Cancel</button>
            <div class="note-content-controls">
              <button class="btn btn-error-outline btn-xs" hx-post="/widgets/${widgetId}/interact/delete_note?noteID=${note.id}" hx-swap="none" hx-confirm="Are you sure?">Delete</button>
            </div>
        </div>
        <form class="note-edit-form" hx-post="/widgets/${widgetId}/interact/save_note" hx-swap="none">
            <input type="hidden" name="noteID" value="${note.id}"/>
            <input type="text" name="title" class="note-title-input" value="${escapeHTML(note.title)}" placeholder="Note Title..."/>
            <textarea name="content" class="note-content-textarea" placeholder="Start writing...">${escapeHTML(note.content)}</textarea>
            <button type="submit" class="btn btn-primary btn-sm note-save-btn">Save Note</button>
        </form>
      `;
      setTimeout(
        () => detailPane.querySelector("textarea")?.focus(),
        50,
      );
    } else {
      detailPane.innerHTML = `
        <div class="note-view-header">
            <button type="button" class="btn btn-ghost btn-sm" data-note-action="list">← All Notes</button>
            <div class="note-content-controls">
                <button type="button" class="btn btn-secondary btn-xs" data-note-action="edit" data-note-id="${note.id}">Edit</button>
            </div>
        </div>
        <div class="note-display">
            <h3 class="note-title-display">${escapeHTML(note.title)}</h3>
            <p class="note-content-display">${escapeHTML(note.content)}</p>
        </div>
      `;
    }

    htmx.process(detailPane);
  };

  widgetElement.addEventListener("click", (e) => {
    const actionTarget = e.target.closest("[data-note-action]");
    if (!actionTarget) return;

    const action = actionTarget.dataset.noteAction;
    const noteId = actionTarget.dataset.noteId;

    switch (action) {
      case "add":
        const tempId = `new-${Date.now()}`;
        switchView("edit", tempId);
        break;
      case "edit":
      case "list":
      case "view":
        switchView(action, noteId);
        break;
    }
  });

  loadData();
  switchView("list");
  widgetElement.notesWidgetInitialized = true;
  console.log(`Notes widget ${widgetId} initialized.`);
}

function escapeHTML(str) {
  if (typeof str !== "string") return "";
  const p = document.createElement("p");
  p.textContent = str;
  return p.innerHTML.replace(/"/g, "&quot;");
}

document.addEventListener("DOMContentLoaded", () => {
  console.log(
    "notes.js: Searching for .notes-widget-chrome elements to initialize.",
  );
  document
    .querySelectorAll(".notes-content")
    .forEach(initializeNotesWidget);
});

function initializeAfterSwap(event) {
  const target = event.detail.target;
  let parentWidget = null;
  if (target.matches(".notes-content")) {
    parentWidget = target;
  } else {
    parentWidget = target.querySelector(".notes-content");
  }
  if (parentWidget) {
    initializeNotesWidget(parentWidget);
  }
}

document.body.addEventListener("contentSwapped", initializeAfterSwap);

console.log("notes.js loaded.");
