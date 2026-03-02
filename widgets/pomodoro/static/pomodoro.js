function initializePomodoroWidget(widgetElement) {
  if (widgetElement.pomodoroInitialized) return;

  const config = {
    focus: parseInt(widgetElement.dataset.focusDuration, 10) * 60,
    shortBreak:
      parseInt(widgetElement.dataset.shortBreakDuration, 10) * 60,
    longBreak:
      parseInt(widgetElement.dataset.longBreakDuration, 10) * 60,
    sessionsForLongBreak: parseInt(
      widgetElement.dataset.sessionsUntilLongBreak,
      10,
    ),
  };

  const elements = {
    minutes: widgetElement.querySelector('[data-role="minutes"]'),
    seconds: widgetElement.querySelector('[data-role="seconds"]'),
    status: widgetElement.querySelector('[data-role="status"]'),
    sessions: widgetElement.querySelector(
      '[data-role="sessions-display"]',
    ),
    startBtn: widgetElement.querySelector(
      '[data-pomodoro-action="start"]',
    ),
    pauseBtn: widgetElement.querySelector(
      '[data-pomodoro-action="pause"]',
    ),
    resetBtn: widgetElement.querySelector(
      '[data-pomodoro-action="reset"]',
    ),
    alertSound: widgetElement.querySelector("audio"),
  };

  let timerId = null;
  let state = {
    mode: "focus",
    timeLeft: config.focus,
    sessionCount: 0,
    isRunning: false,
  };

  function updateDisplay() {
    const mins = Math.floor(state.timeLeft / 60)
      .toString()
      .padStart(2, "0");
    const secs = (state.timeLeft % 60).toString().padStart(2, "0");
    elements.minutes.textContent = mins;
    elements.seconds.textContent = secs;
    document.title = `${mins}:${secs} - ${elements.status.textContent}`;
  }

  function renderSessionDots() {
    elements.sessions.innerHTML = "";
    for (let i = 0; i < config.sessionsForLongBreak; i++) {
      const dot = document.createElement("div");
      dot.className = "session-dot";
      if (i < state.sessionCount) {
        dot.classList.add("completed");
      }
      elements.sessions.appendChild(dot);
    }
  }

  function switchMode() {
    state.isRunning = false;
    clearInterval(timerId);
    timerId = null;
    elements.alertSound.play();
    Notification.requestPermission().then((perm) => {
      if (perm === "granted") {
        new Notification("Pomodoro Timer", {
          body: `${elements.status.textContent} session complete!`,
        });
      }
    });

    if (state.mode === "focus") {
      state.sessionCount++;
      if (state.sessionCount % config.sessionsForLongBreak === 0) {
        state.mode = "longBreak";
        state.timeLeft = config.longBreak;
        elements.status.textContent = "Time for a Long Break";
        widgetElement.className =
          "widget-actual-content pomodoro-content state-break";
      } else {
        state.mode = "shortBreak";
        state.timeLeft = config.shortBreak;
        elements.status.textContent = "Time for a Short Break";
        widgetElement.className =
          "widget-actual-content pomodoro-content state-break";
      }
    } else {
      state.mode = "focus";
      state.timeLeft = config.focus;
      elements.status.textContent = "Time to Focus!";
      widgetElement.className =
        "widget-actual-content pomodoro-content state-focus";
    }
    updateDisplay();
    renderSessionDots();
    elements.startBtn.style.display = "";
    elements.pauseBtn.style.display = "none";
  }

  function tick() {
    state.timeLeft--;
    updateDisplay();
    if (state.timeLeft <= 0) {
      switchMode();
    }
  }

  function startTimer() {
    if (state.isRunning) return;
    state.isRunning = true;
    timerId = setInterval(tick, 1000);
    elements.startBtn.style.display = "none";
    elements.pauseBtn.style.display = "";
  }

  function pauseTimer() {
    state.isRunning = false;
    clearInterval(timerId);
    timerId = null;
    elements.startBtn.style.display = "";
    elements.pauseBtn.style.display = "none";
  }

  function resetTimer() {
    pauseTimer();
    state.mode = "focus";
    state.timeLeft = config.focus;
    state.sessionCount = 0;
    elements.status.textContent = "Time to Focus!";
    widgetElement.className =
      "widget-actual-content pomodoro-content state-focus";
    updateDisplay();
    renderSessionDots();
  }

  elements.startBtn.addEventListener("click", startTimer);
  elements.pauseBtn.addEventListener("click", pauseTimer);
  elements.resetBtn.addEventListener("click", resetTimer);

  resetTimer();
  widgetElement.pomodoroInitialized = true;
}

function initializeAllPomodoroWidgets() {
  document
    .querySelectorAll(".pomodoro-widget-chrome")
    .forEach(initializePomodoroWidget);
}
document.addEventListener(
  "DOMContentLoaded",
  initializeAllPomodoroWidgets,
);
document.body.addEventListener("contentSwapped", (event) => {
  const target = event.detail.target;
  if (target.matches(".pomodoro-widget-chrome"))
    initializePomodoroWidget(target);
  target
    .querySelectorAll(".pomodoro-widget-chrome")
    .forEach(initializePomodoroWidget);
});
console.log("pomodoro.js loaded.");
