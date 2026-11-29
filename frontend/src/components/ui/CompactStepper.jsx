import React, { useEffect, useState } from "react";
import { Minus, Plus, RotateCcw } from "lucide-react";

export function CompactStepper({
  value,
  min = 0,
  max = 100,
  step = 1,
  onChange,
  formatValue = (v) => v,
  resetValue,
  resetLabel = "Reset",
  bare = false,
  editable = false,
  suffix = "",
  valueClassName = "w-9",
  className = "",
  themeClasses,
}) {
  const clamp = (next) => Math.max(min, Math.min(max, next));
  const [draft, setDraft] = useState(String(value));
  const [editing, setEditing] = useState(false);

  useEffect(() => {
    if (!editing) setDraft(String(value));
  }, [value, editing]);

  const baseValue =
    editing && draft.trim() !== "" && Number.isFinite(Number(draft))
      ? clamp(Math.round(Number(draft)))
      : value;

  const commitDraft = () => {
    const text = draft.trim();
    const parsed = Number(text);
    if (text === "" || !Number.isFinite(parsed)) {
      setDraft(String(value));
      return;
    }
    onChange?.(clamp(Math.round(parsed)));
  };

  return (
    <div
      className={
        bare
          ? `flex w-full items-center justify-between gap-0.5 ${className}`
          : `flex w-fit items-center gap-0.5 rounded-lg border pl-1 pr-0.5 py-0.5 ${
              themeClasses?.field || "bg-slate-900 border-slate-700"
            } ${className}`
      }
    >
      <button
        type="button"
        onClick={() => onChange?.(clamp(baseValue - step))}
        disabled={baseValue <= min}
        className="p-0.5 rounded-md hover:bg-white/10 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
      >
        <Minus size={12} />
      </button>

      {editable ? (
        <div className={`flex items-center justify-center gap-0.5 ${valueClassName}`}>
          <input
            type="text"
            inputMode="numeric"
            value={draft}
            onFocus={() => setEditing(true)}
            onChange={(event) => {
              const raw = event.target.value;
              const negative = raw.trimStart().startsWith("-");
              const digits = raw.replace(/[^0-9]/g, "");
              setDraft(negative ? `-${digits}` : digits);
            }}
            onBlur={() => {
              setEditing(false);
              commitDraft();
            }}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.currentTarget.blur();
              }
            }}
            className="w-full min-w-0 bg-transparent text-center text-xs font-black italic tabular-nums outline-none"
          />
          {suffix && (
            <span className="shrink-0 text-[10px] font-black italic opacity-50">
              {suffix}
            </span>
          )}
        </div>
      ) : (
        <span className={`${valueClassName} text-center text-xs font-black italic tabular-nums`}>
          {formatValue(value)}
        </span>
      )}

      <button
        type="button"
        onClick={() => onChange?.(clamp(baseValue + step))}
        disabled={baseValue >= max}
        className="p-0.5 rounded-md hover:bg-white/10 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
      >
        <Plus size={12} />
      </button>

      <button
        type="button"
        onClick={() => onChange?.(resetValue)}
        disabled={resetValue === undefined || value === resetValue}
        title={resetLabel}
        className="p-0.5 rounded-md hover:bg-white/10 disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
      >
        <RotateCcw size={12} />
      </button>
    </div>
  );
}

export default CompactStepper;
