import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { ChevronDown } from "lucide-react";

import { HIDDEN_MENU_STYLE, useFloatingMenu } from "./useFloatingMenu.jsx";

const normalizeColor = (input) => {
  let value = String(input ?? "").trim();
  if (!value) return "#000000";
  if (!value.startsWith("#")) value = `#${value}`;

  if (/^#[0-9a-f]{3}$/i.test(value)) {
    value = `#${value
      .slice(1)
      .split("")
      .map((part) => part + part)
      .join("")}`;
  }

  return /^#[0-9a-f]{6}$/i.test(value) ? value.toLowerCase() : "#000000";
};

const hexToHsl = (hex) => {
  const value = normalizeColor(hex).slice(1);
  const r = parseInt(value.slice(0, 2), 16) / 255;
  const g = parseInt(value.slice(2, 4), 16) / 255;
  const b = parseInt(value.slice(4, 6), 16) / 255;

  const max = Math.max(r, g, b);
  const min = Math.min(r, g, b);
  const delta = max - min;
  const lightness = (max + min) / 2;
  let hue = 0;
  let saturation = 0;

  if (delta !== 0) {
    saturation = delta / (1 - Math.abs(2 * lightness - 1));
    if (max === r) hue = ((g - b) / delta) % 6;
    else if (max === g) hue = (b - r) / delta + 2;
    else hue = (r - g) / delta + 4;
    hue *= 60;
    if (hue < 0) hue += 360;
  }

  return {
    h: Math.round(hue),
    s: Math.round(saturation * 100),
    l: Math.round(lightness * 100),
  };
};

const hslToHex = ({ h, s, l }) => {
  const saturation = s / 100;
  const lightness = l / 100;
  const chroma = (1 - Math.abs(2 * lightness - 1)) * saturation;
  const x = chroma * (1 - Math.abs(((h / 60) % 2) - 1));
  const m = lightness - chroma / 2;

  let red = 0;
  let green = 0;
  let blue = 0;

  if (h < 60) [red, green, blue] = [chroma, x, 0];
  else if (h < 120) [red, green, blue] = [x, chroma, 0];
  else if (h < 180) [red, green, blue] = [0, chroma, x];
  else if (h < 240) [red, green, blue] = [0, x, chroma];
  else if (h < 300) [red, green, blue] = [x, 0, chroma];
  else [red, green, blue] = [chroma, 0, x];

  const toHex = (part) =>
    Math.round((part + m) * 255)
      .toString(16)
      .padStart(2, "0");

  return `#${toHex(red)}${toHex(green)}${toHex(blue)}`;
};

function ColorSlider({
  label,
  min,
  max,
  step = 1,
  value,
  onChange,
  gradient,
  themeClasses,
}) {
  const numeric = Number(value);
  const fraction = Math.max(
    0,
    Math.min(1, ((Number.isFinite(numeric) ? numeric : min) - min) / (max - min)),
  );
  const left = `calc(${(fraction * 100).toFixed(4)}% + ${(
    0.5 - fraction
  ).toFixed(4)}rem)`;

  return (
    <label className="flex items-center gap-2">
      <span
        className={`w-3 shrink-0 text-[9px] font-black uppercase ${themeClasses.label}`}
      >
        {label}
      </span>
      <div className="relative h-2.5 min-w-0 flex-1 rounded-full focus-within:ring-2 focus-within:ring-blue-600/25">
        <div
          className="absolute inset-y-0 left-[2px] right-[2px] rounded-full border border-current/10"
          style={{ background: gradient }}
        />
        <input
          type="range"
          min={min}
          max={max}
          step={step}
          value={value}
          aria-label={label}
          onChange={onChange}
          className="color-slider-input absolute inset-0 h-full w-full cursor-pointer appearance-none opacity-0"
        />
        <span
          className="pointer-events-none absolute top-1/2 h-4 w-4 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-blue-500 bg-white shadow-md"
          style={{ left }}
        />
      </div>
    </label>
  );
}

export function ColorPicker({ value, onChange, themeClasses }) {
  const current = normalizeColor(value);
  const [isOpen, setIsOpen] = useState(false);
  const [draft, setDraft] = useState(current);
  const [hexInput, setHexInput] = useState(current);
  const [hsl, setHsl] = useState(() => hexToHsl(current));
  const anchorRef = useRef(null);
  const { menuRef, menuStyle } = useFloatingMenu({
    anchorRef,
    open: isOpen,
  });

  useEffect(() => {
    if (current === draft) return;
    setDraft(current);
    setHexInput(current);
    setHsl(hexToHsl(current));
  }, [current]);

  useEffect(() => {
    if (draft === current) return;

    const timer = setTimeout(() => {
      onChange?.(draft);
    }, 120);

    return () => clearTimeout(timer);
  }, [draft, current, onChange]);

  const closeMenu = () => {
    setIsOpen(false);
    if (draft !== current) onChange?.(draft);
  };

  useEffect(() => {
    if (!isOpen) return;

    const handlePointerDown = (event) => {
      if (
        !anchorRef.current?.contains(event.target) &&
        !menuRef.current?.contains(event.target)
      ) {
        closeMenu();
      }
    };

    const handleKeyDown = (event) => {
      if (event.key === "Escape") closeMenu();
    };

    document.addEventListener("mousedown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);

    return () => {
      document.removeEventListener("mousedown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  });

  const setColor = (nextColor) => {
    const normalized = normalizeColor(nextColor);
    setDraft(normalized);
    setHexInput(normalized);
    setHsl(hexToHsl(normalized));
  };

  const updateHsl = (patch) => {
    const next = { ...hsl, ...patch };
    setHsl(next);
    const nextColor = hslToHex(next);
    setDraft(nextColor);
    setHexInput(nextColor);
  };

  const saturationStart = hslToHex({ h: hsl.h, s: 0, l: hsl.l });
  const saturationEnd = hslToHex({ h: hsl.h, s: 100, l: hsl.l });
  const lightnessMiddle = hslToHex({ h: hsl.h, s: hsl.s, l: 50 });

  return (
    <div ref={anchorRef} className="relative w-full">
      <button
        type="button"
        onClick={() => setIsOpen((prev) => !prev)}
        className={`flex h-10 w-full min-w-0 items-center gap-2 rounded-xl border px-2 text-left transition-colors ${themeClasses.field}`}
      >
        <span
          className="h-6 w-10 shrink-0 rounded-md border border-current/20"
          style={{ backgroundColor: draft }}
        />
        <span className="min-w-0 flex-1 truncate font-mono text-[10px] font-bold uppercase">
          {draft}
        </span>
        <ChevronDown
          size={14}
          className={`shrink-0 opacity-60 transition-transform ${
            isOpen ? "rotate-180" : ""
          }`}
        />
      </button>

      {isOpen &&
        createPortal(
          <div
            ref={menuRef}
            style={menuStyle ?? HIDDEN_MENU_STYLE}
            className={`w-72 rounded-xl border p-3 shadow-xl ${themeClasses.listMenu}`}
          >
            <div className="mb-3 flex items-center gap-2">
              <span
                className="h-8 flex-1 rounded-md border border-current/20"
                style={{ backgroundColor: draft }}
              />
              <span className="shrink-0 font-mono text-[10px] font-bold uppercase">
                {draft}
              </span>
            </div>

            <div className="space-y-2">
              <ColorSlider
                label="H"
                min={0}
                max={360}
                value={hsl.h}
                onChange={(event) =>
                  updateHsl({ h: Number(event.target.value) })
                }
                gradient="linear-gradient(90deg, #ff0000, #ffff00, #00ff00, #00ffff, #0000ff, #ff00ff, #ff0000)"
                themeClasses={themeClasses}
              />
              <ColorSlider
                label="S"
                min={0}
                max={100}
                value={hsl.s}
                onChange={(event) =>
                  updateHsl({ s: Number(event.target.value) })
                }
                gradient={`linear-gradient(90deg, ${saturationStart}, ${saturationEnd})`}
                themeClasses={themeClasses}
              />
              <ColorSlider
                label="L"
                min={0}
                max={100}
                value={hsl.l}
                onChange={(event) =>
                  updateHsl({ l: Number(event.target.value) })
                }
                gradient={`linear-gradient(90deg, #000000, ${lightnessMiddle}, #ffffff)`}
                themeClasses={themeClasses}
              />
            </div>

            <div className="mt-3 flex items-center gap-2">
              <input
                value={hexInput}
                onChange={(event) => setHexInput(event.target.value)}
                onBlur={() => {
                  const normalized = normalizeColor(hexInput);
                  if (normalized) setColor(normalized);
                  else setHexInput(draft);
                }}
                onKeyDown={(event) => {
                  if (event.key === "Enter") {
                    event.preventDefault();
                    const normalized = normalizeColor(hexInput);
                    if (normalized) setColor(normalized);
                    else setHexInput(draft);
                  }
                }}
                placeholder="#000000"
                className={`h-9 min-w-0 flex-1 rounded-lg border px-2 font-mono text-xs font-bold outline-none ${themeClasses.field}`}
              />
              <button
                type="button"
                onClick={closeMenu}
                className={`h-9 rounded-lg border px-3 text-[10px] font-black uppercase italic transition-colors ${themeClasses.button}`}
              >
                OK
              </button>
            </div>
          </div>,
          document.body,
        )}
    </div>
  );
}

export default ColorPicker;
