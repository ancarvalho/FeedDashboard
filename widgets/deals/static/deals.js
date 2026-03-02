(function () {
  function capDealsItems(container) {
    if (!container || !container.querySelectorAll) return;

    const selector = ".deals-list-container[data-max-items], .deals-carousel-container[data-max-items]";
    
    // Find all matching elements within the container
    const found = container.querySelectorAll(selector);
    const cappedLists = Array.from(found);
    
    // Also check if the container itself matches the selector
    if (container.matches && container.matches(selector)) {
      cappedLists.push(container);
    }

    cappedLists.forEach((list) => {
      const maxItems = parseInt(list.dataset.maxItems, 10);
      if (isNaN(maxItems) || maxItems <= 0) return;

      console.log(`Deals JS: Capping list ${list.id} to ${maxItems} items. Current: ${list.children.length}`);

      while (list.children.length > maxItems) {
        // Since new deals are added at the top (afterbegin), we remove from the bottom (oldest).
        if (list.lastElementChild) {
          list.removeChild(list.lastElementChild);
        } else {
          break;
        }
      }
    });
  }

  document.body.addEventListener("contentSwapped", (e) => {
    const target = e.detail?.target;
    if (target) {
      // Small delay to ensure DOM is ready and other scripts (like collapsible) have had a look if needed
      // though for capping it's usually better to run immediately.
      capDealsItems(target);
    }
  });

  document.body.addEventListener("htmx:afterSwap", (e) => {
    if (e.detail.target) {
      capDealsItems(e.detail.target);
    }
  });

  // Initial pass
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", () => capDealsItems(document.body));
  } else {
    capDealsItems(document.body);
  }
})();
