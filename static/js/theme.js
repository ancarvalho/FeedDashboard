(function () {
  const themeKey = "dashboard_theme";
  const defaultTheme = "light";

  function applyTheme(theme) {
    const htmlEl = document.documentElement;
    htmlEl.className = htmlEl.className.replace(/\btheme-\S+/g, "");
    htmlEl.classList.add(`theme-${theme}`);
    htmlEl.setAttribute("data-theme", theme);
  }

  function updateThemeUI(theme) {
    const allSwitchers = document.querySelectorAll(
      "[data-custom-dropdown]",
    );

    allSwitchers.forEach((switcher) => {
      const themeButtons = switcher.querySelectorAll("[data-theme-id]");
      if (themeButtons.length === 0) return;

      themeButtons.forEach((button) => {
        const checkmark = button.querySelector(".icon-check-active");
        if (checkmark) {
          const isSelected = button.dataset.themeId === theme;
          checkmark.classList.toggle("hidden", !isSelected);
        }
      });
    });
  }

  const savedTheme = localStorage.getItem(themeKey) || defaultTheme;
  applyTheme(savedTheme);
  document.addEventListener("DOMContentLoaded", () => {
    updateThemeUI(savedTheme);
  });

  function handleThemeChange(event) {
    const button = event.target.closest("[data-theme-id]");
    if (!button) return;

    const newTheme = button.dataset.themeId;
    localStorage.setItem(themeKey, newTheme);
    applyTheme(newTheme);
    updateThemeUI(newTheme);
    document.body.dispatchEvent(
      new CustomEvent("themeChanged", { detail: { theme: newTheme } }),
    );
  }

  document.body.addEventListener("click", handleThemeChange);
})();
