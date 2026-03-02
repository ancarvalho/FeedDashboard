(function () {
  const MODE = {
    INACTIVE: "inactive",
    QUICK_ADD: "quick_add",
    WIDGET_COMMAND: "widget_command",
  };

  const HOTKEYS = "123456qwertasdfgzxcvb7890yuiophjklnm".split("");
  let currentState = MODE.INACTIVE;
  let keyMap = new Map();
  let selectedWidget = null;
  let isModalWithHotkeysOpen = false;
  let isListening = false;

  function showHints(elements, hintGenerator) {
    keyMap.clear();
    elements.forEach((el, index) => {
      if (index < HOTKEYS.length) {
        const key = HOTKEYS[index];
        keyMap.set(key, el);

        let hint = el.querySelector(".command-hint");
        if (!hint) {
          hint = document.createElement("div");
          hint.className = "command-hint";
          hint.dataset.key = key;
          el.prepend(hint);
        }
        hint.innerHTML = hintGenerator(key);
        setTimeout(() => hint.classList.add("visible"), 10);
        el.classList.add("command-mode-targetable");
      }
    });
  }

  function selectWidget(key) {
    const targetWidget = keyMap.get(key);

    if (targetWidget) {
      if (selectedWidget) {
        selectedWidget.classList.remove("command-mode-selected");
      }

      selectedWidget = targetWidget;
      selectedWidget.classList.add("command-mode-selected");
      selectedWidget.scrollIntoView({
        behavior: "smooth",
        block: "center",
        inline: "center",
      });

      selectedWidget.setAttribute("tabindex", "-1");
      selectedWidget.focus({ preventScroll: true });
      const hint = selectedWidget.querySelector(".command-hint");
      if (hint) {
        hint.innerHTML = `<span class="action-key">T</span>edit <span class="action-key">D</span>delete <span class="action-key">F</span>force`;
      }

      document
        .querySelectorAll(".command-hint.visible")
        .forEach((h) => {
          if (h.parentElement !== selectedWidget) {
            h.classList.remove("visible");
          }
        });
    }
  }

  function executeAction(key) {
    if (!selectedWidget) return;

    let buttonToClick = null;
    switch (key) {
      case "t":
        buttonToClick = selectedWidget.querySelector(
          '[hx-get*="/edit-form"]',
        );
        break;
      case "d":
        buttonToClick = selectedWidget.querySelector("[hx-delete]");
        break;
      case "f":
        buttonToClick = selectedWidget.querySelector(
          '[hx-post*="/force-update"]',
        );
        break;
    }

    if (buttonToClick) {
      if (key === "d") {
        htmx.trigger(buttonToClick, "click");
      } else {
        buttonToClick.click();
      }
    }
    selectedWidget.removeAttribute("tabindex");
    hideHints();
  }

  function hideHints() {
    document
      .querySelectorAll(".command-hint")
      .forEach((hint) => hint.remove());
    document
      .querySelectorAll(
        ".command-mode-targetable, .command-mode-selected",
      )
      .forEach((el) => {
        el.classList.remove(
          "command-mode-targetable",
          "command-mode-selected",
        );
      });
    keyMap.clear();
    selectedWidget = null;
    currentState = MODE.INACTIVE;
  }

  function activateQuickAddMode() {
    const modal = document.getElementById("mainModal");
    const activePanel = modal?.querySelector(".tab-panel.active");
    if (!activePanel) return;

    const widgetItems = activePanel.querySelectorAll(
      ".widget-type-select-item",
    );
    if (widgetItems.length === 0) return;

    currentState = MODE.QUICK_ADD;
    showHints(widgetItems, (key) => key.toUpperCase());
  }

  function activateWidgetCommandMode() {
    const activePage = document.querySelector(
      ".dashboard-page-container.active",
    );
    if (!activePage) return;

    const widgets = activePage.querySelectorAll(".widget");
    if (widgets.length === 0) return;

    currentState = MODE.WIDGET_COMMAND;
    showHints(widgets, (key) => key);
  }

  function handleKeyDown(e) {
    if (e.ctrlKey && e.altKey && currentState === MODE.INACTIVE) {
      e.preventDefault();
      const modal = document.getElementById("mainModal");
      const isAddWidgetModalVisible =
        modal &&
        !modal.classList.contains("hidden") &&
        modal.querySelector(".widget-type-list");
      const isEditMode = document.body.classList.contains(
        "editing-mode-active",
      );

      if (isAddWidgetModalVisible) {
        activateQuickAddMode();
      } else if (isEditMode) {
        activateWidgetCommandMode();
      }
      return;
    }

    if (currentState === MODE.INACTIVE) return;

    const key = e.key.toLowerCase();

    if (key === "escape") {
      hideHints();
      return;
    }

    if (currentState === MODE.QUICK_ADD) {
      if (keyMap.has(key)) {
        e.preventDefault();
        keyMap.get(key).click();
        hideHints();
      }
    } else if (currentState === MODE.WIDGET_COMMAND) {
      e.preventDefault();
      e.stopPropagation();
      if (!selectedWidget) {
        if (keyMap.has(key)) {
          selectWidget(key);
        }
      } else {
        executeAction(key);
      }
    }
  }

  function handleKeyUp(e) {
    if (
      (e.key === "Control" || e.key === "Alt") &&
      currentState !== MODE.INACTIVE &&
      !selectedWidget
    ) {
      hideHints();
    }
  }

  function addListeners() {
    if (!isListening) {
      window.addEventListener("keydown", handleKeyDown);
      window.addEventListener("keyup", handleKeyUp);
      isListening = true;
    }
  }

  function removeListeners() {
    window.removeEventListener("keydown", handleKeyDown);
    window.removeEventListener("keyup", handleKeyUp);
    isListening = false;
  }

  document.body.addEventListener("openModal", () => {
    setTimeout(() => {
      const modal = document.getElementById("mainModal");
      const isAddWidgetModal =
        modal && modal.querySelector(".widget-type-list");

      if (isAddWidgetModal) {
        isModalWithHotkeysOpen = true;
        addListeners();
        modal.querySelectorAll(".tab-item").forEach((tab) => {
          tab.addEventListener("click", hideHints);
        });
      }
    }, 200);
  });

  document.body.addEventListener("closeModal", () => {
    hideHints();
    isModalWithHotkeysOpen = false;
    if (!document.body.classList.contains("editing-mode-active")) {
      removeListeners();
    }
  });

  document.body.addEventListener("editModeOn", () => {
    addListeners();
  });

  document.body.addEventListener("editModeOff", () => {
    hideHints();
    if (!isModalWithHotkeysOpen) {
      removeListeners();
    }
  });
})();
