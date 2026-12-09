import { useCallback, useEffect, useRef, useState } from "react";
import { Eye, X } from "lucide-react";
import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime.js";
import { LOG_SOURCE_ICONS } from "../utils/logSources.js";

const MAX_TOASTS = 3;
const LIFETIME = 6000;
const EXIT_MS = 300;
const MAX_MESSAGE = 30;

const LEVEL_CLASSES = {
  info: "bg-blue-600/95 text-white border-blue-400/40",
  warning: "bg-amber-500/95 text-white border-amber-300/40",
  error: "bg-red-600/95 text-white border-red-400/40",
  success: "bg-green-600/95 text-white border-green-400/40",
};

function truncateMessage(msg) {
  const text = String(msg ?? "");
  return text.length > MAX_MESSAGE ? `${text.slice(0, MAX_MESSAGE)}…` : text;
}

function toastTime(time) {
  const parts = String(time ?? "").split(" ");
  return parts[parts.length - 1] || "";
}

function ToastRow({ toast, locale, onExpand, onDismiss }) {
  const Icon = LOG_SOURCE_ICONS[toast.source];
  const color = LEVEL_CLASSES[toast.type] || LEVEL_CLASSES.info;
  const animation = toast.leaving ? "toast-out" : "toast-in";

  return (
    <div
      className={`pointer-events-auto ${animation} ${color} flex items-start gap-2 rounded-lg border px-3 py-2 shadow-lg backdrop-blur-sm`}
    >
      {Icon && <Icon size={14} className="mt-0.5 shrink-0" />}
      <div className="min-w-0 flex-1 font-mono text-[11px] leading-snug">
        <div className="flex items-start gap-2">
          <span className="shrink-0 opacity-80">[{toastTime(toast.time)}]</span>
          <span className={toast.expanded ? "break-words whitespace-pre-wrap" : "truncate"}>
            {toast.expanded ? toast.msg : truncateMessage(toast.msg)}
          </span>
        </div>
      </div>
      {toast.expanded ? (
        <button
          type="button"
          onClick={() => onDismiss(toast.id)}
          className="shrink-0 rounded p-0.5 opacity-80 transition-opacity hover:opacity-100"
          aria-label="Close"
        >
          <X size={14} />
        </button>
      ) : (
        <button
          type="button"
          onClick={() => onExpand(toast.id)}
          className="shrink-0 rounded p-0.5 opacity-80 transition-opacity hover:opacity-100"
          title={locale?.ViewFullMessage}
          aria-label={locale?.ViewFullMessage}
        >
          <Eye size={14} />
        </button>
      )}
    </div>
  );
}

export default function LogToasts({ enabled, locale }) {
  const [toasts, setToasts] = useState([]);
  const toastsRef = useRef([]);
  const timers = useRef(new Map());
  const seq = useRef(0);
  const enabledRef = useRef(enabled);

  useEffect(() => {
    enabledRef.current = enabled;
  }, [enabled]);

  const commit = useCallback((next) => {
    toastsRef.current = next;
    setToasts(next);
  }, []);

  const clearTimer = useCallback((id) => {
    const timer = timers.current.get(id);
    if (timer) {
      clearTimeout(timer);
      timers.current.delete(id);
    }
  }, []);

  const remove = useCallback(
    (id) => {
      clearTimer(id);
      commit(toastsRef.current.filter((toast) => toast.id !== id));
    },
    [clearTimer, commit],
  );

  const beginLeave = useCallback(
    (id) => {
      clearTimer(id);
      commit(
        toastsRef.current.map((toast) =>
          toast.id === id ? { ...toast, leaving: true } : toast,
        ),
      );
      setTimeout(() => remove(id), EXIT_MS);
    },
    [clearTimer, commit, remove],
  );

  const schedule = useCallback(
    (id) => {
      clearTimer(id);
      const timer = setTimeout(() => beginLeave(id), LIFETIME);
      timers.current.set(id, timer);
    },
    [clearTimer, beginLeave],
  );

  const push = useCallback(
    (entry) => {
      if (!enabledRef.current || !entry) return;

      const type = String(entry.Type ?? entry.type ?? "").toLowerCase();
      if (!type || type === "debug") return;

      const active = toastsRef.current.filter((toast) => !toast.leaving);
      if (active.length >= MAX_TOASTS) {
        beginLeave(active[0].id);
      }

      const id = ++seq.current;
      commit([
        ...toastsRef.current,
        {
          id,
          type,
          source: entry.Source ?? entry.source ?? "",
          time: entry.Time ?? entry.time ?? "",
          msg: entry.Msg ?? entry.msg ?? "",
          expanded: false,
          leaving: false,
        },
      ]);
      schedule(id);
    },
    [beginLeave, commit, schedule],
  );

  const expand = useCallback(
    (id) => {
      clearTimer(id);
      commit(
        toastsRef.current.map((toast) =>
          toast.id === id ? { ...toast, expanded: true } : toast,
        ),
      );
    },
    [clearTimer, commit],
  );

  useEffect(() => {
    EventsOn("log:new", push);
    return () => EventsOff("log:new");
  }, [push]);

  useEffect(() => {
    if (enabled) return;
    timers.current.forEach((timer) => clearTimeout(timer));
    timers.current.clear();
    commit([]);
  }, [enabled, commit]);

  useEffect(
    () => () => {
      timers.current.forEach((timer) => clearTimeout(timer));
      timers.current.clear();
    },
    [],
  );

  if (!enabled || toasts.length === 0) return null;

  return (
    <div className="pointer-events-none fixed bottom-32 right-4 z-[80] flex w-[min(24rem,90vw)] flex-col gap-2">
      {toasts.map((toast) => (
        <ToastRow
          key={toast.id}
          toast={toast}
          locale={locale}
          onExpand={expand}
          onDismiss={beginLeave}
        />
      ))}
    </div>
  );
}
