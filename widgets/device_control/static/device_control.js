(function() {
    console.log("Device Control Widget: Initializing modular system...");

    // --- 1. Registry & State ---
    let controllableDevices = [];

    window.deviceRegistry = {
        getRemoteTargets: function() {
            if (!this.canControlOthers()) return [];
            const currentDeviceId = localStorage.getItem('device_id');
            return controllableDevices.filter(d => d.ID !== currentDeviceId && d.RemoteEnabled);
        },

        canControlOthers: function() {
            const config = JSON.parse(localStorage.getItem('device_config') || '{}');
            return config.controlOthersEnabled === true;
        },

        updateList: function(devices) {
            controllableDevices = devices || [];
            document.body.dispatchEvent(new CustomEvent('device_registry_updated', { detail: controllableDevices }));
        }
    };

    // --- 2. Signaling Listeners ---
    document.body.addEventListener('connected', (e) => {
        if (e.detail && e.detail.devices) window.deviceRegistry.updateList(e.detail.devices);
    });

    document.body.addEventListener('device_list_updated', (e) => {
        window.deviceRegistry.updateList(e.detail);
    });

    // --- 3. Remote Command Receiver ---
    function isRemoteEnabled() {
        const config = JSON.parse(localStorage.getItem('device_config') || '{}');
        return config.remoteEnabled === true;
    }

    function ensureFocusOverlay() {
        if (document.getElementById('focus-overlay')) return;
        const overlay = document.createElement('div');
        overlay.id = 'focus-overlay';
        overlay.className = 'focus-overlay';
        document.body.appendChild(overlay);
    }

    document.body.addEventListener('remote_command', (e) => {
        if (!isRemoteEnabled()) return;

        const payload = e.detail;
        const action = payload.action;
        console.log("Device Control: Processing remote action:", action);

        switch (action) {
            case 'toast':
                window.showToast?.(payload.message || 'Remote command received', payload.level || 'info');
                break;
            
            case 'notify':
                window.showBrowserNotification?.(payload.title || 'Remote Alert', payload.message || '', payload.url);
                break;

            case 'page_focus':
                window.focus();
                ensureFocusOverlay();
                const overlay = document.getElementById('focus-overlay');
                if (overlay) {
                    overlay.classList.remove('active');
                    void overlay.offsetWidth; 
                    overlay.classList.add('active');
                }
                document.body.classList.add('drawing-attention');
                setTimeout(() => document.body.classList.remove('drawing-attention'), 10000);

                const originalTitle = document.title;
                let flashCount = 0;
                const flashInterval = setInterval(() => {
                    document.title = flashCount % 2 === 0 ? "🔔 ACTION REQUIRED" : originalTitle;
                    if (++flashCount > 10) {
                        clearInterval(flashInterval);
                        document.title = originalTitle;
                    }
                }, 500);
                window.showToast?.('Remote focus requested!', 'warning');
                break;

            case 'open_video':
                if (payload.video_url) window.openMiniPlayer?.(payload.video_url, payload.title || 'Remote Video');
                break;

            case 'open_stream':
                if (payload.stream_id && window.htmx) {
                    htmx.ajax('GET', `/widgets/streams/interact/play?stream_id=${payload.stream_id}`, {
                        target: '#modal-content', swap: 'innerHTML'
                    }).then(() => {
                        document.querySelector('[data-modal-target="#mainModal"]')?.click();
                    });
                }
                break;

            case 'minimize_player': window.toggleMiniPlayerMinimize?.(); break;
            case 'maximize_player': window.toggleMiniPlayerMaximize?.(); break;
            case 'close_player': window.closeMiniPlayer?.(); break;
            
            case 'reload':
                window.showToast?.('Remote reload requested...', 'info');
                setTimeout(() => window.location.reload(), 2000);
                break;
        }
    });

    // --- 4. Unified Play Menu ---
    document.body.addEventListener('click', (e) => {
        const trigger = e.target.closest('[data-video-link], [data-audio-stream-id]');
        if (!trigger) return;

        const devices = window.deviceRegistry.getRemoteTargets();
        if (devices.length === 0) return;

        // If shift key is pressed, bypass remote menu and play locally
        if (e.shiftKey) return;

        e.preventDefault();
        e.stopPropagation();
        e.stopImmediatePropagation();
        showUnifiedMenu(trigger, devices, e);
    }, true); 

    function showUnifiedMenu(anchorEl, devices, clickEvent) {
        const menuId = 'remote-control-menu';
        const backdropId = 'remote-control-backdrop';
        
        document.getElementById(menuId)?.remove();
        document.getElementById(backdropId)?.remove();

        const backdrop = document.createElement('div');
        backdrop.id = backdropId;
        backdrop.className = 'remote-menu-backdrop';
        document.body.appendChild(backdrop);

        const menu = document.createElement('div');
        menu.id = menuId;
        menu.className = 'remote-menu-popover';
        menu.style.position = 'fixed';
        menu.style.visibility = 'hidden'; 
        document.body.appendChild(menu);

        let html = '<div class="remote-menu-header">Play On...</div>';
        html += `<button class="remote-menu-item local-device-opt">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2" ry="2"></rect><line x1="8" y1="21" x2="16" y2="21"></line><line x1="12" y1="17" x2="12" y2="21"></line></svg>
            <div class="device-info-wrapper">
                <span class="device-name">This Device</span>
                <span class="device-hint">Shift+Click to bypass</span>
            </div>
        </button>`;

        devices.forEach(d => {
            html += `<button class="remote-menu-item" data-device-id="${d.ID}">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 17L19 17"></path><path d="M5 12L19 12"></path><path d="M5 7L19 7"></path></svg>
                <div class="device-info-wrapper">
                    <span class="device-name">${d.DeviceName}</span>
                </div>
            </button>`;
        });
        
        menu.innerHTML = html;

        const isMobile = window.innerWidth <= 640;
        if (!isMobile) {
            const menuRect = menu.getBoundingClientRect();
            let left = clickEvent.clientX - (menuRect.width / 2);
            let top = clickEvent.clientY + 10;
            if (left < 10) left = 10;
            if (left + menuRect.width > document.documentElement.clientWidth - 10) left = document.documentElement.clientWidth - menuRect.width - 10;
            if (top + menuRect.height > document.documentElement.clientHeight - 10) top = clickEvent.clientY - menuRect.height - 10;
            if (top < 10) top = 10;
            menu.style.top = top + 'px';
            menu.style.left = left + 'px';
            menu.style.zIndex = '100005';
            menu.style.visibility = '';
        } else {
            menu.style.visibility = '';
        }

        requestAnimationFrame(() => {
            menu.classList.add('is-visible');
            backdrop.classList.add('active');
        });

        const closeAll = () => {
            menu.classList.remove('is-visible');
            backdrop.classList.remove('active');
            setTimeout(() => {
                menu.remove();
                backdrop.remove();
            }, 300);
            document.removeEventListener('mousedown', onMouseDownOutside);
        };

        const onMouseDownOutside = (e) => {
            if (!menu.contains(e.target) && e.target !== anchorEl) closeAll();
        };
        
        backdrop.onclick = closeAll;
        setTimeout(() => document.addEventListener('mousedown', onMouseDownOutside), 10);

        menu.querySelector('.local-device-opt').onclick = () => {
            if (anchorEl.dataset.videoLink) window.openMiniPlayer?.(anchorEl.dataset.videoLink, anchorEl.dataset.videoTitle);
            else if (anchorEl.dataset.audioStreamId) window.webrtcAudio?.joinStream(anchorEl.dataset.audioStreamId);
            closeAll();
        };

        menu.querySelectorAll('.remote-menu-item[data-device-id]').forEach(btn => {
            btn.addEventListener('click', () => {
                const deviceId = btn.dataset.deviceId;
                sendRemoteCommand(deviceId, anchorEl);
                closeAll();
            });
        });
    }

    function sendRemoteCommand(deviceId, sourceEl) {
        let payload = {};
        if (sourceEl.dataset.videoLink) {
            payload.action = 'open_video';
            payload.video_url = sourceEl.dataset.videoLink;
            payload.title = sourceEl.dataset.videoTitle || "Shared Video";
        } else if (sourceEl.dataset.audioStreamId) {
            payload.action = 'open_stream';
            payload.stream_id = sourceEl.dataset.audioStreamId;
        }

        fetch(`/devices/${deviceId}/command`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        }).then(res => {
            if (res.ok && window.showToast) window.showToast("Sent to remote device!", "success");
        });
    }

})();
