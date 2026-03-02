window.dashboardApp = window.dashboardApp || {};
window.dashboardApp.switchPage = (pageId) => {
  const mainContent = document.getElementById("main-content");
  const allPageNavItems = document.querySelectorAll(".page-nav-item");
  const desktopAddBtn = document.getElementById("add-root-widget-btn");
  const mobileAddBtn = document.getElementById(
    "add-root-widget-btn-mobile",
  );

  mainContent
    .querySelectorAll(".dashboard-page-container")
    .forEach((page) => {
      page.classList.remove("active");
    });
  const targetPage = document.getElementById(
    `page-container-${pageId}`,
  );
  if (targetPage) {
    targetPage.classList.add("active");
  }

  let newTitle = "Dashboard";
  allPageNavItems.forEach((navItem) => {
    const isActive = navItem.dataset.pageId === pageId;
    navItem.classList.toggle("active", isActive);
    if (isActive) {
      newTitle = navItem.textContent.trim();
    }
  });
  document.title = `${newTitle} - Dashboard`;

  const newHxGetUrl = `/widgets/add-form?page_id=${pageId}&parent_id=`;
  if (desktopAddBtn) {
    desktopAddBtn.setAttribute("hx-get", newHxGetUrl);
    htmx.process(desktopAddBtn);
  }
  if (mobileAddBtn) {
    mobileAddBtn.setAttribute("hx-get", newHxGetUrl);
    htmx.process(mobileAddBtn);
  }

  if (window.location.pathname !== `/page/${pageId}`) {
    history.pushState({ pageId: pageId }, "", `/page/${pageId}`);
  }

  document.body.dispatchEvent(
    new CustomEvent("pageSwitched", { detail: { pageId: pageId } }),
  );
};

function getCurrentPageId() {
  const activePage = document.querySelector(
    ".dashboard-page-container.active",
  );
  return activePage
    ? activePage.id.replace("page-container-", "")
    : null;
}

function initializePageSortable() {
  const list = document.getElementById("manage-pages-list-container");
  if (list && list.querySelector(".manage-pages-list")) {
    new Sortable(list.querySelector(".manage-pages-list"), {
      animation: 150,
      handle: ".drag-handle",
      ghostClass: "sortable-ghost-widget",
      onEnd: function () {
        const form = document.getElementById("page-order-form");
        if (form) {
          htmx.trigger(form, "reorder");
        }
      },
    });
  }
}

document.body.addEventListener("htmx:afterSwap", (event) => {
  if (
    event.detail.target.id === "modal-content" &&
    document.getElementById("manage-pages-modal-content")
  ) {
    initializePageSortable();
  }
});

document.addEventListener("DOMContentLoaded", () => {
  const brandLink = document.querySelector(".navbar-brand");

  if (!brandLink) {
    console.error("Core page management components not found.");
    return;
  }

  document.querySelectorAll(".page-nav-links").forEach((nav) => {
    nav.addEventListener("click", (e) => {
      const navItem = e.target.closest(".page-nav-item");
      if (navItem) {
        e.preventDefault();
        const pageId = navItem.dataset.pageId;
        if (pageId) {
          window.dashboardApp.switchPage(pageId);
        }
      }
    });
  });

  brandLink.addEventListener("click", (e) => {
    e.preventDefault();
    const defaultNavItem =
      document.querySelector(
        '.page-nav-item[data-is-default="true"]',
      ) || document.querySelector(".page-nav-item");
    if (defaultNavItem) {
      window.dashboardApp.switchPage(defaultNavItem.dataset.pageId);
    }
  });

  document.body.addEventListener("pageAdded", (e) => {
    const { navHtml, pageHtml } = e.detail;

    document.querySelectorAll(".page-nav-links").forEach((nav) => {
      nav.insertAdjacentHTML("beforeend", navHtml);
      htmx.process(nav.lastElementChild);
    });

    document
      .getElementById("main-content")
      .insertAdjacentHTML("beforeend", pageHtml);
    htmx.process(
      document.getElementById("main-content").lastElementChild,
    );
  });

  document.body.addEventListener("pageUpdated", (e) => {
    const { pageId, newName, isNowDefault } = e.detail;
    document
      .querySelectorAll(`.page-nav-item[data-page-id="${pageId}"]`)
      .forEach((navItem) => {
        navItem.textContent = newName;
        if (isNowDefault) {
          document
            .querySelectorAll(".page-nav-item")
            .forEach((item) => (item.dataset.isDefault = "false"));
          navItem.dataset.isDefault = "true";
        }
      });
  });

  document.body.addEventListener("pageRemoved", (e) => {
    const { pageId: deletedPageId, newActivePageId } = e.detail;
    const currentPageId = getCurrentPageId();

    document
      .querySelectorAll(
        `.page-nav-item[data-page-id="${deletedPageId}"]`,
      )
      .forEach((item) => item.remove());
    const pageContainer = document.getElementById(
      `page-container-${deletedPageId}`,
    );
    if (pageContainer) pageContainer.remove();

    if (currentPageId === deletedPageId) {
      window.dashboardApp.switchPage(newActivePageId);
    }
  });

  document.body.addEventListener("pagesReordered", (e) => {
    const { orderedIds } = e.detail;
    const pageNavContainers =
      document.querySelectorAll(".page-nav-links");

    if (orderedIds) {
      pageNavContainers.forEach((container) => {
        const childrenMap = new Map();
        Array.from(container.children).forEach((child) => {
          if (child.dataset.pageId) {
            childrenMap.set(child.dataset.pageId, child);
          }
        });

        container.innerHTML = "";
        orderedIds.forEach((id) => {
          const child = childrenMap.get(id);
          if (child) {
            container.appendChild(child);
          }
        });
      });
    }
  });

  const initialActivePage = document.querySelector(
    ".dashboard-page-container.active",
  );
  if (initialActivePage) {
    const initialPageId = initialActivePage.id.replace(
      "page-container-",
      "",
    );
    window.dashboardApp.switchPage(initialPageId);
  }

  if (window.dashboardApp && window.dashboardApp.shortcuts) {
    window.dashboardApp.shortcuts.register(
      "ArrowRight",
      () => {
        const allNavs = document.querySelectorAll(".page-nav-item");
        const activeNav = document.querySelector(
          ".page-nav-item.active",
        );
        if (!activeNav || allNavs.length <= 1) return;
        const activeIndex = Array.from(allNavs).indexOf(activeNav);
        const nextIndex = (activeIndex + 1) % allNavs.length;
        const nextPageId = allNavs[nextIndex].dataset.pageId;
        window.dashboardApp.switchPage(nextPageId);
      },
      "Next Page",
    );

    window.dashboardApp.shortcuts.register(
      "ArrowLeft",
      () => {
        const allNavs = document.querySelectorAll(".page-nav-item");
        const activeNav = document.querySelector(
          ".page-nav-item.active",
        );
        if (!activeNav || allNavs.length <= 1) return;
        const activeIndex = Array.from(allNavs).indexOf(activeNav);
        const prevIndex =
          (activeIndex - 1 + allNavs.length) % allNavs.length;
        const prevPageId = allNavs[prevIndex].dataset.pageId;
        window.dashboardApp.switchPage(prevPageId);
      },
      "Previous Page",
    );

    window.dashboardApp.shortcuts.register(
      "a",
      () => {
        const addBtn = document.body.classList.contains(
          "editing-mode-active",
        )
          ? document.getElementById("add-root-widget-btn")
          : null;
        if (addBtn) addBtn.click();
      },
      "Add Widget (in Edit Mode)",
    );
  }
});

document.body.addEventListener("switchPage", (event) => {
  if (evt.detail && evt.detail.pageId) {
    window.dashboardApp.switchPage(event.detail.pageId);
  }
});
