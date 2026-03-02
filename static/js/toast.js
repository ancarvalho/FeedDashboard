function initializeToasts() {
  document.body.addEventListener("showToast", function (event) {
    if (event.detail && event.detail.message) {
      showToastNotification(
        event.detail.type,
        event.detail.message,
        event.detail.duration,
      );
    } else {
      console.warn(
        "showToast received without proper detail payload:",
        event.detail,
      );
    }
  });
  console.log("Toast system initialized.");
}

function showToastNotification(
  type = "info",
  message = "Notification",
  durationParam,
) {
  const duration =
    typeof durationParam === "number" && durationParam > 0
      ? durationParam
      : 3000;
  const container = document.getElementById("toast-container");
  if (!container) {
    console.error("Toast container #toast-container not found!");
    return;
  }

  const toastId = `toast-${Date.now()}-${Math.random().toString(36).substring(2, 7)}`;
  const toastElement = document.createElement("div");

  toastElement.id = toastId;
  toastElement.className = `toast-message toast-${type.toLowerCase()}`;
  toastElement.setAttribute("role", "alert");

  const icons = {
    info: `<img src="https://cdn.jsdelivr.net/npm/@tabler/icons@3.35.0/icons/outline/info-circle.svg" class="icon" alt="" aria-hidden="true" >`,
    success: `<img src="https://cdn.jsdelivr.net/npm/@tabler/icons@3.35.0/icons/outline/check.svg" class="icon" alt="" aria-hidden="true" >`,
    warning: `<img src="https://cdn.jsdelivr.net/npm/@tabler/icons@3.35.0/icons/outline/alert-circle.svg" class="icon" alt="" aria-hidden="true" >`,
    error: `<img src="https://cdn.jsdelivr.net/npm/@tabler/icons@3.35.0/icons/outline/alert-triangle.svg" class="icon" alt="" aria-hidden="true" >`,
  };

  toastElement.innerHTML = `
        <span class="toast-icon">
          <svg class="icon" fill="currentColor" stroke="currentColor">
            ${icons[type.toLowerCase()] || icons.info}
          </svg>
        </span>
        <span class="toast-body">${message}</span>
        <button type="button" class="toast-close-btn" aria-label="Close">
            <span class="sr-only">Close</span>
            <img src="https://cdn.jsdelivr.net/npm/@tabler/icons@3.35.0/icons/outline/x.svg" class="icon icon-md" alt="" aria-hidden="true" >
        </button>
    `;

  container.appendChild(toastElement);
  void toastElement.offsetHeight;
  toastElement.classList.add("visible");

  const closeButton = toastElement.querySelector(".toast-close-btn");
  closeButton.addEventListener("click", () =>
    removeToastNotification(toastElement),
  );

  if (duration > 0) {
    toastElement.toastTimeoutId = setTimeout(
      () => removeToastNotification(toastElement),
      duration,
    );
  }
}

function removeToastNotification(toastElement) {
  if (!toastElement) return;
  if (toastElement.toastTimeoutId)
    clearTimeout(toastElement.toastTimeoutId);
  toastElement.classList.remove("visible");
  toastElement.classList.add("removing");
  toastElement.addEventListener(
    "transitionend",
    () => toastElement.remove(),
    { once: true },
  );
  setTimeout(() => {
    if (toastElement.parentElement) toastElement.remove();
  }, 350);
}

window.showGlobalToast = showToastNotification;

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", initializeToasts);
} else {
  initializeToasts();
}
console.log("toast.js loaded.");
