(function () {
  const alertSound = new Audio("/static/sounds/alert.mp3");

  function playAlert() {
    alertSound.play().catch((e) => {
      console.warn("Basketball: Sound alert blocked:", e.message);
    });
  }

  function handleScoreAnimations(container) {
    if (!container) return;
    const scores = container.querySelectorAll(".bball-match-score");
    scores.forEach((s) => {
      const newValue = s.textContent.trim();
      const oldValue = s.dataset.oldScoreValue;
      if (oldValue && newValue !== oldValue) {
        s.classList.add("score-changed-flash");
        setTimeout(() => s.classList.remove("score-changed-flash"), 2100);
      }
      s.dataset.oldScoreValue = newValue;
    });
  }

  document.body.addEventListener("htmx:beforeSwap", (event) => {
    const target = event.detail.target;
    if (!target) return;
    const scores = target.querySelectorAll(".bball-match-score");
    scores.forEach((s) => s.dataset.oldScoreValue = s.textContent.trim());
  });

  document.body.addEventListener("contentSwapped", (event) => {
    handleScoreAnimations(event.detail?.target);
  });

  document.body.addEventListener("htmx:afterSwap", (event) => {
    handleScoreAnimations(event.detail.target);
  });

  document.body.addEventListener("sound_alert:basket", () => {
    console.log("Basketball: Score change detected!");
    playAlert();
  });
})();
