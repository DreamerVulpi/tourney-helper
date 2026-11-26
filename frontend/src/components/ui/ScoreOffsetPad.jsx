import React, { useEffect, useRef, useState } from "react";
import { RotateCcw } from "lucide-react";

const clamp = (value, max) => Math.max(-max, Math.min(max, value));

const OffsetInput = ({ axis, value, max, onChange }) => {
  const cancelRef = useRef(false);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(String(value));

  useEffect(() => {
    if (!editing) setDraft(String(value));
  }, [value, editing]);

  const commit = () => {
    if (cancelRef.current) {
      cancelRef.current = false;
      setDraft(String(value));
      setEditing(false);
      return;
    }

    const parsed = Number.parseInt(draft, 10);
    const next = Number.isFinite(parsed) ? clamp(parsed, max) : value;
    setDraft(String(next));
    setEditing(false);
    if (next !== value) onChange(next);
  };

  return (
    <input
      type="text"
      inputMode="numeric"
      spellCheck={false}
      aria-label={axis}
      value={editing ? draft : String(value)}
      onFocus={(event) => {
        const input = event.currentTarget;
        setEditing(true);
        setDraft(String(value));
        requestAnimationFrame(() => input.select());
      }}
      onChange={(event) => {
        const negative = event.target.value.trimStart().startsWith("-");
        const digits = event.target.value.replace(/[^\d]/g, "");
        setDraft(`${negative ? "-" : ""}${digits}`);
      }}
      onBlur={commit}
      onKeyDown={(event) => {
        if (event.key === "Enter") {
          event.preventDefault();
          event.currentTarget.blur();
        } else if (event.key === "Escape") {
          event.preventDefault();
          cancelRef.current = true;
          setDraft(String(value));
          setEditing(false);
          event.currentTarget.blur();
        }
      }}
      className="w-[1.125rem] min-w-0 bg-transparent p-0 text-center outline-none"
    />
  );
};

export function ScoreOffsetPad({
  x = 0,
  y = 0,
  max = 24,
  onChange,
  themeClasses,
  resetLabel = "Reset",
}) {
  const padRef = useRef(null);
  const [dragging, setDragging] = useState(false);

  const updateFromEvent = (event) => {
    const pad = padRef.current;
    if (!pad) return;

    const rect = pad.getBoundingClientRect();
    const half = Math.min(rect.width, rect.height) / 2;

    let dx = event.clientX - (rect.left + rect.width / 2);
    let dy = event.clientY - (rect.top + rect.height / 2);

    const distance = Math.hypot(dx, dy);
    if (distance > half) {
      dx = (dx / distance) * half;
      dy = (dy / distance) * half;
    }

    const nextX = Math.round((dx / half) * max);
    const nextY = Math.round((-dy / half) * max);
    onChange?.(nextX, nextY);
  };

  const handlePointerDown = (event) => {
    event.currentTarget.setPointerCapture?.(event.pointerId);
    setDragging(true);
    updateFromEvent(event);
  };

  const handlePointerMove = (event) => {
    if (!dragging) return;
    updateFromEvent(event);
  };

  const handlePointerUp = (event) => {
    setDragging(false);
    event.currentTarget.releasePointerCapture?.(event.pointerId);
  };

  const handleKeyDown = (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;

    const step = event.shiftKey ? 5 : 1;
    let nextX = x;
    let nextY = y;

    switch (event.key) {
      case "ArrowLeft":
        nextX -= step;
        break;
      case "ArrowRight":
        nextX += step;
        break;
      case "ArrowUp":
        nextY += step;
        break;
      case "ArrowDown":
        nextY -= step;
        break;
      default:
        return;
    }

    event.preventDefault();
    onChange?.(clamp(nextX, max), clamp(nextY, max));
  };

  const left = `${50 + (x / max) * 42}%`;
  const top = `${50 - (y / max) * 42}%`;

  return (
    <div className="flex flex-col items-center gap-2 w-[5rem]">
      <div
        ref={padRef}
        tabIndex={0}
        role="group"
        aria-label={`X ${x}, Y ${y}`}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerUp}
        onKeyDown={handleKeyDown}
        className={`relative w-[5rem] h-[5rem] rounded-xl border overflow-hidden touch-none cursor-crosshair select-none focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/40 ${
          themeClasses?.field || "bg-slate-900 border-slate-700"
        }`}
      >
        <div className="absolute left-1/2 top-0 bottom-0 w-px bg-current/20" />
        <div className="absolute top-1/2 left-0 right-0 h-px bg-current/20" />

        <div
          className="absolute w-4 h-4 -translate-x-1/2 -translate-y-1/2 rounded-full bg-blue-500 border-2 border-white shadow-lg"
          style={{ left, top }}
        />
      </div>

      <div className="flex w-full items-center justify-center gap-1 text-[9px] font-black uppercase italic opacity-70 whitespace-nowrap">
        <span className="flex items-center">
          X:
          <OffsetInput
            axis="X"
            value={x}
            max={max}
            onChange={(nextX) => onChange?.(nextX, y)}
          />
        </span>
        <span className="flex items-center">
          Y:
          <OffsetInput
            axis="Y"
            value={y}
            max={max}
            onChange={(nextY) => onChange?.(x, nextY)}
          />
        </span>
        <button
          type="button"
          onClick={() => onChange?.(0, 0)}
          title={resetLabel}
          className="p-1 rounded-md hover:bg-white/10 transition-colors"
        >
          <RotateCcw size={12} />
        </button>
      </div>
    </div>
  );
}

export default ScoreOffsetPad;
