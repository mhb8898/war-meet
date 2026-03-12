(function () {
  function getRoomIdFromPath() {
    const m = /^\/r\/([A-Za-z0-9_-]+)$/.exec(window.location.pathname);
    return m ? decodeURIComponent(m[1]) : null;
  }

  function createRoom() {
    fetch('/api/create')
      .then((r) => r.json())
      .then((d) => {
        if (d.room) window.location.href = '/r/' + d.room;
      })
      .catch(() => {});
  }

  function joinRoom(roomId) {
    const id = (roomId || '').trim();
    if (id.length < 4) return;
    window.location.href = '/r/' + encodeURIComponent(id);
  }

  customElements.define(
    'meet-app',
    class MeetApp extends HTMLElement {
      connectedCallback() {
        const roomId = getRoomIdFromPath();
        if (roomId) {
          this.innerHTML = '<meet-room></meet-room>';
          this.querySelector('meet-room').setAttribute('room-id', roomId);
        } else {
          this.innerHTML = `
            <div id="app-root">
              <div class="landing">
                <h1>War-Meet</h1>
                <p>Create a meeting or join with a link.</p>
                <div class="actions">
                  <button id="btn-create">Create meeting</button>
                  <div class="join-row">
                    <input id="input-room" placeholder="Room ID" maxlength="32" />
                    <button id="btn-join">Join</button>
                  </div>
                </div>
              </div>
            </div>`;
          this.querySelector('#btn-create').addEventListener('click', createRoom);
          this.querySelector('#btn-join').addEventListener('click', () => {
            joinRoom(this.querySelector('#input-room').value);
          });
          this.querySelector('#input-room').addEventListener('keydown', (e) => {
            if (e.key === 'Enter') joinRoom(this.querySelector('#input-room').value);
          });
        }
      }
    }
  );

  customElements.define(
    'meet-room',
    class MeetRoom extends HTMLElement {
      constructor() {
        super();
        this.ws = null;
        this.peerId = null;
        this.remoteVideos = {};
        this.localStream = null;
        this.media = window.MediaPipeline;
        this.muted = false;
        this.videoOff = false;
        this.screenSharing = false;
        this._reconnectTimer = null;
        this._reconnectDelay = 1000;
        this._intentionalClose = false;
      }

      static get observedAttributes() {
        return ['room-id'];
      }

      connectedCallback() {
        const roomId = this.getAttribute('room-id');
        if (!roomId) return;
        this.render();
        this.connect(roomId);
      }

      disconnectedCallback() {
        this._intentionalClose = true;
        this.leave();
      }

      render() {
        this.innerHTML = `
          <div id="app-root">
            <p class="status">Connecting...</p>
            <div class="video-grid" id="video-grid"></div>
            <div class="controls" id="controls" style="display:none">
              <button id="btn-copy" title="Copy link">Copy link</button>
              <button id="btn-mute" title="Mute">Mute</button>
              <button id="btn-video" title="Video">Video</button>
              <button id="btn-screen" title="Share screen">Screen</button>
              <button id="btn-settings" title="Settings">Settings</button>
              <button id="btn-leave" class="danger" title="Leave">Leave</button>
            </div>
            <div class="settings-panel" id="settings-panel" style="display:none">
              <label>FPS: <input type="range" id="set-fps" min="1" max="10" value="2" />
                <span id="set-fps-val">2</span>
              </label>
              <label>Width: <input type="range" id="set-width" min="80" max="640" step="40" value="320" />
                <span id="set-width-val">320</span>px
              </label>
            </div>
          </div>`;
        this.grid = this.querySelector('#video-grid');
        this.statusEl = this.querySelector('.status');
        this.controlsEl = this.querySelector('#controls');
        this.querySelector('#btn-copy').addEventListener('click', () => this.copyLink());
        this.querySelector('#btn-mute').addEventListener('click', () => this.toggleMute());
        this.querySelector('#btn-video').addEventListener('click', () => this.toggleVideo());
        this.querySelector('#btn-screen').addEventListener('click', () => this.toggleScreen());
        this.querySelector('#btn-leave').addEventListener('click', () => {
          this._intentionalClose = true;
          this.leave();
        });

        const settingsBtn = this.querySelector('#btn-settings');
        const settingsPanel = this.querySelector('#settings-panel');
        settingsBtn.addEventListener('click', () => {
          settingsPanel.style.display = settingsPanel.style.display === 'none' ? 'flex' : 'none';
        });

        const fpsSlider = this.querySelector('#set-fps');
        const fpsVal = this.querySelector('#set-fps-val');
        const widthSlider = this.querySelector('#set-width');
        const widthVal = this.querySelector('#set-width-val');

        if (this.media) {
          const s = this.media.getSettings();
          fpsSlider.value = s.fps;
          fpsVal.textContent = s.fps;
          widthSlider.value = s.width;
          widthVal.textContent = s.width;
        }

        fpsSlider.addEventListener('input', () => {
          fpsVal.textContent = fpsSlider.value;
          if (this.media) this.media.setSettings(parseInt(fpsSlider.value), parseInt(widthSlider.value));
        });
        widthSlider.addEventListener('input', () => {
          widthVal.textContent = widthSlider.value;
          if (this.media) this.media.setSettings(parseInt(fpsSlider.value), parseInt(widthSlider.value));
        });
      }

      connect(roomId) {
        if (this._reconnectTimer) {
          clearTimeout(this._reconnectTimer);
          this._reconnectTimer = null;
        }
        const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const url = proto + '//' + window.location.host + '/ws';
        this.ws = new WebSocket(url);
        this.ws.binaryType = 'arraybuffer';
        this.ws.onopen = () => {
          this._reconnectDelay = 1000;
          this.ws.send(JSON.stringify({ type: 'join', room: roomId }));
        };
        this.ws.onmessage = (e) => this.handleMessage(e);
        this.ws.onclose = () => {
          if (this.statusEl) this.statusEl.textContent = 'Disconnected — reconnecting...';
          this.scheduleReconnect(roomId);
        };
        this.ws.onerror = () => {};
      }

      scheduleReconnect(roomId) {
        if (this._intentionalClose) return;
        if (this._reconnectTimer) return;
        this._reconnectTimer = setTimeout(() => {
          this._reconnectTimer = null;
          // Clean up remote peers from previous connection
          for (const id of Object.keys(this.remoteVideos)) {
            if (id === 'You') continue;
            this.removeRemotePeer(id);
          }
          this.connect(roomId);
        }, this._reconnectDelay);
        this._reconnectDelay = Math.min(this._reconnectDelay * 1.5, 10000);
      }

      handleMessage(e) {
        if (typeof e.data !== 'string') {
          this.handleBinaryMessage(e.data);
          return;
        }
        let msg;
        try {
          msg = JSON.parse(e.data);
        } catch (err) {
          return;
        }
        if (msg.type === 'joined') {
          this.peerId = msg.peerId;
          if (this.statusEl) this.statusEl.textContent = 'In call — Room: ' + this.getAttribute('room-id');
          if (this.controlsEl) this.controlsEl.style.display = 'flex';
          (msg.peers || []).forEach((id) => {
            if (id !== this.peerId) this.addRemotePeer(id);
          });
          this.startLocal();
          return;
        }
        if (msg.type === 'error') {
          if (this.statusEl) this.statusEl.textContent = msg.message || 'Error';
          return;
        }
        if (msg.type === 'peer_joined') {
          this.addRemotePeer(msg.peerId);
          return;
        }
        if (msg.type === 'peer_left') {
          this.removeRemotePeer(msg.peerId);
          return;
        }
      }

      handleBinaryMessage(data) {
        if (!data || !this.media) return;
        let view;
        if (data instanceof ArrayBuffer) {
          view = new Uint8Array(data);
        } else {
          return;
        }
        if (view.length < 2) return;
        const kind = view[0];
        const idLen = view[1];
        if (view.length < 2 + idLen) return;
        const td = new TextDecoder('ascii');
        const peerId = td.decode(view.subarray(2, 2 + idLen));
        const payload = view.subarray(2 + idLen);
        if (kind !== 1) return;
        let target = this.remoteVideos[peerId];
        if (!target) {
          this.addRemotePeer(peerId);
          target = this.remoteVideos[peerId];
        }
        if (!target) return;
        this.media.playChunkInVideo(target, payload);
      }

      addRemotePeer(peerId) {
        if (this.remoteVideos[peerId]) return;
        if (!this.media) return;
        const { video } = this.media.createRemoteView(peerId, this.grid);
        this.remoteVideos[peerId] = video;
      }

      removeRemotePeer(peerId) {
        const el = this.grid && this.grid.querySelector('[data-peer="' + peerId + '"]');
        if (el && el.closest) {
          const cell = el.closest('.video-cell');
          if (cell) cell.remove();
        }
        delete this.remoteVideos[peerId];
      }

      async startLocal() {
        if (!this.media) return;
        if (this.localStream) {
          this.media.setSendChunkCallback((payload) => {
            if (this.ws && this.ws.readyState === WebSocket.OPEN) {
              this.ws.send(payload);
            }
          });
          return;
        }
        try {
          this.localStream = await this.media.startCapture(false);
          const { video } = this.media.createRemoteView('You', this.grid);
          video.srcObject = this.localStream;
          video.muted = true;
          this.media.setSendChunkCallback((payload) => {
            if (this.ws && this.ws.readyState === WebSocket.OPEN) {
              this.ws.send(payload);
            }
          });
          this.media.startFrameSender(video);
        } catch (err) {
          if (this.statusEl) this.statusEl.textContent = 'Could not start camera: ' + (err.message || err.name);
        }
      }

      toggleMute() {
        if (!this.localStream) return;
        this.muted = !this.muted;
        this.localStream.getAudioTracks().forEach((t) => (t.enabled = !this.muted));
        this.querySelector('#btn-mute').textContent = this.muted ? 'Unmute' : 'Mute';
      }

      toggleVideo() {
        if (!this.localStream) return;
        this.videoOff = !this.videoOff;
        this.localStream.getVideoTracks().forEach((t) => (t.enabled = !this.videoOff));
        this.querySelector('#btn-video').textContent = this.videoOff ? 'Start video' : 'Video';
      }

      async toggleScreen() {
        if (!this.media) return;
        if (this.screenSharing) {
          this.media.stopCapture();
          this.localStream = await this.media.startCapture(false);
          const myVideo = this.grid.querySelector('video[data-peer="You"]');
          if (myVideo) {
            myVideo.srcObject = this.localStream;
            this.media.startFrameSender(myVideo);
          }
          this.screenSharing = false;
          this.querySelector('#btn-screen').textContent = 'Screen';
        } else {
          this.media.stopCapture();
          this.localStream = await this.media.startScreenShare();
          const myVideo = this.grid.querySelector('video[data-peer="You"]');
          if (myVideo) {
            myVideo.srcObject = this.localStream;
            this.media.startFrameSender(myVideo);
          }
          this.screenSharing = true;
          this.querySelector('#btn-screen').textContent = 'Stop share';
        }
      }

      copyLink() {
        const roomId = this.getAttribute('room-id');
        if (!roomId) return;
        const url = window.location.origin + '/r/' + encodeURIComponent(roomId);
        navigator.clipboard.writeText(url).then(() => {
          const btn = this.querySelector('#btn-copy');
          if (btn) { btn.textContent = 'Copied!'; setTimeout(() => { btn.textContent = 'Copy link'; }, 2000); }
        });
      }

      leave() {
        if (this.media) {
          this.media.stopCapture();
        }
        if (this._reconnectTimer) {
          clearTimeout(this._reconnectTimer);
          this._reconnectTimer = null;
        }
        if (this.ws) {
          this.ws.close();
          this.ws = null;
        }
        if (this._intentionalClose) {
          window.location.href = '/';
        }
      }
    }
  );
})();
