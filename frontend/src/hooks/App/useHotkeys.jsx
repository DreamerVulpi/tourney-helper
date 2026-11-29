import { useEffect, useRef } from "react";
import { useAppStore } from "../../store/useAppStore";
import {
  REPEATABLE_HOTKEY_ACTIONS,
  comboFromEvent,
  normalizeHotkey,
  resolveHotkeys,
} from "../../utils/hotkeys";

const handlers = new Map();

const isTypingTarget = (target) => {
  if (!(target instanceof HTMLElement)) return false;

  return (
    target.isContentEditable ||
    target.tagName === "INPUT" ||
    target.tagName === "TEXTAREA" ||
    target.tagName === "SELECT"
  );
};

export function useHotkeyAction(actionId, handler, enabled = true) {
  const handlerRef = useRef(handler);
  handlerRef.current = handler;

  useEffect(() => {
    if (!enabled) return;

    const listener = (event) => handlerRef.current?.(event);
    handlers.set(actionId, listener);

    return () => {
      if (handlers.get(actionId) === listener) {
        handlers.delete(actionId);
      }
    };
  }, [actionId, enabled]);
}

export function useHotkeysEngine() {
  const storedHotkeys = useAppStore(
    (s) => s.settings?.Hotkeys ?? s.settings?.hotkeys,
  );
  const disabled = useAppStore(
    (s) => s.settings?.DisableHotkeys ?? s.settings?.disableHotkeys ?? false,
  );

  useEffect(() => {
    if (disabled) return;

    const bindings = resolveHotkeys(storedHotkeys);

    const handleKeyDown = (event) => {
      if (isTypingTarget(event.target)) return;

      const combo = comboFromEvent(event);
      if (!combo) return;

      for (const [actionId, binding] of Object.entries(bindings)) {
        if (!binding || normalizeHotkey(binding) !== combo) continue;

        const handler = handlers.get(actionId);
        if (!handler) continue;

        if (event.repeat && !REPEATABLE_HOTKEY_ACTIONS.has(actionId)) {
          return;
        }

        event.preventDefault();
        event.stopPropagation();
        handler(event);
        break;
      }
    };

    window.addEventListener("keydown", handleKeyDown, true);
    return () => window.removeEventListener("keydown", handleKeyDown, true);
  }, [storedHotkeys, disabled]);
}
