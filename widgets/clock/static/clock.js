function initializeClockWidget(widget) {
  if (widget.dataset.clockInitialized) return;
  widget.dataset.clockInitialized = "true";

  const widgetId = widget.dataset.widgetId;
  const sound = widget.querySelector(".clock-widget-sound");

  const buttons = widget.querySelectorAll(".clock-bar-button");
  const panels = widget.querySelectorAll(".clock-view-panel");
  buttons.forEach((button) => {
    button.addEventListener("click", () => {
      const targetView = button.dataset.viewTarget;
      buttons.forEach((btn) => btn.classList.remove("active"));
      button.classList.add("active");
      panels.forEach((panel) => {
        panel.classList.toggle(
          "active",
          panel.dataset.view === targetView,
        );
      });
    });
  });

  const timeEl = widget.querySelector('[data-role="time"]');
  const dateEl = widget.querySelector('[data-role="date"]');
  function updateClock(now) {
    if (!timeEl || !dateEl) return;
    const timezone = widget.dataset.timezone;
    const format = widget.dataset.format;

    const timeOpts = {
      timeZone: timezone === "Local" ? undefined : timezone,
      hour: "numeric",
      minute: "2-digit",
    };

    if (!format.includes("no_seconds")) {
      timeOpts.second = "2-digit";
    }

    timeOpts.hour12 = !format.includes("24h");

    const dateOpts = {
      weekday: "short",
      month: "short",
      day: "numeric",
      year: "numeric",
      timeZone: timezone === "Local" ? undefined : timezone,
    };

    timeEl.textContent = now.toLocaleTimeString("en-US", timeOpts);
    dateEl.textContent = now.toLocaleDateString("en-US", dateOpts);
  }

  let timerInterval = null;
  let timerTotalSeconds = 0;
  let timerRunning = false;
  const timerDisplay = widget.querySelector(
    '[data-role="timer-display"]',
  );
  const hoursInput = widget.querySelector('[data-role="timer-hours"]');
  const minutesInput = widget.querySelector(
    '[data-role="timer-minutes"]',
  );
  const secondsInput = widget.querySelector(
    '[data-role="timer-seconds"]',
  );
  const startBtn = widget.querySelector('[data-role="timer-start"]');
  const pauseBtn = widget.querySelector('[data-role="timer-pause"]');
  const resetBtn = widget.querySelector('[data-role="timer-reset"]');
  const timerInputsContainer = widget.querySelector(".timer-inputs");

  function startTimer() {
    if (timerRunning) return;
    if (timerTotalSeconds <= 0) {
      let hours = parseInt(hoursInput.value) || 0;
      let minutes = parseInt(minutesInput.value) || 0;
      let seconds = parseInt(secondsInput.value) || 0;
      timerTotalSeconds = hours * 3600 + minutes * 60 + seconds;
    }

    if (timerTotalSeconds <= 0) return;

    timerRunning = true;
    timerInputsContainer.classList.add("hidden");
    startBtn.classList.add("hidden");
    pauseBtn.classList.remove("hidden");
    pauseBtn.textContent = "Pause";

    timerInterval = setInterval(() => {
      timerTotalSeconds--;
      updateTimerDisplay();
      if (timerTotalSeconds <= 0) {
        stopTimer(true);
      }
    }, 1000);
  }

  function stopTimer(ringAlarm = false) {
    clearInterval(timerInterval);
    timerInterval = null;
    timerRunning = false;

    if (timerTotalSeconds > 0) {
      pauseBtn.textContent = "Resume";
    } else {
      pauseBtn.classList.add("hidden");
      startBtn.classList.remove("hidden");
      timerInputsContainer.classList.remove("hidden");
    }

    if (ringAlarm) {
      if (sound) sound.play();
      alert("Timer Finished!");
    }
  }

  function resetTimer() {
    stopTimer();
    timerTotalSeconds = 0;
    updateTimerDisplay();
    timerInputsContainer.classList.remove("hidden");
    [hoursInput, minutesInput, secondsInput].forEach(
      (i) => (i.value = ""),
    );
  }

  function updateTimerDisplay() {
    const h = Math.floor(timerTotalSeconds / 3600);
    const m = Math.floor((timerTotalSeconds % 3600) / 60);
    const s = timerTotalSeconds % 60;
    timerDisplay.textContent = `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
  }

  startBtn.addEventListener("click", startTimer);
  pauseBtn.addEventListener("click", () => {
    if (timerRunning) {
      stopTimer();
    } else {
      startTimer();
    }
  });
  resetBtn.addEventListener("click", resetTimer);

  function checkAlarms(now) {
    const alarmsData = JSON.parse(widget.dataset.alarms || "[]");
    if (!Array.isArray(alarmsData)) return;

    const currentTime = `${String(now.getHours()).padStart(2, "0")}:${String(now.getMinutes()).padStart(2, "0")}`;

    alarmsData.forEach((alarm) => {
      const flag = `alarm_triggered_${widgetId}_${alarm.id}`;
      if (alarm.enabled && alarm.time === currentTime) {
        if (!sessionStorage.getItem(flag)) {
          sessionStorage.setItem(flag, "true");
          if (sound) sound.play();

          let alertMessage = "Alarm!";
          if (alarm.label) {
            alertMessage = `Alarm: ${alarm.label}`;
          }
          alert(alertMessage);

          const itemEl = widget.querySelector(
            `.alarm-item[data-id="${alarm.id}"]`,
          );
          if (itemEl) itemEl.classList.add("is-ringing");
        }
      } else {
        sessionStorage.removeItem(flag);
        const itemEl = widget.querySelector(
          `.alarm-item[data-id="${alarm.id}"]`,
        );
        if (itemEl) itemEl.classList.remove("is-ringing");
      }
    });
  }

  const format = widget.dataset.format;
  const eventToListen = format.includes("no_seconds")
    ? "time:minute"
    : "time:second";

  const clockUpdateHandler = (e) => updateClock(e.detail.date);
  const alarmCheckHandler = (e) => checkAlarms(e.detail.date);

  window.addEventListener(eventToListen, clockUpdateHandler);
  window.addEventListener("time:second", alarmCheckHandler);

  widget.addEventListener("htmx:beforeCleanup", () => {
    window.removeEventListener(eventToListen, clockUpdateHandler);
    window.removeEventListener("time:second", alarmCheckHandler);
    if (timerInterval) clearInterval(timerInterval);
  });
}

function initAllClockWidgets(container) {
  const widgets = container.matches(".clock-widget-container")
    ? [container]
    : container.querySelectorAll(".clock-widget-container");
  widgets.forEach(initializeClockWidget);
}

document.addEventListener("DOMContentLoaded", () => {
  initAllClockWidgets(document.body);
});

document.body.addEventListener("contentSwapped", (event) => {
  initAllClockWidgets(event.detail.target);
});
