import React from "react";

export const ActionButton = React.memo(function ActionButton({
  children,
  icon: Icon,

  loading = false,
  disabled = false,
  compact = false,
  iconOnly = false,

  className = "",
  iconClassName = "",
  title,

  onClick,
  onDisabledClick,
}) {
  const isDisabled = disabled || loading;
  const disabledClickable = isDisabled && typeof onDisabledClick === "function";

  return (
    <button
      type="button"
      disabled={isDisabled && !disabledClickable}
      aria-disabled={isDisabled}
      onClick={disabledClickable ? onDisabledClick : onClick}
      title={title}
      aria-label={title}
      className={`
        relative
        flex
        items-center
        justify-center
        overflow-hidden
        ${compact ? "h-11" : "h-14"}
        rounded-2xl
        font-black
        text-lg
        uppercase
        tracking-wider
        italic
        duration-300
        shadow-xl
        group
        text-white

        ${iconOnly ? "w-11 px-0" : compact ? "px-4" : "px-10"}

        ${
          isDisabled
            ? "opacity-40 cursor-not-allowed grayscale"
            : "active:scale-95"
        }

        ${className}
      `}
    >
      {!isDisabled && (
        <span className="pointer-events-none absolute inset-0 -translate-x-full skew-x-12 bg-gradient-to-r from-transparent via-white/25 to-transparent opacity-0 transition-all duration-700 ease-out group-hover:translate-x-full group-hover:opacity-100" />
      )}

      {/* Центрирующий контейнер по обеим осям */}
      <div
        className={`flex items-center justify-center ${iconOnly ? "gap-0" : "gap-4"}`}
      >
        {loading ? (
          <>
            <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin shrink-0" />

            {!iconOnly && <span>{children}</span>}
          </>
        ) : (
          <>
            {Icon && (
              <div className="flex items-center justify-center w-5 shrink-0">
                <Icon size={20} className={`shrink-0 ${iconClassName}`} />
              </div>
            )}

            {!iconOnly && <span>{children}</span>}
          </>
        )}
      </div>
    </button>
  );
});