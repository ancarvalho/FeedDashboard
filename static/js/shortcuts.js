(function () {
  const shortcuts = new Map();

  function register(keyCombination, action, helpText) {
    const keys = keyCombination
      .toLowerCase()
      .split("+")
      .map((k) => k.trim());
    const primaryKey = keys.pop();

    const shortcut = {
      primaryKey: primaryKey,
      modifiers: new Set(keys),
      action: action,
      helpText: helpText,
    };

    if (!shortcuts.has(primaryKey)) {
      shortcuts.set(primaryKey, []);
    }
    shortcuts.get(primaryKey).push(shortcut);
  }

  document.addEventListener("keydown", (e) => {
    if (e.target.matches("input, textarea, [contenteditable]")) {
      if (e.key === "Escape") {
        e.target.blur();
      }
      return;
    }

    const key = e.key.toLowerCase();

    if (key === "?") {
      e.preventDefault();
      window.dashboardApp.shortcuts.showHelp();
      return;
    }

    if (!shortcuts.has(key)) {
      return;
    }

    const pressedModifiers = new Set();
    if (e.ctrlKey) pressedModifiers.add("ctrl");
    if (e.metaKey) pressedModifiers.add("meta");
    if (e.altKey) pressedModifiers.add("alt");
    if (e.shiftKey) pressedModifiers.add("shift");

    const potentialMatches = shortcuts.get(key);

    for (const shortcut of potentialMatches) {
      if (areSetsEqual(shortcut.modifiers, pressedModifiers)) {
        e.preventDefault();
        shortcut.action(e);
        return;
      }
    }
  });

  function areSetsEqual(setA, setB) {
    if (setA.size !== setB.size) return false;
    for (const item of setA) {
      if (!setB.has(item)) return false;
    }
    return true;
  }

  function showHelp() {
    const modalContent = document.getElementById("modal-content");
    if (!modalContent) return;

    let html = `<div class="shortcuts-help-modal"><ul><li><div><kbd>?</kbd></div><span>Show this help menu</span></li>`;

    for (const group of shortcuts.values()) {
      for (const shortcut of group) {
        const keysHtml = Array.from(shortcut.modifiers)
          .map((m) => `<kbd>${m}</kbd>`)
          .join(" + ");
        html += `<li><div><kbd>${shortcut.primaryKey}</kbd>${keysHtml ? `<span>+ ${keysHtml}</span>` : ""}</div><span>${shortcut.helpText}</span></li>`;
      }
    }

    html += `<li><div><kbd>ctrl</kbd><span>+ <kbd>alt</kbd></span></div><span>Quick Add/Select (in Edit Mode)</span></li>`;
    html += "</ul></div>";

    modalContent.innerHTML = html;
    document.body.dispatchEvent(
      new CustomEvent("openModal", {
        detail: { value: "Keyboard Shortcuts" },
      }),
    );
  }

  window.dashboardApp = window.dashboardApp || {};
  window.dashboardApp.shortcuts = {
    register,
    showHelp,
  };

  document.addEventListener("DOMContentLoaded", () => {
    if (window.dashboardApp && window.dashboardApp.shortcuts) {
      window.dashboardApp.shortcuts.register(
        "alt+b",
        (e) => {
          const backBtn = document.getElementById(
            "widget-config-back-btn",
          );
          if (backBtn && backBtn.offsetParent !== null) {
            backBtn.click();
          }
        },
        "Back (in widget wizard)",
      );

      window.dashboardApp.shortcuts.register(
        "ctrl+Enter",
        (e) => {
          const activeModal = document.querySelector(
            "#mainModal:not(.hidden)",
          );
          if (activeModal) {
            const quickSubmitForm = activeModal.querySelector(
              ".supports-quick-submit",
            );
            if (quickSubmitForm) {
              const submitButton = quickSubmitForm.querySelector(
                'button[type="submit"]',
              );
              if (submitButton) {
                e.preventDefault();
                submitButton.click();
                return;
              }
            }
          }
        },
        "Save/Add (in widget wizard)",
      );

      window.dashboardApp.shortcuts.register(
        "p",
        () => {
          if (document.body.classList.contains("editing-mode-active")) {
            const managePagesBtn =
              document.getElementById("manage-pages-btn");
            if (managePagesBtn) {
              managePagesBtn.click();
            }
          }
        },
        "Manage Pages (in Edit Mode)",
      );
    }
  });
})();
