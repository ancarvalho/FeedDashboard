(function () {
  let playerContainer = null;
  let playerBody = null;
  let playerTitle = null;
  let playerHeader = null;

  let isDragging = false;
  let isResizing = false;
  let currentX;
  let currentY;
  let initialX;
  let initialY;
  let xOffset = 0;
  let yOffset = 0;

  let initialWidth;
  let startResizingX;
  let isLocked = false;

  // ESC double-press state
  let escPressCount = 0;
  let escPressTimer = null;

  function init() {
    playerContainer = document.getElementById("mini-player");
    playerBody = document.getElementById("mini-player-body");
    playerTitle = document.getElementById("mini-player-title");
    playerHeader = playerContainer?.querySelector(
      ".mini-player-header",
    );
    const maximizedSensor = playerContainer?.querySelector(
      ".mini-player-maximized-sensor",
    );

    if (!playerContainer) return;

    // Load lock state
    isLocked = localStorage.getItem("mini-player-locked") === "true";
    if (isLocked) {
      playerContainer.classList.add("locked");
    }
    updateControlsUI();

    if (maximizedSensor) {
      maximizedSensor.addEventListener("mouseenter", resetHeaderTimer);
      maximizedSensor.addEventListener("touchstart", resetHeaderTimer);
      maximizedSensor.addEventListener("click", resetHeaderTimer);
    }

    // Close button
    playerContainer
      .querySelector('[data-player-action="close"]')
      ?.addEventListener("click", closePlayer);

    // Minimize button
    playerContainer
      .querySelector('[data-player-action="minimize"]')
      ?.addEventListener("click", toggleMinimize);

    // Maximize button
    playerContainer
      .querySelector('[data-player-action="maximize"]')
      ?.addEventListener("click", toggleMaximize);

    // Lock button
    playerContainer
      .querySelector('[data-player-action="lock"]')
      ?.addEventListener("click", toggleLock);

    // Dragging / Resizing (unified on header)
    if (playerHeader) {
      playerHeader.addEventListener("mousedown", dragStart);
      document.addEventListener("mousemove", drag);
      document.addEventListener("mouseup", dragEnd);

      playerHeader.addEventListener("touchstart", dragStart, {
        passive: false,
      });
      document.addEventListener("touchmove", drag, { passive: false });
      document.addEventListener("touchend", dragEnd);

      document.addEventListener("mousemove", resize);
      document.addEventListener("mouseup", resizeEnd);
      document.addEventListener("touchmove", resize, {
        passive: false,
      });
      document.addEventListener("touchend", resizeEnd);
    }

    // Bring to front
    playerContainer.addEventListener("mousedown", () => {
      playerContainer.style.zIndex = "10001";
    });

    // Keyboard Shortcuts
    document.addEventListener("keydown", (e) => {
      if (
        !playerContainer ||
        !playerContainer.classList.contains("active")
      )
        return;

      // Don't hijack shortcuts if a modal is open
      const modal = document.getElementById("mainModal");
      if (modal && !modal.classList.contains("hidden")) return;

      const key = e.key.toLowerCase();

      // Close on double Escape
      if (e.key === "Escape") {
        escPressCount++;
        clearTimeout(escPressTimer);

        if (escPressCount === 2) {
          escPressCount = 0;
          closePlayer();
        } else {
          escPressTimer = setTimeout(() => {
            escPressCount = 0;
          }, 500); // 500ms window for double press
        }
        return;
      }

      // M for Maximize
      if (key === "m") {
        toggleMaximize();
      }
      // I for Minimize
      if (key === "i") {
        toggleMinimize();
      }
    });

    // Listen for custom event to open video
    document.body.addEventListener("open-in-mini-player", (e) => {
      const { url, title } = e.detail;
      if (url) {
        openVideo(url, title);
      }
    });
  }

  function dragStart(e) {
    if (playerContainer.classList.contains("minimized") || isResizing)
      return;

    // Don't trigger drag/resize if clicking on a control button
    if (e.target.closest(".mini-player-btn")) return;

    const isHeader =
      e.target === playerHeader || playerHeader.contains(e.target);
    if (!isHeader) return;

    if (isLocked) {
      // Move mode
      if (e.type === "touchstart") {
        initialX = e.touches[0].clientX - xOffset;
        initialY = e.touches[0].clientY - yOffset;
      } else {
        initialX = e.clientX - xOffset;
        initialY = e.clientY - yOffset;
      }
      isDragging = true;
      playerContainer.classList.add("dragging");
    } else {
      // Resize mode
      if (playerContainer.classList.contains("maximized")) return;
      isResizing = true;
      playerContainer.classList.add("resizing");
      if (e.type === "touchstart") {
        startResizingX = e.touches[0].clientX;
      } else {
        startResizingX = e.clientX;
      }
      initialWidth = playerContainer.offsetWidth;
      e.preventDefault();
    }
  }

  let dragFrame;
  function drag(e) {
    if (isDragging) {
      if (dragFrame) cancelAnimationFrame(dragFrame);

      dragFrame = requestAnimationFrame(() => {
        e.preventDefault();

        if (e.type === "touchmove") {
          currentX = e.touches[0].clientX - initialX;
          currentY = e.touches[0].clientY - initialY;
        } else {
          currentX = e.clientX - initialX;
          currentY = e.clientY - initialY;
        }

        // Precise boundaries - flush with screen edges
        const rect = playerContainer.getBoundingClientRect();
        const style = window.getComputedStyle(playerContainer);
        const rightOffset = parseInt(style.right) || 0;
        const bottomOffset = parseInt(style.bottom) || 0;
        const viewportWidth = document.documentElement.clientWidth;
        const viewportHeight = document.documentElement.clientHeight;

        // maxX: distance to right edge (usually positive if right > 0)
        // minX: negative distance to reach left edge
        const maxX = rightOffset; 
        const minX = -(viewportWidth - rect.width - rightOffset);
        
        // maxY: distance to bottom edge
        // minY: negative distance to reach top edge
        const maxY = bottomOffset;
        const minY = -(viewportHeight - rect.height - bottomOffset);

        currentX = Math.max(minX, Math.min(maxX, currentX));
        currentY = Math.max(minY, Math.min(maxY, currentY));

        xOffset = currentX;
        yOffset = currentY;

        setTranslate(currentX, currentY, playerContainer);
      });
    }
  }

  function setTranslate(xPos, yPos, el) {
    el.style.transform = `translate3d(${xPos}px, ${yPos}px, 0)`;
  }

  function dragEnd() {
    initialX = currentX;
    initialY = currentY;
    isDragging = false;
    playerContainer?.classList.remove("dragging");
    if (dragFrame) cancelAnimationFrame(dragFrame);
  }

  function toggleLock() {
    isLocked = !isLocked;
    localStorage.setItem("mini-player-locked", isLocked);
    playerContainer.classList.toggle("locked", isLocked);
    updateControlsUI();
  }

  let resizeFrame;
  function resize(e) {
    if (!isResizing) return;

    if (resizeFrame) cancelAnimationFrame(resizeFrame);

    resizeFrame = requestAnimationFrame(() => {
      e.preventDefault();

      let clientX;
      if (e.type === "touchmove") {
        clientX = e.touches[0].clientX;
      } else {
        clientX = e.clientX;
      }

      const deltaX = startResizingX - clientX;
      
      const style = window.getComputedStyle(playerContainer);
      const rightOffset = parseInt(style.right) || 0;
      const viewportWidth = document.documentElement.clientWidth;
      
      // Calculate max width possible without going off-screen on the left
      // viewportWidth - rightMargin + currentXOffset (negative if moved left)
      const maxWidth = viewportWidth - rightOffset + xOffset;

      const newWidth = Math.max(
        280,
        Math.min(maxWidth, Math.min(800, initialWidth + deltaX)),
      );
      playerContainer.style.width = `${newWidth}px`;
    });
  }

  function resizeEnd() {
    isResizing = false;
    playerContainer?.classList.remove("resizing");
    if (resizeFrame) cancelAnimationFrame(resizeFrame);
  }

  function openVideo(url, title = "Video Player") {
    if (!playerContainer || !playerBody) return;

    const embedUrl = getEmbedUrl(url);
    if (!embedUrl) {
      window.open(url, "_blank");
      return;
    }

    playerTitle.textContent = title;

    if (embedUrl.match(/\.(mp4|webm|ogg)$/i)) {
      playerBody.innerHTML = `<video class="mini-player-iframe" controls autoplay src="${embedUrl}"></video>`;
    } else {
      playerBody.innerHTML = `<iframe class="mini-player-iframe" src="${embedUrl}" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" allowfullscreen loading="lazy"></iframe>`;
    }

    playerContainer.classList.add("active");
    playerContainer.classList.remove("minimized");
    playerContainer.classList.remove("maximized");
    updateControlsUI();

    xOffset = 0;
    yOffset = 0;
    setTranslate(0, 0, playerContainer);
  }

  function getEmbedUrl(url) {
    // YouTube
    const ytRegex =
      /(?:youtube\.com\/(?:[^\/]+\/.+\/|(?:v|e(?:mbed)?|shorts)\/|.*[?&]v=)|youtu\.be\/)([^"&?\/\s]{11})/;
    const ytChannelLiveRegex =
      /youtube\.com\/(?:channel|c)\/([a-zA-Z0-9_-]+)\/live/;

    const ytMatch = url.match(ytRegex);
    if (ytMatch && ytMatch[1]) {
      return `https://www.youtube.com/embed/${ytMatch[1]}?autoplay=1&rel=0&iv_load_policy=3&modestbranding=1&controls=1`;
    }

    const ytChannelLiveMatch = url.match(ytChannelLiveRegex);
    if (ytChannelLiveMatch && ytChannelLiveMatch[1]) {
      return `https://www.youtube.com/embed/live_stream?channel=${ytChannelLiveMatch[1]}&autoplay=1&rel=0&iv_load_policy=3&modestbranding=1&controls=1`;
    }

    // Twitch
    const twitchRegex =
      /twitch\.tv\/(?:videos\/(\d+)|([a-zA-Z0-9_]+)\/clip\/([a-zA-Z0-9_-]+)|([a-zA-Z0-9_]+))/;
    const twitchClipRegex = /clips\.twitch\.tv\/([a-zA-Z0-9_-]+)/;

    const twitchMatch = url.match(twitchRegex);
    const twitchClipMatch = url.match(twitchClipRegex);

    if (twitchMatch) {
      if (twitchMatch[1]) {
        return `https://player.twitch.tv/?video=${twitchMatch[1]}&parent=${window.location.hostname}&autoplay=true&muted=false`;
      } else if (twitchMatch[3]) {
        return `https://clips.twitch.tv/embed?clip=${twitchMatch[3]}&parent=${window.location.hostname}&autoplay=true`;
      } else if (twitchMatch[4]) {
        return `https://player.twitch.tv/?channel=${twitchMatch[4]}&parent=${window.location.hostname}&autoplay=true&muted=false`;
      }
    } else if (twitchClipMatch && twitchClipMatch[1]) {
      return `https://clips.twitch.tv/embed?clip=${twitchClipMatch[1]}&parent=${window.location.hostname}&autoplay=true`;
    }

    // Kick
    const kickRegex = /kick\.com\/([a-zA-Z0-9_-]+)/;
    const kickMatch = url.match(kickRegex);
    if (kickMatch && kickMatch[1]) {
      return `https://player.kick.com/${kickMatch[1]}?autoplay=true`;
    }

    // Vimeo
    const vimeoRegex = /vimeo\.com\/(\d+)/;
    const vimeoMatch = url.match(vimeoRegex);
    if (vimeoMatch && vimeoMatch[1]) {
      return `https://player.vimeo.com/video/${vimeoMatch[1]}?autoplay=1&dnt=1`;
    }

    // Streamable
    const streamableRegex = /streamable\.com\/([a-zA-Z0-9]+)/;
    const streamableMatch = url.match(streamableRegex);
    if (streamableMatch && streamableMatch[1]) {
      return `https://streamable.com/e/${streamableMatch[1]}?autoplay=1`;
    }

    // DailyMotion
    const dmRegex = /dailymotion\.com\/video\/([a-zA-Z0-9]+)/;
    const dmMatch = url.match(dmRegex);
    if (dmMatch && dmMatch[1]) {
      return `https://www.dailymotion.com/embed/video/${dmMatch[1]}?autoplay=1&ui-logo=false`;
    }

    if (url.match(/\.(mp4|webm|ogg)$/i)) {
      return url;
    }

    return null;
  }

  function closePlayer() {
    const iframe = playerBody.querySelector("iframe");
    if (iframe) {
      iframe.src = "about:blank";
    }
    const video = playerBody.querySelector("video");
    if (video) {
      video.pause();
      video.src = "";
      video.load();
    }

    playerContainer.classList.remove("active");

    setTimeout(() => {
      playerBody.innerHTML = "";
    }, 100);
  }

  function toggleMinimize() {
    if (playerContainer.classList.contains("maximized")) {
      playerContainer.classList.remove("maximized");
      clearTimeout(headerHideTimeout);
      document.removeEventListener("mousemove", resetHeaderTimer);
      playerContainer.classList.remove("header-hidden");
    }

    playerContainer.classList.toggle("minimized");
    if (playerContainer.classList.contains("minimized")) {
      playerContainer.style.transform = "";
    } else {
      setTranslate(xOffset, yOffset, playerContainer);
    }
    updateControlsUI();
  }

  let headerHideTimeout;

  function toggleMaximize() {
    if (playerContainer.classList.contains("minimized")) {
      playerContainer.classList.remove("minimized");
    }

    playerContainer.classList.toggle("maximized");
    if (playerContainer.classList.contains("maximized")) {
      playerContainer.style.transform = "";

      resetHeaderTimer();
      document.addEventListener("mousemove", resetHeaderTimer);
      document.addEventListener("click", resetHeaderTimer);
    } else {
      clearTimeout(headerHideTimeout);
      document.removeEventListener("mousemove", resetHeaderTimer);
      document.removeEventListener("click", resetHeaderTimer);
      playerContainer.classList.remove("header-hidden");
      setTranslate(xOffset, yOffset, playerContainer);
    }
    updateControlsUI();
  }

  function updateControlsUI() {
    const maxBtn = playerContainer.querySelector(
      '[data-player-action="maximize"]',
    );
    const minBtn = playerContainer.querySelector(
      '[data-player-action="minimize"]',
    );
    const lockBtn = playerContainer.querySelector(
      '[data-player-action="lock"]',
    );

    if (!maxBtn || !minBtn) return;

    const isMaximized = playerContainer.classList.contains("maximized");
    const isMinimized = playerContainer.classList.contains("minimized");

    // Lock button state
    if (lockBtn) {
      const lockIcon = lockBtn.querySelector(".icon-lock");
      const unlockIcon = lockBtn.querySelector(".icon-unlock");
      if (isLocked) {
        lockIcon?.classList.remove("hidden");
        unlockIcon?.classList.add("hidden");
        lockBtn.title = "Unlock Size";
      } else {
        lockIcon?.classList.add("hidden");
        unlockIcon?.classList.remove("hidden");
        lockBtn.title = "Lock Size";
      }
    }

    // Maximize button state
    const maxIcon = maxBtn.querySelector(".icon-maximize");
    const maxRestoreIcon = maxBtn.querySelector(".icon-restore");
    if (isMaximized) {
      maxIcon?.classList.add("hidden");
      maxRestoreIcon?.classList.remove("hidden");
      maxBtn.title = "Restore";
    } else {
      maxIcon?.classList.remove("hidden");
      maxRestoreIcon?.classList.add("hidden");
      maxBtn.title = "Maximize";
    }

    // Minimize button state
    const minIcon = minBtn.querySelector(".icon-minimize");
    const minRestoreIcon = minBtn.querySelector(".icon-restore");
    if (isMinimized) {
      minIcon?.classList.add("hidden");
      minRestoreIcon?.classList.remove("hidden");
      minBtn.title = "Restore";
    } else {
      minIcon?.classList.remove("hidden");
      minRestoreIcon?.classList.add("hidden");
      minBtn.title = "Minimize";
    }
  }

  function resetHeaderTimer() {
    if (!playerContainer.classList.contains("maximized")) return;

    playerContainer.classList.remove("header-hidden");
    clearTimeout(headerHideTimeout);
    headerHideTimeout = setTimeout(() => {
      if (
        playerContainer.classList.contains("maximized") &&
        !isDragging &&
        !isResizing
      ) {
        playerContainer.classList.add("header-hidden");
      }
    }, 3000);
  }

  // Global helper
  window.openMiniPlayer = function (url, title) {
    let targetUrl = url;
    let targetTitle = title;

    if (!url && window.event) {
      let el = window.event.currentTarget || window.event.target;
      if (el && !el.hasAttribute("data-video-link")) {
        el = el.closest("[data-video-link]");
      }

      if (el) {
        targetUrl = el.getAttribute("data-video-link");
        targetTitle =
          el.getAttribute("data-video-title") || "Video Player";
      }
    }

    if (!targetUrl) return;

    document.body.dispatchEvent(
      new CustomEvent("open-in-mini-player", {
        detail: { url: targetUrl, title: targetTitle },
      }),
    );
  };

  window.toggleMiniPlayerMinimize = toggleMinimize;
  window.toggleMiniPlayerMaximize = toggleMaximize;
  window.closeMiniPlayer = closePlayer;

  document.addEventListener("DOMContentLoaded", init);
})();
