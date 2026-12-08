import React, { useState } from "react";
import { Eye, EyeOff, ZoomOut, ZoomIn, RotateCcw, Check, ChevronDown } from "lucide-react";

import { MultiSelectList } from "./MultiSelectList.jsx";
import { DropdownList } from "./DropdownList.jsx";
import { CopyButton } from "./CopyButton.jsx";
import { HelpHint } from "./HelpHint.jsx";
import { HotkeyHint } from "./HotkeyHint.jsx";

function FieldBase({
  label,
  labelClassName = "",
  labelPosition = "top", // top | left
  labelWidth = "auto",

  width = "100%",
  icon: Icon,
  iconHint,
  iconHintActions,
  valueHint,
  valueHintActions,
  labelHint,
  labelHintActions,

  inputClassName = "",
  selectTextClassName = "",

  variant = "input", // input | password | select | copy | button | textarea | mono | combobox
  type = "text",
  isNumber,
  readOnly = false,
  disabled = false,

  min = 0.0,
  max = 1.0,
  step,
  showReset = true,
  resetValue = 1.0,
  formatValue,
  rangeMinIcon,
  rangeMaxIcon,
  solid = false,

  value,
  onChange,
  onClick,
  labelButton,

  items = [],

  placeholder = "",

  height = "2.1rem",
  searchable = false,
  single = false,
  maxVisible = 3,
  locale,
  renderItem,
  renderSelected,
  onRename,
  validateRename,

  themeClasses,
}) {
  const iconSize = height.endsWith("rem")
    ? Math.round(parseFloat(height) * 16 * 0.45)
    : height.endsWith("px")
      ? Math.round(parseFloat(height) * 0.45)
      : 16;

  const RangeMinIcon = rangeMinIcon ?? ZoomOut;
  const RangeMaxIcon = rangeMaxIcon ?? ZoomIn;

  const rangeMin = min ?? 0.5;
  const rangeMax = max ?? 2.0;
  const rangeStep = step ?? 0.05;
  const numericValue = parseFloat(value);

  const [showSecret, setShowSecret] = useState(false);

  const inputType =
    variant === "password" ? (showSecret ? "text" : "password") : type;

  const renderHint = (hint, actions, extraProps = {}) => {
    const Component = actions?.length ? HotkeyHint : HelpHint;

    return (
      <Component
        hint={hint}
        themeClasses={themeClasses}
        {...(actions?.length ? { actionIds: actions } : {})}
        {...extraProps}
      />
    );
  };

  const field = (
    <>
      {variant === "select" ? (
        <DropdownList
          selectedValue={
            items.find((item) => String(item.value) === String(value))?.label ??
            value
          }
          items={items}
          onChange={onChange}
          disabled={disabled}
          icon={Icon}
          iconSize={iconSize}
          themeClasses={themeClasses}
          className="px-4 text-xs font-bold"
          selectedTextClassName={selectTextClassName}
          style={{ height }}
        />
      ) : variant === "multiselect" ? (
        <>
        {console.log("[Field] variant=multiselect items:", items, "value:", value)}
        <MultiSelectList
          selectedValues={Array.isArray(value) ? value : []}
          items={items}
          onChange={onChange}
          disabled={disabled}
          icon={Icon}
          iconSize={iconSize}
          themeClasses={themeClasses}
          className="px-4 text-xs font-bold"
          style={{ height }}
          maxVisible={maxVisible}
          placeholder={placeholder}
          searchable={searchable}
          single={single}
          locale={locale}
          renderItem={renderItem}
          renderSelected={renderSelected}
          onRename={onRename}
          validateRename={validateRename}
        />
        </>
      ) : variant === "copy" ? (
        <div
          style={{ height }}
          className={`
            relative
            flex
            items-center
            rounded-xl
            border
            border-dashed
            px-3
            ${solid ? themeClasses.solidField : themeClasses.field}
          `}
        >
          <div className="flex w-full min-w-0 items-center gap-2">
            {Icon && (
              <span className="flex shrink-0 items-center">
                <Icon
                  size={iconSize}
                  className="text-blue-600 shrink-0"
                />

                {iconHint && renderHint(iconHint, iconHintActions)}
              </span>
            )}

            <span className="min-w-0 flex-1 truncate text-center text-xs font-mono font-bold leading-none text-blue-600 select-text">
              {value}
            </span>

            <span className="shrink-0">
              <CopyButton
                text={value}
                themeClasses={themeClasses}
              />
            </span>
          </div>
        </div>
      ) : variant === "button" ? (
        <button
          type="button"
          onClick={onClick}
          style={{ height }}
          className={`
            w-full
            flex
            rounded-xl
            border
            gap-2
            text-xs
            items-center
            justify-center
            font-black
            uppercase
            italic
            text-black
            ${themeClasses.button}
          `}
        >
          {Icon && (
            <Icon
              size={iconSize}
              className="text-blue-600 pointer-events-none z-10"
            />
          )}

          <span className="leading-none translate-y-[-1px]">
            {labelButton}
          </span>
        </button>
      ) : variant === "textarea" ? (
        <textarea
          placeholder={placeholder}
          value={value}
          readOnly={readOnly}
          onChange={(e) => onChange(e.target.value)}
          className={`
            w-full
            ${height}
            p-3
            rounded-xl
            text-sm
            font-medium
            border
            resize-none
            focus:outline-none
            custom-scrollbar
            ${themeClasses.field}
          `}
        />
      ) : variant === "range" ? (
        <div
            style={{ minHeight: height }}
            className={`
                flex
                items-center
                gap-1.5
                w-full
                min-w-0
                px-3
                py-2
                rounded-xl
                border
                ${solid
                    ? (themeClasses.solidField)
                    : themeClasses.field
                }
            `}
        >
            <button
                type="button"
                onClick={() =>
                    onChange(
                        Math.max(
                            rangeMin,
                            Math.min(rangeMax, numericValue - rangeStep),
                        ),
                    )
                }
                disabled={numericValue <= rangeMin}
                className="
                    shrink-0 p-0.5 rounded-md
                    hover:bg-white/10 active:scale-95
                    disabled:opacity-30 disabled:cursor-not-allowed
                    transition-all
                "
            >
                <RangeMinIcon size={14} className="opacity-60" />
            </button>

            <input
                type="range"
                min={rangeMin}
                max={rangeMax}
                step={rangeStep}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                className={`
                    flex-1
                    min-w-0
                    cursor-pointer
                    accent-amber-500
                    ${themeClasses.range ?? ""}
                `}
            />

            <button
                type="button"
                onClick={() =>
                    onChange(
                        Math.max(
                            rangeMin,
                            Math.min(rangeMax, numericValue + rangeStep),
                        ),
                    )
                }
                disabled={numericValue >= rangeMax}
                className="
                    shrink-0 p-0.5 rounded-md
                    hover:bg-white/10 active:scale-95
                    disabled:opacity-30 disabled:cursor-not-allowed
                    transition-all
                "
            >
                <RangeMaxIcon size={14} className="opacity-60" />
            </button>

            {valueHint && renderHint(valueHint, valueHintActions)}

            <span className="text-xs font-black italic tabular-nums min-w-[3rem] text-right shrink-0">
                {formatValue ? formatValue(value) : `${parseFloat(value).toFixed(2)}×`}
            </span>

            {showReset && (
                <button
                    type="button"
                    onClick={() => onChange(resetValue)}
                    disabled={parseFloat(value) === resetValue}
                    className={`
                        w-5 h-5 flex items-center justify-center rounded-md
                        hover:bg-white/10
                        disabled:opacity-30
                        disabled:cursor-not-allowed
                        transition-colors
                        shrink-0
                    `}
                >
                    <RotateCcw size={11} />
                </button>
            )}
        </div>
      ) : variant === "mono" ? (
        <div
          className={`
            p-4
            rounded-xl
            border
            space-y-2.5
            font-mono
            text-xs
            whitespace-pre-wrap
            break-words
            select-text
            ${themeClasses.field}
          `}
        >
          {value}
        </div>
      ) : variant === "combobox" ? (
        <DropdownList
          editable
          selectedValue={value}
          items={items}
          onChange={onChange}
          disabled={disabled}
          icon={Icon}
          iconSize={iconSize}
          themeClasses={themeClasses}
          className="px-4 text-xs font-bold"
          style={{ height }}
        />
      ) : (
        <div className="relative flex items-center w-full">
          {Icon && (
            <Icon
              size={iconSize}
              className="absolute left-3 text-blue-600 pointer-events-none z-10"
            />
          )}

          <input
            type={inputType}
            inputMode={isNumber ? "numeric" : ""}
            value={value}
            placeholder={placeholder}
            readOnly={readOnly}
            onChange={(e) => onChange(e.target.value)}
            style={{ height }}
            className={`
              w-full
              rounded-xl
              border
              outline-none
              ${variant === "password" ? "pr-9" : "pr-4"}
              ${Icon ? "pl-9" : "px-4"}
              text-xs
              font-bold
              ${themeClasses.field}
              ${inputClassName}
            `}
          />

          {variant === "password" && (
            <button
              type="button"
              onClick={() => setShowSecret((prev) => !prev)}
              className="
                absolute
                right-3
                text-slate-500
                hover:text-blue-500
                transition-colors
              "
            >
              {showSecret ? <EyeOff size={14} /> : <Eye size={14} />}
            </button>
          )}
        </div>
      )}
    </>
  );

  const isLeftLabel = labelPosition === "left";

  return (
    <div
      className={
        isLeftLabel
          ? "flex items-center gap-3"
          : "space-y-1.5"
      }
      style={{ width }}
    >
      {label && (
        labelHint ? (
          <span
            className={
              isLeftLabel
                ? "inline-flex items-center gap-1 shrink-0"
                : "inline-flex items-center gap-1"
            }
          >
            <label
              style={
                isLeftLabel
                  ? { width: labelWidth }
                  : undefined
              }
              className={`
                text-xs
                font-black
                uppercase
                italic
                px-1
                shrink-0
                ${themeClasses.label}
                ${labelClassName}
              `}
            >
              {label}
            </label>

            {renderHint(labelHint, labelHintActions, { className: "ml-0" })}
          </span>
        ) : (
          <label
            style={
              isLeftLabel
                ? { width: labelWidth }
                : undefined
            }
            className={`
              text-xs
              font-black
              uppercase
              italic
              px-1
              shrink-0
              ${themeClasses.label}
              ${labelClassName}
            `}
          >
            {label}
          </label>
        )
      )}

      <div
        className={
          isLeftLabel
            ? "flex-1 min-w-0"
            : ""
        }
      >
        {field}
      </div>
    </div>
  );
}

export const Field = React.memo(FieldBase);
