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

  const [image, setImage] = useState(null);
  const [size, setSize] = useState({ width: 0, height: 0 });
  const [zoom, setZoom] = useState(1);
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!isOpen) return;
    setZoom(1);
    setPan({ x: 0, y: 0 });
    setSaving(false);
    setError("");
    setImage(null);
  }, [isOpen, imageSrc]);

  useEffect(() => {
    if (!isOpen || !imageSrc) return;

    const img = new Image();
    img.onload = () => setImage(img);
    img.onerror = () => setError("Unable to load the image");
    img.src = imageSrc;

    return () => {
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
    if (!image || size.width <= 0 || size.height <= 0) return null;

    const baseScale = Math.max(
      size.width / image.naturalWidth,
      size.height / image.naturalHeight,
    );
    const scale = baseScale * zoom;
    const displayWidth = image.naturalWidth * scale;
    const displayHeight = image.naturalHeight * scale;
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
  }, [image, size, zoom, pan]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas || !image || !geometry || size.width <= 0 || size.height <= 0) {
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
      image,
      geometry.left,
      geometry.top,
      geometry.displayWidth,
      geometry.displayHeight,
    );
  }, [image, geometry, size]);

  const handlePointerDown = useCallback(
    (event) => {
      if (!geometry || saving) return;
      event.preventDefault();
      event.currentTarget.setPointerCapture?.(event.pointerId);
      dragRef.current = {
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        panX: geometry.panX,
        panY: geometry.panY,
      };
    },
    [geometry, saving],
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

  const handleApply = useCallback(async () => {
    if (!image || !geometry || saving) return;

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
        image,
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
  }, [image, geometry, size, outputWidth, outputHeight, onApply, saving]);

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
        disabled={!image || saving}
        className={`flex-1 h-[48px] rounded-xl font-black uppercase italic tracking-wider text-[11px] text-white bg-blue-600 hover:bg-blue-500 ${
          !image || saving ? "opacity-50 cursor-not-allowed" : ""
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
    >
      <div className="p-6 space-y-3">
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
            className="absolute inset-0 h-full w-full touch-none cursor-grab active:cursor-grabbing"
          />
        </div>

        <div className="flex flex-col gap-1">
          <span className={`text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}>
            {locale.CropZoomLabel}
          </span>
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

        <p className="text-[10px] leading-relaxed opacity-50">
          {locale.CropHint}
        </p>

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
