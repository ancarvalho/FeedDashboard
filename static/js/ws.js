document.addEventListener("DOMContentLoaded", () => {
  console.log("DOM loaded - initializing SSE manager");

  initializeSseManager();
  requestNotificationPermission();
});

function requestNotificationPermission() {
  if (!("Notification" in window)) {
    console.log("This browser does not support desktop notification");
    return;
  }

  if (
    Notification.permission !== "granted" &&
    Notification.permission !== "denied"
  ) {
    Notification.requestPermission().then((permission) => {
      if (permission === "granted") {
        console.log("Notification permission granted.");
      }
    });
  }
}

function showBrowserNotification(title, body, url = "/") {
  if (Notification.permission === "granted") {
    const options = {
      body: body,
      icon: "/static/icons/logo.svg",
      badge: "/static/icons/logo.svg",
      data: url,
    };

    // Check if service worker is available for better background handling
    if (
      "serviceWorker" in navigator &&
      navigator.serviceWorker.controller
    ) {
      navigator.serviceWorker.ready.then((registration) => {
        registration.showNotification(title, options);
      });
    } else {
      new Notification(title, options);
    }
  }
}

window.showBrowserNotification = showBrowserNotification;

let sseSource = null;
let sseUrl = "";
let autoReconnectInterval = null;

function initializeSseManager() {
  const toggleBtn = document.getElementById("sse-toggle-btn");
  const connectionPoint = document.getElementById(
    "sse-connection-point",
  );

  if (!connectionPoint) {
    console.warn(
      "SSE Manager: Connection point element not found. SSE disabled.",
    );
    return;
  }

  sseUrl = connectionPoint.getAttribute("sse-source");
  
  // Scoped subscription discovery - Scan DOM and deduplicate
  if (connectionPoint.hasAttribute("data-root-widget-id")) {
    const widgetElements = document.querySelectorAll("[data-widget-id]");
    const ids = new Set();
    widgetElements.forEach(el => {
        const id = el.getAttribute("data-widget-id");
        if (id) ids.add(id);
    });
    
    if (ids.size > 0) {
      const params = new URLSearchParams();
      ids.forEach(id => params.append("widget_id", id));
      sseUrl += (sseUrl.includes("?") ? "&" : "?") + params.toString();
    }
    console.log("SSE Manager: Scoped subscription for widgets:", Array.from(ids));
  }

  console.log("SSE Manager: SSE URL configured to:", sseUrl);

  if (toggleBtn) {
    toggleBtn.addEventListener("click", () => {
      if (
        sseSource &&
        (sseSource.readyState === EventSource.OPEN ||
          sseSource.readyState === EventSource.CONNECTING)
      ) {
        console.log("SSE Manager: User clicked disconnect.");

        stopAutoReconnect();
        disconnectFromSse();
      } else {
        console.log("SSE Manager: User clicked connect.");
        connectToSse();
      }
    });
  }

  updateSseStatusUI("disconnected");
  startAutoReconnect();
  connectToSse();

  // Handle visibility change (e.g., when returning to the tab)
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") {
      console.log("SSE Manager: Tab visible, checking connection...");
      if (!sseSource || sseSource.readyState === EventSource.CLOSED) {
        connectToSse();
      }
    }
  });

  // Handle pageshow (e.g., when navigation back to the page from cache)
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) {
      console.log("SSE Manager: Page restored from cache, forcing reconnection.");
      disconnectFromSse();
      connectToSse();
    }
  });
}

function updateSseStatusUI(status) {
  const icon = document.getElementById("sse-status-icon");
  const text = document.getElementById("sse-status-text");
  const button = document.getElementById("sse-toggle-btn");
  if (!icon || !text || !button) return;

  icon.className = `sse-status-icon ${status}`;
  button.disabled = false;

  switch (status) {
    case "connected":
      text.textContent = "Connected";
      button.setAttribute("title", "Disconnect from real-time updates");
      break;
    case "connecting":
      text.textContent = "Connecting...";
      button.setAttribute("title", "Attempting to connect...");
      button.disabled = true;
      break;
    case "disconnected":
    default:
      text.textContent = "Connect";
      button.setAttribute("title", "Connect to real-time updates");
      break;
  }
}

function connectToSse() {
  if (sseSource) {
    if (sseSource.readyState === EventSource.OPEN) {
        return; // Already open
    }
    // If connecting or closing, force a clean restart
    console.log("SSE Manager: Forcing clean restart of existing sseSource.");
    sseSource.close();
    sseSource = null;
  }

  stopAutoReconnect();
  
  // Enrich URL with device info
  const config = JSON.parse(localStorage.getItem('device_config') || '{}');
  const deviceId = config.id || localStorage.getItem('device_id');
  
  // Sync IDs to ensure consistency
  if (config.id && localStorage.getItem('device_id') !== config.id) {
    localStorage.setItem('device_id', config.id);
  }
  
  let enrichedUrl = sseUrl;
  const params = new URLSearchParams();
  if (config.name) params.append('device_name', config.name);
  if (config.remoteEnabled) params.append('remote_enabled', 'true');
  if (deviceId) params.append('client_id', deviceId);
  
  const paramStr = params.toString();
  if (paramStr) {
    enrichedUrl += (enrichedUrl.includes('?') ? '&' : '?') + paramStr;
  }

  console.log("SSE Manager: Attempting to connect to", enrichedUrl);
  updateSseStatusUI("connecting");

  try {
    sseSource = new EventSource(enrichedUrl);
  } catch (e) {
    console.error("SSE Manager: Failed to create EventSource object.", e);
    updateSseStatusUI("disconnected");
    startAutoReconnect();
    return;
  }

  sseSource.addEventListener("open", (event) => {
    console.log("SSE Manager: SSE connection established.");
    updateSseStatusUI("connected");

    stopAutoReconnect();
  });

  sseSource.addEventListener("connected", (event) => {
    const data = JSON.parse(event.data);
    console.log("SSE Manager: Received 'connected' acknowledgment from server:", data);
    if (data.client_id) {
        localStorage.setItem('device_id', data.client_id);
    }
  });

  sseSource.addEventListener("error", (event) => {
    console.error("SSE Manager: SSE error occurred:", event);

    if (sseSource) {
      sseSource.close();
      sseSource = null;
      updateSseStatusUI("disconnected");
      startAutoReconnect();
    }
  });

  sseSource.addEventListener("message", processSseMessages);
}

function disconnectFromSse() {
  stopAutoReconnect();
  if (sseSource) {
    console.log(
      "SSE Manager: Closing SSE connection intentionally.",
    );
    sseSource.close();
    sseSource = null;
    updateSseStatusUI("disconnected");
  } else {
    console.warn(
      "SSE Manager: disconnectFromSse called but no active connection found.",
    );

    sseSource = null;
    updateSseStatusUI("disconnected");
  }
}

function startAutoReconnect() {
  if (autoReconnectInterval) {
    console.log("SSE Manager: Auto-reconnect is already active.");
    return;
  }

  console.log(
    "SSE Manager: Starting auto-reconnect timer (every 5 seconds).",
  );
  autoReconnectInterval = setInterval(() => {
    if (!sseSource || sseSource.readyState === EventSource.CLOSED) {
      console.log("SSE Manager: Auto-reconnect attempt...");
      connectToSse();
    }
  }, 5000);
}

function stopAutoReconnect() {
  if (autoReconnectInterval) {
    console.log("SSE Manager: Stopping auto-reconnect timer.");
    clearInterval(autoReconnectInterval);
    autoReconnectInterval = null;
  }
}

function processSseMessages(event) {
  const rawMessage = event.data;
  console.log(
    "SSE Manager: Message received.",
    rawMessage.substring(0, 100),
  );

  try {
    const data = JSON.parse(rawMessage);
    dispatchCustomEvents(data);
  } catch (e) {
    console.error(
      "sse.js: Failed to parse SSE message as JSON:",
      rawMessage,
      e,
    );
  }
}

function dispatchCustomEvents(data) {
  console.log("SSE Message Received:", data);
  for (const eventName in data) {
    if (Object.hasOwnProperty.call(data, eventName)) {
      const eventDetail = data[eventName];
      document.body.dispatchEvent(
        new CustomEvent(eventName, {
          detail: eventDetail,
          bubbles: true,
          composed: true,
        }),
      );
    }
  }
}

// Handle notification updates
document.body.addEventListener("unread_notification_count", (e) => {
  const count = e.detail;
  const toggleBtn = document.getElementById("notification-toggle-btn");
  if (!toggleBtn) return;

  let badge = document.getElementById("notification-badge");
  if (count > 0) {
    if (!badge) {
      badge = document.createElement("span");
      badge.id = "notification-badge";
      badge.className = "notification-badge";
      toggleBtn.appendChild(badge);
    }
    badge.textContent = count;
  } else if (badge) {
    badge.remove();
  }
});

document.body.addEventListener("notification_received", (e) => {
  const notif = e.detail;
  console.log("Notification received:", notif);

  // Show browser notification
  showBrowserNotification(
    notif.title || notif.Title || "New Notification",
    notif.message || notif.Message || "",
  );

  const dropdownPanel = document.querySelector(
    ".notification-dropdown",
  );

  if (dropdownPanel && !dropdownPanel.classList.contains("hidden")) {
    // If tray is open, refresh the list automatically
    const content = document.getElementById("notification-center-content");
    if (content && window.htmx) {
      htmx.ajax("GET", "/notifications", { target: "#notification-center-content" });
    }
  }
});
