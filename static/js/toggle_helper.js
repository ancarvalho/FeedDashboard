document.addEventListener("DOMContentLoaded", () => {
  const initVisibilityToggles = (container) => {
    const visibilityContainers = container.matches(
      "[data-visibility-container]",
    )
      ? [container]
      : container.querySelectorAll("[data-visibility-container]");

    visibilityContainers.forEach((visContainer) => {
      if (visContainer.dataset.visibilityInitialized) return;
      visContainer.dataset.visibilityInitialized = "true";

      const toggle = visContainer.querySelector(
        "[data-visibility-toggle]",
      );
      const target = visContainer.querySelector(
        "[data-visibility-target]",
      );
      const toggleClass =
        visContainer.dataset.visibilityClass || "is-hidden";

      if (!toggle || !target) {
        console.warn(
          "Visibility container is missing a [data-visibility-toggle] or [data-visibility-target] child.",
          visContainer,
        );
        return;
      }

      toggle.addEventListener("click", (event) => {
        event.preventDefault();
        target.classList.toggle(toggleClass);
      });
    });
  };

  initVisibilityToggles(document.body);

  document.body.addEventListener("contentSwapped", (event) => {
    initVisibilityToggles(event.detail.target);
  });

  const observer = new MutationObserver((mutations) => {
    mutations.forEach((mutation) => {
      if (mutation.addedNodes.length) {
        mutation.addedNodes.forEach((node) => {
          if (node.nodeType === Node.ELEMENT_NODE) {
            initVisibilityToggles(node);
          }
        });
      }
    });
  });
  observer.observe(document.body, { childList: true, subtree: true });
});
