import { useState, useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { ChevronDown } from "lucide-react";
import { HIDDEN_MENU_STYLE, useFloatingMenu } from "./useFloatingMenu.jsx";

export function DropdownList({
  editable = false,
  disabled = false,
  selectedValue,
  items,
  onChange,
  icon: Icon,
  iconSize = 16,
  themeClasses,
  className = "",
  selectedTextClassName = "",
  style = {},
}) {
  const [isOpen, setIsOpen] = useState(false);
  const dropdownRef = useRef(null);
  const selectedItemRef = useRef(null);
  const { menuRef, menuStyle } = useFloatingMenu({
    anchorRef: dropdownRef,
    open: isOpen,
  });
  const [inputValue, setInputValue] = useState(selectedValue);
  const displayValue =
  items.find((item) => String(item.value) === String(selectedValue))?.label ?? selectedValue;
  useEffect(() => {
    setInputValue(displayValue);
  }, [displayValue]);

  useEffect(() => {
    if (!isOpen) return;

    const menu = menuRef.current;
    const item = selectedItemRef.current;
    if (!menu || !item) return;

    const frame = requestAnimationFrame(() => {
      menu.scrollTop = Math.max(
        0,
        item.offsetTop - (menu.clientHeight - item.offsetHeight) / 2,
      );
    });

    return () => cancelAnimationFrame(frame);
  }, [isOpen]);

  useEffect(() => {
    const handler = (e) => {
      const inAnchor = dropdownRef.current?.contains(e.target);
      const inMenu = menuRef.current?.contains(e.target);
      if (!inAnchor && !inMenu) {
        setIsOpen(false);
      }
    };

    document.addEventListener("mousedown", handler);

    return () => {
      document.removeEventListener("mousedown", handler);
    };
  }, [menuRef]);

  const selectedLabel = items.find(
    (item) => String(item.value) === String(selectedValue),
  )?.label;
  const isSearching =
    editable && inputValue !== (selectedLabel ?? String(selectedValue));

  const query = inputValue.trim().toLowerCase();
  const filteredItems =
    editable && isSearching
      ? items.filter(
          (item) =>
            String(item.label ?? "").toLowerCase().includes(query) ||
            String(item.value ?? "").toLowerCase().includes(query),
        )
      : items;

  return (
    <div ref={dropdownRef} className="relative w-full">
      <button
        type="button"
        style={style}
        disabled={disabled}
        onClick={() => setIsOpen((prev) => !prev)}
        className={`
          w-full
          min-w-0
          flex
          items-center
          justify-between
          gap-2
          overflow-hidden
          rounded-xl
          border
          disabled:opacity-50
          disabled:cursor-not-allowed
          
          ${themeClasses.field}
          ${className}
        `}
      >
        <div className="flex flex-1 items-center gap-2 min-w-0 overflow-hidden">
          {Icon && <Icon size={iconSize} className="text-blue-600 shrink-0" />}

          {editable ? (
            <input
              value={inputValue}
              disabled={disabled}
              onChange={(e) => {
                const value = e.target.value.replace(/^\s+/, "");
                setInputValue(value);
                setIsOpen(true);
              }}
              onClick={(e) => e.stopPropagation()}
              onFocus={() => setIsOpen(true)}
              onBlur={() => {
                const value = inputValue.trim();
                if (value !== String(selectedValue ?? "")) {
                  onChange(value);
                }
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  const value = inputValue.trim();
                  setInputValue(value);
                  onChange(value);
                  setIsOpen(false);
                }

                if (e.key === "Escape") {
                  setInputValue(displayValue);
                  setIsOpen(false);
                }
              }}
              className={`
                w-full
                min-w-0
                bg-transparent
                outline-none
                text-xs
                font-bold
              `}
            />
          ) : (
            <span
              className={`truncate flex-1 min-w-0 text-xs font-bold ${selectedTextClassName}`}
            >
              {selectedValue}
            </span>
          )}
        </div>

        <ChevronDown
          size={iconSize}
          className={`opacity-60 shrink-0 translate-x-0.5 transition-transform ${
            isOpen ? "rotate-180" : ""
          }`}
        />
      </button>

      {isOpen && !disabled &&
        createPortal(
          <div
            ref={menuRef}
            style={menuStyle ?? HIDDEN_MENU_STYLE}
            className={`
              max-h-64
              overflow-y-auto
              custom-scrollbar
              rounded-xl
              border
              shadow-xl
              ${themeClasses.listMenu || themeClasses.solidField || themeClasses.field}
            `}
          >
            {filteredItems.map((item) => {
              const isSelected =
                String(item.value) === String(selectedValue);
              return (
                <button
                  key={item.value}
                  ref={isSelected ? selectedItemRef : null}
                  type="button"
                  aria-selected={isSelected}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => {
                    setInputValue(item.label);
                    onChange(item.value);
                    setIsOpen(false);
                  }}
                  className={`
                    w-full
                    truncate
                    text-left
                    px-4
                    py-2
                    text-xs
                    font-bold
                    transition-colors
                    hover:bg-blue-600
                    hover:text-white
                    ${themeClasses.listMenu}
                    ${isSelected ? "bg-blue-600/10 text-blue-500" : ""}
                  `}
                >
                  {item.label}
                </button>
              );
            })}
          </div>,
          document.body,
        )}
    </div>
  );
}
