(function () {
  const TICK_INTERVAL_MS = 10000; // 10 seconds is plenty for "ago" updates
  let globalTickerInterval = null;

  /**
   * Formats a date into a relative time string (e.g. "5m ago", "2h ago", "soon").
   */
  window.formatTimeElapsed = function (date) {
    if (!date) return "";

    const now = new Date();
    const diffMs = now - date; // Difference in milliseconds
    const seconds = Math.floor(Math.abs(diffMs) / 1000);
    const isFuture = diffMs < 0;

    // Thresholds
    const minute = 60;
    const hour = 3600; // 60 * 60
    const day = 86400; // 24 * 60 * 60
    const month = 2629743; // Average month (30.44 days)
    const year = 31556926; // Average year (365.24 days)

    if (seconds < minute) {
      return isFuture ? "soon" : "just now";
    }

    let res = "";
    if (seconds < hour) {
      res = `${Math.floor(seconds / minute)}m`;
    } else if (seconds < day) {
      res = `${Math.floor(seconds / hour)}h`;
    } else if (seconds < month) {
      res = `${Math.floor(seconds / day)}d`;
    } else if (seconds < year) {
      res = `${Math.floor(seconds / month)}mo`;
    } else {
      res = `${Math.floor(seconds / year)}y`;
    }

    return isFuture ? `in ${res}` : `${res} ago`;
  };

  /**
   * Parses a timestamp string (Unix or ISO) into a Date object.
   */
  function parseTimestamp(ts) {
    if (!ts) return null;
    let date;
    if (/^-?\d+$/.test(ts)) {
      let val = parseInt(ts, 10);
      // Handle Golang Unix timestamps (seconds vs milliseconds)
      if (Math.abs(val) < 10000000000) {
        val = val * 1000;
      }
      date = new Date(val);
    } else {
      date = new Date(ts);
    }
    return isNaN(date.getTime()) ? null : date;
  }

  function parseUpdateFrequency(freqStr) {
    if (!freqStr) return 60 * 1000;
    const match = freqStr.match(/^(\d+)([smh])$/);
    if (!match) return 60 * 1000;

    const value = parseInt(match[1], 10);
    const unit = match[2];

    switch (unit) {
      case "s":
        return value * 1000;
      case "m":
        return value * 60 * 1000;
      case "h":
        return value * 60 * 60 * 1000;
      default:
        return 60 * 1000;
    }
  }

  /**
   * Formats elements with data-utc-time or data-utc-date.
   * These are usually togglable between local and relative time.
   */
  function formatUtcToLocal(container = document.body) {
    if (!container) return;
    
    const elements = container.querySelectorAll 
      ? container.querySelectorAll("[data-utc-time], [data-utc-date]") 
      : (container.dataset && (container.dataset.utcTime || container.dataset.utcDate) ? [container] : []);

    elements.forEach(el => {
      if (el.dataset.timeFormatted === "true") return;

      const isDateOnly = el.hasAttribute('data-utc-date');
      const utcTimestamp = isDateOnly ? el.dataset.utcDate : el.dataset.utcTime;
      const date = parseTimestamp(utcTimestamp);

      if (!date) return;

      const fullDateStr = date.toLocaleString(undefined, {
           dateStyle: 'full', 
           timeStyle: isDateOnly ? undefined : 'medium'
      });

      let displayStr = "";
      if (isDateOnly) {
        displayStr = date.toLocaleDateString(undefined, {
          month: "short",
          day: "numeric",
          year: new Date().getFullYear() !== date.getFullYear() ? 'numeric' : undefined
        });
      } else {
        displayStr = date.toLocaleString(undefined, {
          month: "short",
          day: "numeric",
          hour: "2-digit",
          minute: "2-digit",
          hour12: false,
        });
      }

      const relativeTime = window.formatTimeElapsed(date);
      const originalContent = el.textContent.trim();
      let prefix = el.dataset.originalPrefix || "";
      
      if (!prefix && originalContent.includes(": ")) {
         const parts = originalContent.split(": ");
         if (parts.length > 1 && parts[0].length < 20) {
             prefix = parts[0] + ":";
         }
      }
      
      const formatWithPrefix = (val) => prefix ? `${prefix} ${val}` : val;

      el.dataset.localDisplay = formatWithPrefix(displayStr);
      el.dataset.relativeDisplay = formatWithPrefix(relativeTime);
      el.dataset.localFull = fullDateStr;

      // Initial state: Absolute Time
      el.textContent = el.dataset.localDisplay;
      el.title = `${relativeTime} (${fullDateStr})`;

      el.dataset.timeFormatted = "true";
      el.style.cursor = "help";

      el.addEventListener("click", (e) => {
         e.stopPropagation();
         e.preventDefault();
         const currentText = el.textContent;
         el.textContent = (currentText === el.dataset.localDisplay) ? el.dataset.relativeDisplay : el.dataset.localDisplay;
      });
    });
  }

  /**
   * Updates elements with data-created-at (used for auto-refreshing relative time).
   */
  function updateCreatedAtElement(el) {
    const timestampStr = el.dataset.createdAt;
    const date = parseTimestamp(timestampStr);
    if (!date) return;

    const newTimeText = window.formatTimeElapsed(date);
    const fullDateStr = date.toLocaleString();

    // 1. Update text content if not titleOnly
    if (!el.dataset.titleOnly && el.textContent !== newTimeText) {
      if (el.children.length === 0) {
        el.textContent = newTimeText;
      }
    }

    // 2. Update title (tooltip)
    if (el.dataset.titleFormat) {
      const newTitle = el.dataset.titleFormat.replace("%s", newTimeText);
      if (el.getAttribute("title") !== newTitle) {
        el.setAttribute("title", newTitle);
      }
    } else {
      // Logic similar to utc-to-local: show both relative and absolute in title
      const combinedTitle = `${newTimeText} (${fullDateStr})`;
      if (el.getAttribute("title") !== combinedTitle) {
        el.setAttribute("title", combinedTitle);
      }
    }

    el.dataset.lastUpdatedTick = Date.now();
  }

  /**
   * Global tick to refresh all auto-updating time elements.
   */
  function globalTick() {
    const now = Date.now();

    // 1. Handle auto-refreshing [data-created-at] elements
    const createdElements = document.querySelectorAll("[data-created-at]");
    createdElements.forEach((el) => {
      const lastUpdated = parseInt(el.dataset.lastUpdatedTick, 10);
      const updateFrequency = parseUpdateFrequency(el.dataset.updateTimeElapsed);

      if (isNaN(lastUpdated) || now - lastUpdated >= updateFrequency) {
        updateCreatedAtElement(el);
      }
    });

    // 2. Refresh the relative part of [data-utc-time] tooltips and toggled state
    const utcElements = document.querySelectorAll("[data-time-formatted='true']");
    utcElements.forEach(el => {
        const isDateOnly = el.hasAttribute('data-utc-date');
        const utcTimestamp = isDateOnly ? el.dataset.utcDate : el.dataset.utcTime;
        const date = parseTimestamp(utcTimestamp);
        if (!date) return;

        const relativeTime = window.formatTimeElapsed(date);
        const fullDateStr = el.dataset.localFull;
        
        // Update stored relative display
        let prefix = el.dataset.originalPrefix || "";
        if (!prefix && el.dataset.localDisplay.includes(": ")) {
            prefix = el.dataset.localDisplay.split(": ")[0] + ":";
        }
        const newRelativeDisplay = prefix ? `${prefix} ${relativeTime}` : relativeTime;
        
        if (el.dataset.relativeDisplay !== newRelativeDisplay) {
            const wasShowingRelative = el.textContent === el.dataset.relativeDisplay;
            el.dataset.relativeDisplay = newRelativeDisplay;
            if (wasShowingRelative) {
                el.textContent = newRelativeDisplay;
            }
            el.title = `${relativeTime} (${fullDateStr})`;
        }
    });
  }

  // --- Public API & Initializers ---
  window.formatUtcToLocal = formatUtcToLocal;
  window.formatUtcToLocalSingle = (el) => formatUtcToLocal(el);

  function runAll() {
    formatUtcToLocal();
    globalTick();
  }

  document.body.addEventListener("pageSwitched", () => setTimeout(runAll, 50));
  document.body.addEventListener("contentSwapped", () => setTimeout(runAll, 50));
  document.body.addEventListener("htmx:afterSwap", (e) => formatUtcToLocal(e.detail.target));

  document.addEventListener("DOMContentLoaded", () => {
    if (globalTickerInterval) clearInterval(globalTickerInterval);
    runAll();
    globalTickerInterval = setInterval(globalTick, TICK_INTERVAL_MS);
  });
})();
