document.addEventListener("DOMContentLoaded", () => {
  const POPOVER_CLASS = "popover";
  const VISIBLE_CLASS = "is-visible";
  let activePopover = null;
  let activeTrigger = null;
  let hideTimeout;

  function createPopover(triggerEl) {
    const popover = document.createElement("div");
    popover.className = POPOVER_CLASS;
    const contentEl = triggerEl.querySelector("[data-popover-html]");
    if (contentEl) {
      popover.innerHTML = contentEl.innerHTML;
    }
    document.body.appendChild(popover);
    return popover;
  }

  function showPopover(triggerEl) {
    clearTimeout(hideTimeout);
    if (triggerEl === activeTrigger) {
      return;
    }

    if (activePopover) {
      hidePopover(true);
    }

    const popover = createPopover(triggerEl);
    activePopover = popover;
    activeTrigger = triggerEl;

    positionPopover(triggerEl, popover);

    requestAnimationFrame(() => {
      popover.classList.add(VISIBLE_CLASS);
    });
  }

  function hidePopover(immediate = false) {
    if (activePopover) {
      const popoverToHide = activePopover;

      const removePopover = () => {
        if (popoverToHide && popoverToHide.parentNode) {
          popoverToHide.remove();
        }
        if (activePopover === popoverToHide) {
          activePopover = null;
          activeTrigger = null;
        }
      };

      popoverToHide.classList.remove(VISIBLE_CLASS);

      if (immediate) {
        removePopover();
      } else {
        popoverToHide.addEventListener("transitionend", removePopover, {
          once: true,
        });
      }
    }
  }

  function positionPopover(triggerEl, popover) {
    const triggerRect = triggerEl.getBoundingClientRect();
    const position = triggerEl.dataset.popoverPosition || "above";
    const margin = triggerEl.dataset.popoverMargin
      ? parseFloat(triggerEl.dataset.popoverMargin) * 16
      : 8;
    popover.style.maxWidth =
      triggerEl.dataset.popoverMaxWidth || "300px";

    const popoverRect = popover.getBoundingClientRect();
    let top, left;

    switch (position) {
      case "below":
        top = triggerRect.bottom + margin;
        left =
          triggerRect.left +
          triggerRect.width / 2 -
          popoverRect.width / 2;
        break;
      case "left":
        top =
          triggerRect.top +
          triggerRect.height / 2 -
          popoverRect.height / 2;
        left = triggerRect.left - popoverRect.width - margin;
        break;
      case "right":
        top =
          triggerRect.top +
          triggerRect.height / 2 -
          popoverRect.height / 2;
        left = triggerRect.right + margin;
        break;
      case "above":
      default:
        top = triggerRect.top - popoverRect.height - margin;
        left =
          triggerRect.left +
          triggerRect.width / 2 -
          popoverRect.width / 2;
        break;
    }

    if (left < margin) left = margin;
    if (left + popoverRect.width > window.innerWidth - margin)
      left = window.innerWidth - popoverRect.width - margin;
    if (top < margin) top = triggerRect.bottom + margin;
    if (top + popoverRect.height > window.innerHeight - margin)
      top = triggerRect.top - popoverRect.height - margin;

    popover.style.top = `${top}px`;
    popover.style.left = `${left}px`;
    popover.style.position = "fixed";
  }

  function handleMouseEnter(event) {
    const triggerEl = event.currentTarget;
    showPopover(triggerEl);
  }

  function handleMouseLeave(event) {
    hideTimeout = setTimeout(() => {
      hidePopover();
    }, 100);
  }

  function initializePopovers(container) {
    const triggers = container.querySelectorAll(
      '[data-popover-type="html"]',
    );
    triggers.forEach((trigger) => {
      if (trigger.dataset.popoverInitialized) return;
      trigger.dataset.popoverInitialized = "true";

      trigger.addEventListener("mouseenter", handleMouseEnter);
      trigger.addEventListener("mouseleave", handleMouseLeave);
      trigger.addEventListener("click", (e) => {
        if (trigger.querySelector("[data-popover-html]")) {
          e.preventDefault();
        }
      });
    });
  }

  initializePopovers(document.body);

  document.body.addEventListener("contentSwapped", (event) => {
    initializePopovers(event.target);
  });

  const observer = new MutationObserver((mutations) => {
    mutations.forEach((mutation) => {
      if (mutation.addedNodes.length) {
        mutation.addedNodes.forEach((node) => {
          if (node.nodeType === Node.ELEMENT_NODE) {
            initializePopovers(node);
          }
        });
      }
    });
  });

  observer.observe(document.body, { childList: true, subtree: true });
});
