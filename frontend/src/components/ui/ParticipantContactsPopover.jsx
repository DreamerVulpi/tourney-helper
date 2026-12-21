import React, { useEffect, useMemo, useRef } from "react";
import { createPortal } from "react-dom";
import PlatformChip from "./PlatformChip.jsx";
import { CopyButton } from "./CopyButton.jsx";

const MESSENGER_PLATFORMS = new Set(["discord", "telegram"]);
const CONNECTION_PLATFORMS = new Set(["email", "phone"]);
const TOURNAMENT_PLATFORMS = new Set(["startgg", "challonge"]);

const normalizePlatform = (value) =>
  String(value ?? "")
    .trim()
    .toLowerCase()
    .replace(/[.\s_-]/g, "");

const ParticipantContactsPopover = ({
  anchorRect,
  accounts = [],
  group = "messenger",
  onClose,
  theme = "dark",
  themeClasses,
  locale,
  showPlatformId = false,
}) => {
  const popoverRef = useRef(null);
  const isDark = theme === "dark";

  const filteredAccounts = useMemo(
    () =>
      accounts.filter((account) => {
        const normalized = normalizePlatform(account.platform_name);
        const isMessenger = MESSENGER_PLATFORMS.has(normalized);
        const isConnection = CONNECTION_PLATFORMS.has(normalized);
        if (group === "messenger") return isMessenger;
        if (group === "connection") return isConnection;
        return TOURNAMENT_PLATFORMS.has(normalized);
      }),
    [accounts, group],
  );

  useEffect(() => {
    const handlePointerDown = (event) => {
      if (popoverRef.current?.contains(event.target)) return;
      onClose?.();
    };
    const handleKeyDown = (event) => {
      if (event.key === "Escape") onClose?.();
    };

    window.addEventListener("mousedown", handlePointerDown);
    window.addEventListener("keydown", handleKeyDown);
    return () => {
      window.removeEventListener("mousedown", handlePointerDown);
      window.removeEventListener("keydown", handleKeyDown);
    };
  }, [onClose]);

  if (!anchorRect) return null;

  const width = 288;
  const left = Math.max(
    8,
    Math.min(anchorRect.left, window.innerWidth - width - 8),
  );
  const top = Math.max(
    8,
    Math.min(anchorRect.bottom + 6, window.innerHeight - 260),
  );
  const surface = isDark
    ? "border-slate-700 bg-slate-900 text-slate-100 shadow-2xl"
    : "border-slate-200 bg-white text-slate-800 shadow-2xl";
  const emptyText = locale?.Table?.NoData ?? "No data available";

  return createPortal(
    <div
      ref={popoverRef}
      className={`fixed z-[9999] w-72 overflow-hidden rounded-xl border ${surface}`}
      style={{ left, top }}
      onClick={(event) => event.stopPropagation()}
    >
      <div
        className={`border-b px-3 py-2 text-[10px] font-black uppercase tracking-wide ${
          isDark
            ? "border-slate-700 text-slate-400"
            : "border-slate-200 text-slate-500"
        }`}
      >
        {group === "messenger"
          ? locale?.AddModalWindow?.ContactOfMessengerLabel ?? "Messenger"
          : group === "connection"
            ? locale?.Table?.Connection ?? "Connection"
            : locale?.AddModalWindow?.DataOfTourneyPlatformLabel ??
              "Tournament"}
      </div>

      <div className="max-h-64 overflow-y-auto p-2">
        {filteredAccounts.length === 0 ? (
          <div className="px-2 py-3 text-xs text-slate-500">{emptyText}</div>
        ) : (
          <div className="space-y-1">
            {filteredAccounts.map((account, index) => {
              const value =
                account.platform_login || account.contact_data || "";
              return (
                <div
                  key={`${account.platform_name}-${account.platform_id}-${index}`}
                  className={`flex items-center gap-2 rounded-lg px-2 py-1.5 ${
                    isDark ? "hover:bg-slate-800" : "hover:bg-slate-50"
                  }`}
                >
                  <PlatformChip
                    platform={account.platform_name}
                    kind={
                      group === "tournament" ? "tournament" : "delivery"
                    }
                  />
                  <div className="min-w-0 flex-1 space-y-0.5">
                    <div className="flex items-center gap-1">
                      <span
                        className={`min-w-0 flex-1 truncate text-xs ${
                          isDark ? "text-slate-300" : "text-slate-600"
                        }`}
                        title={value}
                      >
                        {value || "—"}
                      </span>
                      {value ? (
                        <CopyButton
                          text={value}
                          themeClasses={themeClasses}
                          paddingClass="p-1"
                          iconSize={11}
                        />
                      ) : null}
                    </div>
                    {showPlatformId && account.platform_id ? (
                      <div className="flex items-center gap-1">
                        <span
                          className={`min-w-0 flex-1 truncate font-mono text-[10px] ${
                            isDark ? "text-slate-500" : "text-slate-400"
                          }`}
                          title={account.platform_id}
                        >
                          {account.platform_id}
                        </span>
                        <CopyButton
                          text={account.platform_id}
                          themeClasses={themeClasses}
                          paddingClass="p-1"
                          iconSize={11}
                        />
                      </div>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>,
    document.body,
  );
};

export default ParticipantContactsPopover;
