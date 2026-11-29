import { useAppStore } from "../../store/useAppStore";
import { normalizeHotkey, resolveHotkeys } from "../../utils/hotkeys";
import { HelpHint } from "./HelpHint.jsx";

const HOTKEY_LABELS = {
  en: "Hotkey",
  ru: "Горячая клавиша",
};

export function HotkeyHint({
  actionId,
  actionIds,
  hint,
  title,
  text,
  media,
  ...props
}) {
  const storedHotkeys = useAppStore(
    (s) => s.settings?.Hotkeys ?? s.settings?.hotkeys,
  );
  const lang = useAppStore((s) => s.lang);

  const hotkeys = resolveHotkeys(storedHotkeys || {});
  const ids = actionIds ?? (actionId ? [actionId] : []);
  const bindings = ids
    .map((id) => normalizeHotkey(hotkeys[id]))
    .filter(Boolean);

  const language = String(lang || "").toLowerCase() === "ru" ? "ru" : "en";
  const hotkeyLine = bindings.length
    ? `${HOTKEY_LABELS[language]}: ${bindings.join(" / ")}`
    : "";

  const source = hint ?? {};
  const resolvedTitle = title ?? source.Title ?? source.Question ?? "";
  const resolvedText = text ?? source.Text ?? source.Answer ?? "";
  const mergedText = [resolvedText, hotkeyLine].filter(Boolean).join("\n\n");

  return (
    <HelpHint
      hint={{ ...source, Title: resolvedTitle, Text: mergedText }}
      media={media ?? source.Media}
      {...props}
    />
  );
}

export default HotkeyHint;
