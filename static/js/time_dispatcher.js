const TimeDispatcher = (() => {
  let lastSecond = -1;
  let lastMinute = -1;

  function tick() {
    const now = new Date();
    const currentSecond = now.getSeconds();
    const currentMinute = now.getMinutes();
    if (currentSecond !== lastSecond) {
      lastSecond = currentSecond;
      window.dispatchEvent(
        new CustomEvent("time:second", { detail: { date: now } }),
      );
      if (currentMinute !== lastMinute) {
        lastMinute = currentMinute;
        window.dispatchEvent(
          new CustomEvent("time:minute", { detail: { date: now } }),
        );
      }
    }
    requestAnimationFrame(tick);
  }

  function start() {
    tick();
  }

  return {
    start,
  };
})();

document.addEventListener("DOMContentLoaded", () => {
  TimeDispatcher.start();
});
