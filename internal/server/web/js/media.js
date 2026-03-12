const MediaPipeline = (function () {
  let stream = null;
  let sendChunkCallback = null;

  let frameInterval = 500;
  let targetWidth = 320;
  let frameTimer = null;

  function getSettings() {
    return { fps: Math.round(1000 / frameInterval), width: targetWidth };
  }

  function setSettings(fps, width) {
    const wasRunning = !!frameTimer;
    let videoEl = null;
    if (wasRunning) {
      videoEl = _currentVideoEl;
      stopFrameSender();
    }
    fps = Math.max(1, Math.min(fps, 15));
    width = Math.max(80, Math.min(width, 1280));
    frameInterval = Math.round(1000 / fps);
    targetWidth = width;
    if (wasRunning && videoEl) {
      startFrameSender(videoEl);
    }
  }

  let _currentVideoEl = null;

  async function startCapture(videoOnly) {
    if (stream) return stream;
    const constraints = {
      audio: !videoOnly,
      video: videoOnly ? { displaySurface: 'monitor' } : true,
    };
    stream = await navigator.mediaDevices.getUserMedia(constraints);
    return stream;
  }

  async function startScreenShare() {
    if (stream) {
      stream.getTracks().forEach((t) => t.stop());
      stream = null;
    }
    stream = await navigator.mediaDevices.getDisplayMedia({ video: true, audio: false });
    return stream;
  }

  function stopCapture() {
    if (stream) {
      stream.getTracks().forEach((t) => t.stop());
      stream = null;
    }
    stopFrameSender();
  }

  function setSendChunkCallback(fn) {
    sendChunkCallback = fn;
  }

  function startFrameSender(videoEl) {
    if (!videoEl || !sendChunkCallback) return;
    if (frameTimer) return;
    _currentVideoEl = videoEl;
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    frameTimer = setInterval(() => {
      if (videoEl.readyState < 2) return;
      const vw = videoEl.videoWidth || 640;
      const vh = videoEl.videoHeight || 480;
      if (!vw || !vh) return;
      const tw = targetWidth;
      const th = Math.round((vh / vw) * tw) || 240;
      canvas.width = tw;
      canvas.height = th;
      ctx.drawImage(videoEl, 0, 0, tw, th);
      canvas.toBlob(
        (blob) => {
          if (!blob || !sendChunkCallback) return;
          blob.arrayBuffer().then((buffer) => {
            sendChunkCallback(buffer);
          });
        },
        'image/webp',
        0.6
      );
    }, frameInterval);
  }

  function stopFrameSender() {
    if (frameTimer) {
      clearInterval(frameTimer);
      frameTimer = null;
    }
    _currentVideoEl = null;
  }

  function createRemoteView(peerId, container) {
    const isLocal = peerId === 'You';
    const el = isLocal
      ? (function () {
          const v = document.createElement('video');
          v.autoplay = true;
          v.playsInline = true;
          v.muted = true;
          return v;
        })()
      : document.createElement('img');
    el.setAttribute('data-peer', peerId);
    const label = document.createElement('span');
    label.className = 'label';
    label.textContent = peerId;
    const cell = document.createElement('div');
    cell.className = 'video-cell';
    cell.appendChild(el);
    cell.appendChild(label);
    container.appendChild(cell);
    return { video: el, cell };
  }

  let _prevUrls = new WeakMap();

  function playChunkInVideo(el, chunk) {
    if (!chunk || !el) return;
    let view;
    if (chunk instanceof ArrayBuffer) {
      view = new Uint8Array(chunk);
    } else if (chunk instanceof Uint8Array) {
      view = chunk;
    } else {
      return;
    }
    const prev = _prevUrls.get(el);
    const blob = new Blob([view], { type: 'image/webp' });
    const url = URL.createObjectURL(blob);
    el.src = url;
    if (prev) URL.revokeObjectURL(prev);
    _prevUrls.set(el, url);
  }

  return {
    startCapture,
    startScreenShare,
    stopCapture,
    setSendChunkCallback,
    createRemoteView,
    playChunkInVideo,
    startFrameSender,
    stopFrameSender,
    getSettings,
    setSettings,
  };
})();

if (typeof window !== 'undefined') {
  window.MediaPipeline = MediaPipeline;
}
