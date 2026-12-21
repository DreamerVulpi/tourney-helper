import { useEffect, useState } from "react";

export function StartHint({ hint, onClose, theme }) {
  const [rect, setRect] = useState(null);

  useEffect(() => {
    if (!hint) {
      setRect(null);
      return;
    }

    const selector = `[data-hint="${hint.target}"]`;
    const update = () => {
      const el = document.querySelector(selector);
      if (!el) {
        setRect(null);
        return;
      }
      const r = el.getBoundingClientRect();
      setRect({
        left: r.left,
        top: r.top,
        right: r.right,
        bottom: r.bottom,
        width: r.width,
        height: r.height,
      });
    };

    const target = document.querySelector(selector);
    target?.classList.add("start-hint-target");
    target?.scrollIntoView?.({ block: "nearest", inline: "nearest", behavior: "smooth" });
    update();

    window.addEventListener("resize", update);
    window.addEventListener("scroll", update, true);
    const timer = setTimeout(onClose, 5000);
    const onKeyDown = (event) => {
      if (event.key === "Escape") onClose();
    };
    const onMouseDown = (event) => {
      if (event.target.closest?.(".start-hint")) return;
      onClose();
    };
    window.addEventListener("keydown", onKeyDown);
    document.addEventListener("mousedown", onMouseDown, true);

    return () => {
      clearTimeout(timer);
      window.removeEventListener("resize", update);
      window.removeEventListener("scroll", update, true);
      window.removeEventListener("keydown", onKeyDown);
      document.removeEventListener("mousedown", onMouseDown, true);
      document.querySelector(selector)?.classList.remove("start-hint-target");
    };
  }, [hint, onClose]);

  if (!hint || !rect) return null;

  const dark = theme === "dark";
  const bubbleClass = dark
    ? "border-amber-500/40 bg-[#111111] text-amber-100"
    : "border-amber-300 bg-white text-amber-800";
  const arrowBg = dark ? "bg-[#111111]" : "bg-white";
  const arrowBorder = dark ? "border-amber-500/40" : "border-amber-300";

  let style;
  let arrowClass;
  if (hint.position === "right") {
    style = {
      left: rect.right + 12,
      top: rect.top + rect.height / 2,
      transform: "translateY(-50%)",
    };
    arrowClass = "-left-[6px] top-1/2 -translate-y-1/2 border-t-0 border-r-0";
  } else if (hint.position === "left") {
    style = {
      left: rect.left - 12,
      top: rect.top + rect.height / 2,
      transform: "translate(-100%, -50%)",
    };
    arrowClass = "-right-[6px] top-1/2 -translate-y-1/2 border-b-0 border-l-0";
  } else {
    style = {
      left: rect.left + rect.width / 2,
      top: rect.bottom + 12,
      transform: "translateX(-50%)",
    };
    arrowClass = "-top-[6px] left-1/2 -translate-x-1/2 border-b-0 border-r-0";
  }

  return (
    <div
      role="status"
      className={`start-hint fixed z-[100] max-w-xs rounded-xl border px-4 py-3 text-xs font-bold leading-relaxed shadow-2xl ${bubbleClass}`}
      style={style}
    >
      <span
        className={`absolute h-3 w-3 rotate-45 border ${arrowBorder} ${arrowBg} ${arrowClass}`}
      />
      <span className="relative">{hint.message}</span>
    </div>
  );
}

export default StartHint;
