(function () {
  const modal = document.getElementById("mainModal");
  if (!modal) return;

  const titleElement = modal.querySelector('[data-role="modal-title"]');
  let previouslyFocusedElement = null;

  const focusableElementsSelector =
    'a[href], button, input, textarea, select, details, [tabindex]:not([tabindex="-1"])';
  let outsideElements = [];

  function trapFocus() {
    outsideElements = Array.from(
      document.querySelectorAll(focusableElementsSelector),
    ).filter((el) => !modal.contains(el) && el.offsetParent !== null);

    outsideElements.forEach((el) => {
      if (el.hasAttribute("tabindex")) {
        el.dataset.originalTabindex = el.getAttribute("tabindex");
      }
      el.setAttribute("tabindex", "-1");
    });

    const firstFocusable = modal.querySelector(
      focusableElementsSelector,
    );
    if (firstFocusable) {
      firstFocusable.focus();
    }
  }

  function releaseFocus() {
    outsideElements.forEach((el) => {
      if (el.dataset.originalTabindex !== undefined) {
        el.setAttribute("tabindex", el.dataset.originalTabindex);
        delete el.dataset.originalTabindex;
      } else {
        el.removeAttribute("tabindex");
      }
    });
    outsideElements = [];
  }

  function openModal(title) {
    if (titleElement && title) {
      titleElement.textContent = title;
    }

    if (modal.classList.contains("hidden")) {
      previouslyFocusedElement = document.activeElement;
      modal.classList.remove("hidden");
      document.body.classList.add("modal-is-open");
      trapFocus();
    }
  }

  function closeModal() {
    releaseFocus();
    modal.classList.add("hidden");
    document.body.classList.remove("modal-is-open");

    if (previouslyFocusedElement) {
      previouslyFocusedElement.focus();
    }

    const content = modal.querySelector("#modal-content");
    if (content) {
      content.innerHTML =
        '<div class="modal-loading-state"><div class="spinner"></div><p>Loading...</p></div>';
    }
  }

  document.body.addEventListener("openModal", (e) => {
    // HTMX triggered events pass the value in detail
    // detail can be: "Title", {title: "Title"}, or if multiple events triggered, it might be nested
    let title = e.detail;
    if (typeof title === "object" && title !== null) {
      title = title.title || title.value;
    }
    openModal(title);
  });

  document.body.addEventListener("closeModal", closeModal);

  document.addEventListener("click", (e) => {
    const openBtn = e.target.closest('[data-modal-action="open"]');
    if (openBtn) {
      const title = openBtn.getAttribute("title") || openBtn.dataset.modalTitle;
      openModal(title);
      return;
    }

    if (e.target.closest('[data-modal-action="close"]')) {
      closeModal();
    }
  });

  document.addEventListener("keydown", (e) => {
    if (
      e.key === "Escape" &&
      document.body.classList.contains("modal-is-open")
    ) {
      closeModal();
    }
  });
})();
