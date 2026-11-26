import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Crop } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { Field } from "../ui/Field.jsx";

const clamp = (value, min, max) => Math.max(min, Math.min(max, value));

const ImageCropModal = ({
  isOpen,
  imageSrc,
  aspectRatio = 1,
  outputWidth = 512,
  outputHeight = 512,
  title,
  onClose,
  onApply,
  themeClasses,
  locale,
}) => {
  const containerRef = useRef(null);
  const canvasRef = useRef(null);
  const dragRef = useRef(null);

  const [source, setSource] = useState(null);
  const [size, setSize] = useState({ width: 0, height: 0 });
  const [zoom, setZoom] = useState(1);
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const [videoDuration, setVideoDuration] = useState(0);
  const [videoTime, setVideoTime] = useState(0);
  const [frameVersion, setFrameVersion] = useState(0);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!isOpen) return;
    setZoom(1);
    setPan({ x: 0, y: 0 });
    setVideoDuration(0);
    setVideoTime(0);
    setFrameVersion(0);
    setSaving(false);
    setError("");
    setSource(null);
    dragRef.current = null;
    window.getSelection()?.removeAllRanges();
    if (document.activeElement instanceof HTMLElement) {
      document.activeElement.blur();
    }
  }, [isOpen, imageSrc]);

  useEffect(() => {
    if (!isOpen || !imageSrc) return;

    let cancelled = false;

    if (imageSrc.startsWith("data:video/")) {
      const video = document.createElement("video");
      video.src = imageSrc;
      video.muted = true;
      video.playsInline = true;
      video.preload = "auto";
      video.style.position = "fixed";
      video.style.width = "1px";
      video.style.height = "1px";
      video.style.opacity = "0";
      video.style.pointerEvents = "none";
      document.body.appendChild(video);

      const markReady = () => {
        if (cancelled || !video.videoWidth || !video.videoHeight) return;
        setSource({
          el: video,
          width: video.videoWidth,
          height: video.videoHeight,
          isVideo: true,
        });
        setVideoDuration(Number(video.duration) || 0);
        setFrameVersion((value) => value + 1);
      };

      video.onloadeddata = markReady;
      video.onloadedmetadata = () => {
        if (cancelled) return;
        setVideoDuration(Number(video.duration) || 0);
        markReady();
        try {
          video.currentTime = 0;
        } catch {
          // ignore
        }
      };
      video.onseeked = () => {
        if (cancelled) return;
        setVideoTime(Number(video.currentTime) || 0);
        markReady();
        setFrameVersion((value) => value + 1);
      };
      video.onerror = () => {
        if (!cancelled) setError("Unable to load the video");
      };
      video.load();

      return () => {
        cancelled = true;
        video.onloadeddata = null;
        video.onloadedmetadata = null;
        video.onseeked = null;
        video.onerror = null;
        video.pause();
        video.removeAttribute("src");
        try {
          video.load();
        } catch {
          // ignore
        }
        video.remove();
      };
    }

    const img = new Image();
    img.onload = () => {
      if (!cancelled) {
        setSource({
          el: img,
          width: img.naturalWidth || 300,
          height: img.naturalHeight || 150,
          isVideo: false,
        });
      }
    };
    img.onerror = () => {
      if (!cancelled) setError("Unable to load the image");
    };
    img.src = imageSrc;

    return () => {
      cancelled = true;
      img.onload = null;
      img.onerror = null;
    };
  }, [isOpen, imageSrc]);

  useEffect(() => {
    if (!isOpen) return;
    const el = containerRef.current;
    if (!el) return;

    const update = () => {
      setSize({ width: el.clientWidth, height: el.clientHeight });
    };

    update();
    const observer = new ResizeObserver(update);
    observer.observe(el);

    return () => observer.disconnect();
  }, [isOpen, aspectRatio]);

  const geometry = useMemo(() => {
    if (!source || size.width <= 0 || size.height <= 0) return null;

    const baseScale = Math.max(
      size.width / source.width,
      size.height / source.height,
    );
    const scale = baseScale * zoom;
    const displayWidth = source.width * scale;
    const displayHeight = source.height * scale;
    const maxPanX = Math.abs(displayWidth - size.width) / 2;
    const maxPanY = Math.abs(displayHeight - size.height) / 2;
    const panX = clamp(pan.x, -maxPanX, maxPanX);
    const panY = clamp(pan.y, -maxPanY, maxPanY);

    return {
      scale,
      displayWidth,
      displayHeight,
      left: (size.width - displayWidth) / 2 + panX,
      top: (size.height - displayHeight) / 2 + panY,
      panX,
      panY,
      maxPanX,
      maxPanY,
    };
  }, [source, size, zoom, pan]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas || !source || !geometry || size.width <= 0 || size.height <= 0) {
      return;
    }

    const dpr = window.devicePixelRatio || 1;
    canvas.width = Math.max(1, Math.round(size.width * dpr));
    canvas.height = Math.max(1, Math.round(size.height * dpr));

    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, size.width, size.height);
    ctx.drawImage(
      source.el,
      geometry.left,
      geometry.top,
      geometry.displayWidth,
      geometry.displayHeight,
    );
  }, [source, geometry, size, frameVersion]);

  const clearTextSelection = useCallback(() => {
    window.getSelection()?.removeAllRanges();
  }, []);

  const handlePointerDown = useCallback(
    (event) => {
      if (!geometry || saving) return;
      event.preventDefault();
      clearTextSelection();
      event.currentTarget.setPointerCapture?.(event.pointerId);
      dragRef.current = {
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        panX: geometry.panX,
        panY: geometry.panY,
      };
    },
    [geometry, saving, clearTextSelection],
  );

  const handlePointerMove = useCallback(
    (event) => {
      const drag = dragRef.current;
      if (!drag || !geometry) return;
      event.preventDefault();
      setPan({
        x: drag.panX + event.clientX - drag.startX,
        y: drag.panY + event.clientY - drag.startY,
      });
    },
    [geometry],
  );

  const handlePointerUp = useCallback((event) => {
    if (dragRef.current?.pointerId === event.pointerId) {
      dragRef.current = null;
      event.currentTarget.releasePointerCapture?.(event.pointerId);
    }
  }, []);

  const handleLostPointerCapture = useCallback(() => {
    dragRef.current = null;
  }, []);

  useEffect(() => {
    if (!isOpen) return;

    const clearDrag = () => {
      dragRef.current = null;
    };

    window.addEventListener("pointerup", clearDrag);
    window.addEventListener("pointercancel", clearDrag);
    return () => {
      window.removeEventListener("pointerup", clearDrag);
      window.removeEventListener("pointercancel", clearDrag);
    };
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen || !source || !geometry || saving) return;

    const isTypingTarget = (target) =>
      target instanceof HTMLElement &&
      (target.isContentEditable ||
        ["TEXTAREA", "SELECT"].includes(target.tagName) ||
        (target.tagName === "INPUT" && target.type !== "range"));

    const handleKeyDown = (event) => {
      if (
        event.defaultPrevented ||
        event.altKey ||
        event.ctrlKey ||
        event.metaKey ||
        isTypingTarget(event.target)
      ) {
        return;
      }

      const step = event.shiftKey ? 10 : 2;
      let dx = 0;
      let dy = 0;

      switch (event.key) {
        case "ArrowLeft":
          dx = -step;
          break;
        case "ArrowRight":
          dx = step;
          break;
        case "ArrowUp":
          dy = -step;
          break;
        case "ArrowDown":
          dy = step;
          break;
        default:
          return;
      }

      event.preventDefault();
      setPan((current) => ({
        x: clamp(current.x + dx, -geometry.maxPanX, geometry.maxPanX),
        y: clamp(current.y + dy, -geometry.maxPanY, geometry.maxPanY),
      }));
    };

    window.addEventListener("keydown", handleKeyDown, true);
    return () => window.removeEventListener("keydown", handleKeyDown, true);
  }, [isOpen, source, geometry, saving]);

  const handleVideoTimeChange = useCallback(
    (value) => {
      const time = parseFloat(value);
      if (!Number.isFinite(time)) return;
      setVideoTime(time);
      if (source?.isVideo && source.el) {
        try {
          source.el.currentTime = time;
        } catch {
          // ignore
        }
      }
    },
    [source],
  );

  const handleApply = useCallback(async () => {
    if (!source || !geometry || saving) return;

    setSaving(true);
    setError("");

    try {
      const canvas = document.createElement("canvas");
      canvas.width = Math.max(1, Math.round(outputWidth));
      canvas.height = Math.max(1, Math.round(outputHeight));

      const ctx = canvas.getContext("2d");
      if (!ctx) throw new Error("Canvas is not available");

      const scaleX = canvas.width / size.width;
      const scaleY = canvas.height / size.height;

      ctx.drawImage(
        source.el,
        geometry.left * scaleX,
        geometry.top * scaleY,
        geometry.displayWidth * scaleX,
        geometry.displayHeight * scaleY,
      );

      const dataUrl = canvas.toDataURL("image/png");
      await onApply?.(dataUrl);
    } catch (err) {
      setError(String(err?.message ?? err));
    } finally {
      setSaving(false);
    }
  }, [source, geometry, size, outputWidth, outputHeight, onApply, saving]);

  if (!isOpen) return null;

  const footer = (
    <div className="flex gap-2">
      <button
        type="button"
        onClick={onClose}
        disabled={saving}
        className={`flex-1 h-[48px] rounded-xl border font-black uppercase italic tracking-wider text-[11px] ${themeClasses.button} ${
          saving ? "opacity-50 cursor-not-allowed" : ""
        }`}
      >
        {locale.CropCancelButton}
      </button>
      <button
        type="button"
        onClick={handleApply}
        disabled={!source || saving}
        className={`flex-1 h-[48px] rounded-xl font-black uppercase italic tracking-wider text-[11px] text-white bg-blue-600 hover:bg-blue-500 ${
          !source || saving ? "opacity-50 cursor-not-allowed" : ""
        }`}
      >
        {saving ? "..." : locale.CropApplyButton}
      </button>
    </div>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={saving ? undefined : onClose}
      title={title || locale.CropTitle}
      icon={Crop}
      iconColor="blue"
      themeClasses={themeClasses}
      footer={footer}
      layer="110"
      width="max-w-2xl"
      cardClassName="select-none"
    >
      <div className="p-6 space-y-3 select-none">
        <div
          ref={containerRef}
          className={`relative mx-auto w-full max-w-[420px] overflow-hidden rounded-xl border ${themeClasses.field}`}
          style={{ aspectRatio: String(aspectRatio) }}
        >
          <canvas
            ref={canvasRef}
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerCancel={handlePointerUp}
            onLostPointerCapture={handleLostPointerCapture}
            className="absolute inset-0 h-full w-full touch-none cursor-grab active:cursor-grabbing"
          />
        </div>

        {source?.isVideo && (
          <div className="flex flex-col gap-1">
            <span className={`text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}>
              {locale.CropFrameLabel}
            </span>
            <div onPointerDownCapture={clearTextSelection} onMouseDownCapture={clearTextSelection}>
              <Field
                variant="range"
                solid
                min={0}
                max={Math.max(0.01, videoDuration)}
                step={0.01}
                value={Math.min(videoTime, Math.max(0.01, videoDuration))}
                onChange={handleVideoTimeChange}
                resetValue={0}
                formatValue={(value) => `${parseFloat(value).toFixed(2)}s`}
                themeClasses={themeClasses}
              />
            </div>
          </div>
        )}

        <div className="flex flex-col gap-1">
          <span className={`text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}>
            {locale.CropZoomLabel}
          </span>
          <div onPointerDownCapture={clearTextSelection} onMouseDownCapture={clearTextSelection}>
            <Field
              variant="range"
              solid
              min={0.1}
              max={4}
              step={0.05}
              value={zoom}
              onChange={(value) => setZoom(parseFloat(value))}
              resetValue={1}
              formatValue={(value) => `${parseFloat(value).toFixed(2)}×`}
              themeClasses={themeClasses}
            />
          </div>
        </div>

        <p className="text-[10px] leading-relaxed opacity-50">{locale.CropHint}</p>

        {error && (
          <div className="text-xs font-bold text-red-500 break-words">
            {error}
          </div>
        )}
      </div>
    </Modal>
  );
};

export default ImageCropModal;
