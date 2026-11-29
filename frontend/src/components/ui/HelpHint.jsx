import {
  isValidElement,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import { HelpCircle, X } from "lucide-react";

const GAP = 8;
const VIEWPORT_PADDING = 8;

const HIDDEN_POPOVER_STYLE = {
  position: "fixed",
  top: 0,
  left: 0,
  visibility: "hidden",
  pointerEvents: "none",
  zIndex: 1000,
};

export function HelpHint({
  title,
  text,
  hint,
  locale,
  media,

  themeClasses,
  placement = "auto",
  className = "ml-1",
  popoverClassName = "",
  icon: Icon = HelpCircle,
  iconSize = 14,
  buttonLabel,
  closeLabel,
  zIndex,
}) {
  const anchorRef = useRef(null);
  const popoverRef = useRef(null);

  const [isOpen, setIsOpen] = useState(false);
  const [popoverStyle, setPopoverStyle] = useState(null);

  const source = hint ?? locale ?? {};
  const resolvedTitle = title ?? source.Title ?? source.Question ?? "";
  const resolvedText = text ?? source.Text ?? source.Answer ?? "";
  const resolvedMedia = media ?? source.Media;
  const resolvedButtonLabel =
    buttonLabel ?? source.ButtonLabel ?? resolvedTitle ?? "Help";
  const resolvedCloseLabel = closeLabel ?? source.CloseLabel ?? "Close";

  const isMediaElement = isValidElement(resolvedMedia);
  const mediaSrc =
    typeof resolvedMedia === "string"
      ? resolvedMedia
      : resolvedMedia?.src ?? "";
  const mediaAlt =
    typeof resolvedMedia === "object" && resolvedMedia?.alt
      ? resolvedMedia.alt
      : resolvedTitle;
  const mediaType =
    (typeof resolvedMedia === "object" && resolvedMedia?.type) ||
    (/\.(webm|mp4|ogg)(\?.*)?$/i.test(mediaSrc) ? "video/mp4" : "image/gif");
  const isVideo = mediaType.startsWith("video/");

  const cardClass =
    themeClasses?.card ?? "bg-[#111111] border-white/10 text-white";
  const dividerClass = themeClasses?.divider ?? "border-white/10";

  const updatePosition = useCallback(() => {
    const anchor = anchorRef.current;
    const popover = popoverRef.current;
    if (!anchor || !popover) return;

    const rect = anchor.getBoundingClientRect();
    const width = popover.offsetWidth;
    const height = popover.offsetHeight;

    const maxLeft = window.innerWidth - VIEWPORT_PADDING - width;
    const maxTop = window.innerHeight - VIEWPORT_PADDING - height;

    const rightSideLeft = rect.right + GAP;
    const leftSideLeft = rect.left - GAP - width;

    let left = rightSideLeft;

    if (placement === "left") {
      left = leftSideLeft;
    } else if (placement === "auto" && rightSideLeft > maxLeft) {
      left = leftSideLeft;
    }

    if (left > maxLeft) left = maxLeft;
    if (left < VIEWPORT_PADDING) left = VIEWPORT_PADDING;

    let top = rect.top + rect.height / 2 - height / 2;

    if (top > maxTop) top = maxTop;
    if (top < VIEWPORT_PADDING) top = VIEWPORT_PADDING;

    const modalEl = anchor.closest("[data-modal-layer]");
    const modalLayer = modalEl
      ? Number(modalEl.getAttribute("data-modal-layer")) || 0
      : 0;

    setPopoverStyle({
      position: "fixed",
      top,
      left,
      zIndex:
        zIndex ?? (modalLayer > 0 ? modalLayer + 5 : 1000),
    });
  }, [placement, zIndex]);

  useLayoutEffect(() => {
    if (!isOpen) {
      setPopoverStyle(null);
      return;
    }

    updatePosition();
    const frame = requestAnimationFrame(updatePosition);

    window.addEventListener("resize", updatePosition);
    window.addEventListener("scroll", updatePosition, true);

    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("scroll", updatePosition, true);
    };
  }, [isOpen, updatePosition]);

  useEffect(() => {
    if (!isOpen) return;

    const handlePointerDown = (event) => {
      const inAnchor = anchorRef.current?.contains(event.target);
      const inPopover = popoverRef.current?.contains(event.target);

      if (!inAnchor && !inPopover) {
        setIsOpen(false);
      }
    };

    const handleKeyDown = (event) => {
      if (event.key === "Escape") {
        setIsOpen(false);
      }
    };

    document.addEventListener("mousedown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);

    return () => {
      document.removeEventListener("mousedown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [isOpen]);

  return (
    <>
      <button
        ref={anchorRef}
        type="button"
        aria-label={resolvedButtonLabel}
        aria-haspopup="dialog"
        aria-expanded={isOpen}
        onClick={(event) => {
          event.preventDefault();
          event.stopPropagation();
          setIsOpen((prev) => !prev);
        }}
        style={{ width: iconSize + 2, height: iconSize + 2 }}
        className={`
          inline-flex
          items-center
          justify-center
          align-middle
          rounded-full
          text-blue-500/80
          hover:text-blue-400
          hover:bg-blue-500/10
          active:scale-90
          transition-all
          shrink-0
          ${className}
        `}
      >
        <Icon size={iconSize} strokeWidth={2.5} />
      </button>

      {isOpen &&
        createPortal(
          <div
            ref={popoverRef}
            role="dialog"
            aria-label={resolvedTitle || resolvedButtonLabel}
            onClick={(event) => event.stopPropagation()}
            onMouseDown={(event) => event.stopPropagation()}
            style={popoverStyle ?? HIDDEN_POPOVER_STYLE}
            className={`
              w-72
              max-w-[calc(100vw-1rem)]
              max-h-[calc(100vh-1rem)]
              overflow-y-auto
              custom-scrollbar
              rounded-xl
              border
              p-3
              shadow-2xl
              ${cardClass}
              ${popoverClassName}
            `}
          >
            <div className="flex items-start justify-between gap-3">
              <div className="flex items-start gap-2 min-w-0">
                <Icon
                  size={14}
                  strokeWidth={2.5}
                  className="text-blue-500 shrink-0 mt-[1px]"
                />

                {resolvedTitle && (
                  <span className="text-[11px] font-black uppercase italic leading-tight break-words">
                    {resolvedTitle}
                  </span>
                )}
              </div>

              <button
                type="button"
                aria-label={resolvedCloseLabel}
                onClick={() => setIsOpen(false)}
                className="
                  p-1
                  rounded-md
                  text-slate-500
                  hover:text-red-500
                  hover:bg-red-500/10
                  transition-colors
                  shrink-0
                "
              >
                <X size={13} />
              </button>
            </div>

            {resolvedText && (
              <div className="mt-2 text-xs leading-relaxed whitespace-pre-line break-words opacity-80">
                {resolvedText}
              </div>
            )}

            {resolvedMedia && (
              <div
                className={`mt-3 overflow-hidden rounded-lg border ${dividerClass}`}
              >
                {isMediaElement ? (
                  resolvedMedia
                ) : isVideo ? (
                  <video
                    src={mediaSrc}
                    autoPlay
                    loop
                    muted
                    playsInline
                    onLoadedMetadata={updatePosition}
                    className="block w-full max-h-56 object-contain bg-black/20"
                  />
                ) : (
                  <img
                    src={mediaSrc}
                    alt={mediaAlt}
                    onLoad={updatePosition}
                    className="block w-full max-h-56 object-contain bg-black/20"
                  />
                )}
              </div>
            )}
          </div>,
          document.body,
        )}
    </>
  );
}

export default HelpHint;
