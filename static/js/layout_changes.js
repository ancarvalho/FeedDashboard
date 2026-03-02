function getCurrentPageId() {
  const activePage = document.querySelector(
    ".dashboard-page-container.active",
  );
  return activePage
    ? activePage.id.replace("page-container-", "")
    : null;
}

document.body.addEventListener("widgetAdded", (e) => {
  const { pageId, parentSelector, html } = e.detail;
  const parent = document.querySelector(parentSelector);
  if (parent) {
    parent.insertAdjacentHTML("beforeend", html);
    const newEl = parent.lastElementChild;
    if (newEl) htmx.process(newEl);

    if (pageId === getCurrentPageId()) {
      document.body.dispatchEvent(
        new CustomEvent("contentSwapped", {
          detail: { type: "widgetAdded", target: parent },
        }),
      );
    }
  } else {
    console.warn(
      "Could not find parent selector for widgetAdded:",
      parentSelector,
    );
  }
});

document.body.addEventListener("removeElement", function (e) {
  const { pageId, targetSelector } = e.detail;
  const el = document.querySelector(targetSelector);
  if (el) {
    const parent = el.parentElement;
    el.style.transition = "opacity 0.3s ease-out";
    el.style.opacity = "0";
    setTimeout(() => {
      el.remove();
      if (pageId === getCurrentPageId()) {
        document.body.dispatchEvent(
          new CustomEvent("contentSwapped", {
            detail: { type: "widgetRemoved", target: parent },
          }),
        );
      }
    }, 300);
  } else {
    console.warn(
      "Could not find target selector for widgetRemoved:",
      targetSelector,
    );
  }
});

document.body.addEventListener("widgetUpdated", (e) => {
  const { pageId, targetSelector, html } = e.detail;
  const targetElement = document.querySelector(targetSelector);
  if (targetElement) {
    const parent = targetElement.parentElement;
    targetElement.insertAdjacentHTML("beforebegin", html);
    const newElement = targetElement.previousElementSibling;
    targetElement.remove();
    if (newElement) {
      htmx.process(newElement);
    }
    if (pageId === getCurrentPageId()) {
      document.body.dispatchEvent(
        new CustomEvent("contentSwapped", {
          detail: { type: "widgetUpdated", target: parent },
        }),
      );
    }
  } else {
    console.warn(
      "Could not find target selector for widgetUpdated:",
      targetSelector,
    );
  }
});

document.body.addEventListener("widgetMoved", (e) => {
  const {
    oldPageId,
    newPageId,
    widgetSelector,
    parentSelector,
    newIndex,
  } = e.detail;

  const widgetEl = document.querySelector(widgetSelector);
  const newParentEl = document.querySelector(parentSelector);

  if (widgetEl && newParentEl) {
    const oldParentEl = widgetEl.parentElement;

    widgetEl.classList.remove("is-paged-active");
    widgetEl.style.display = "";

    const childAtIndex = newParentEl.children[newIndex];
    if (childAtIndex) {
      newParentEl.insertBefore(widgetEl, childAtIndex);
    } else {
      newParentEl.appendChild(widgetEl);
    }

    const currentPageId = getCurrentPageId();

    if (oldPageId === currentPageId) {
      document.body.dispatchEvent(
        new CustomEvent("contentSwapped", {
          detail: { type: "widgetMoved_source", target: oldParentEl },
        }),
      );
    }
    if (newPageId === currentPageId && oldPageId !== newPageId) {
      document.body.dispatchEvent(
        new CustomEvent("contentSwapped", {
          detail: { type: "widgetMoved_dest", target: newParentEl },
        }),
      );
    }
  } else {
    console.warn("Could not find elements for widgetMoved:", {
      widget: widgetSelector,
      parent: parentSelector,
    });
  }
});

document.body.addEventListener("widgetReordered", (e) => {
  const { pageId, parentSelector, orderedIds } = e.detail;
  const parentEl = document.querySelector(parentSelector);
  if (parentEl) {
    const childrenMap = new Map();
    Array.from(parentEl.children).forEach((child) => {
      if (child.dataset.widgetId) {
        childrenMap.set(child.dataset.widgetId, child);
      }
    });
    orderedIds.forEach((id) => {
      const child = childrenMap.get(id);
      if (child) {
        parentEl.appendChild(child);
      }
    });
    if (pageId === getCurrentPageId()) {
      document.body.dispatchEvent(
        new CustomEvent("contentSwapped", {
          detail: {
            type: "widgetReordered",
            target: document.querySelector(parentSelector),
          },
        }),
      );
    }
  } else {
    console.warn(
      "Could not find parent selector for widgetReordered:",
      parentSelector,
    );
  }
});
