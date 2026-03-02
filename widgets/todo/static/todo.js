function initializeToDoWidget(widgetContentElement) {
  if (widgetContentElement.todoWidgetInitialized) return;

  const addTaskForm =
    widgetContentElement.querySelector(".todo-add-form");
  const taskInput = addTaskForm
    ? addTaskForm.querySelector('input[name="task"]')
    : null;
  const toggleBtn = widgetContentElement.querySelector(".add-task-toggle-btn");

  if (toggleBtn) {
    toggleBtn.addEventListener("click", () => {
      const isAdding = widgetContentElement.classList.toggle("is-adding");
      if (isAdding && taskInput) {
        setTimeout(() => taskInput.focus(), 100);
      }
    });
  }

  if (addTaskForm) {
    addTaskForm.addEventListener("htmx:afterRequest", (event) => {
      if (event.detail.successful) {
        if (taskInput) {
          taskInput.value = "";
        }
        widgetContentElement.classList.remove("is-adding");
      }
    });
  }

  // Allow clicking the text or the area to toggle
  widgetContentElement.querySelectorAll(".todo-item").forEach(item => {
      const label = item.querySelector(".custom-checkbox label");
      const text = item.querySelector(".todo-task-text");
      if (text && label) {
          text.addEventListener("click", () => {
              label.click();
          });
      }
  });

  widgetContentElement.todoWidgetInitialized = true;
}

function initializeAllToDos() {
  document
    .querySelectorAll(".todo-content")
    .forEach(initializeToDoWidget);
}

document.addEventListener("DOMContentLoaded", initializeAllToDos);

function initTodo(event) {
  const target = event.detail.target;
  if (target && target.matches && target.matches(".todo-content")) {
    initializeToDoWidget(target);
  }
  if (target && target.querySelectorAll) {
    target
        .querySelectorAll(".todo-content")
        .forEach(initializeToDoWidget);
  }
}

document.body.addEventListener("contentSwapped", initTodo);
