(function () {
  let openDropdown = null;

  function closeAllDropdowns() {
    if (openDropdown) {
      openDropdown.panel.classList.add("hidden");
      openDropdown.panel.classList.remove(
        "dropdown-panel-left",
        "dropdown-panel-up",
      );
      openDropdown.toggle.setAttribute("aria-expanded", "false");
      openDropdown = null;
    }
  }

  function openAndPositionDropdown(toggle, panel) {
    closeAllDropdowns();

    panel.style.visibility = "hidden";
    panel.classList.remove("hidden");

    requestAnimationFrame(() => {
      const toggleRect = toggle.getBoundingClientRect();
      const panelWidth = panel.offsetWidth;
      const panelHeight = panel.offsetHeight;
      const viewportWidth = window.innerWidth;
      const viewportHeight = window.innerHeight;

      panel.classList.remove(
        "dropdown-panel-left",
        "dropdown-panel-up",
      );

      if (toggleRect.right - panelWidth < 0) {
        panel.classList.add("dropdown-panel-left");
      } else if (toggleRect.right > viewportWidth) {
        if (toggleRect.left + panelWidth > viewportWidth) {
          panel.classList.add("dropdown-panel-left");
        }
      }

      if (
        toggleRect.bottom + panelHeight > viewportHeight &&
        toggleRect.top - panelHeight > 0
      ) {
        panel.classList.add("dropdown-panel-up");
      }

      panel.style.visibility = "visible";
      toggle.setAttribute("aria-expanded", "true");
      openDropdown = { toggle, panel };
    });
  }

  window.addEventListener("click", (e) => {
    const toggle = e.target.closest("[data-dropdown-toggle]");
    const dropdownContainer = e.target.closest(
      "[data-custom-dropdown]",
    );

    if (!dropdownContainer) {
      closeAllDropdowns();
      return;
    }

    if (toggle) {
      const panel = dropdownContainer.querySelector(
        "[data-dropdown-panel]",
      );
      if (!panel) return;

      if (openDropdown && openDropdown.toggle === toggle) {
        closeAllDropdowns();
      } else {
        openAndPositionDropdown(toggle, panel);
      }
      return;
    }

    if (e.target.closest("[data-dropdown-item]")) {
      closeAllDropdowns();
    }
  });

  window.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && openDropdown) {
      closeAllDropdowns();
    }
  });
})();
