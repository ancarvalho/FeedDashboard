document.body.addEventListener("contentSwapped", (e) => {
  const target = e.detail?.target || document;

  target
    .querySelectorAll(
      ".widget-type-change_detection .collapsible-container",
    )
    .forEach((container) => {
      const collapseAfter = parseInt(
        container.dataset.collapseAfter,
        10,
      );
      if (collapseAfter <= 0) return;

      const items = container.querySelectorAll(".collapsible-item");
      items.forEach((item, index) => {
        item.classList.toggle("hidden-item", index >= collapseAfter);
      });

      const showMoreBtn = container
        .closest(".widget-actual-content")
        .querySelector(".show-more-btn");
      if (showMoreBtn) {
        showMoreBtn.addEventListener("click", () => {
          items.forEach((item, index) => {
            if (index >= collapseAfter) {
              item.classList.remove("hidden-item");
            }
          });
          showMoreBtn.style.display = "none";
        });
      }
    });
});
