export const HOTKEY_DEFAULTS = {
  sidePanelToggle: "Ctrl+B",
  pageStart: "F8",
  pagePause: "F7",
  pageStop: "F9",
  nextMode: "F10",
  nextPlayerFilter: "F6",
  nextGame: "Ctrl+G",
  scaleUp: "Ctrl+Up",
  scaleDown: "Ctrl+Down",
  toggleTheme: "Ctrl+T",
  nextLanguage: "Ctrl+Shift+L",
  toggleLogsWindow: "Ctrl+L",
  cycleTournamentClient: "Ctrl+Shift+1",
  cycleDeliveryClient: "Ctrl+Shift+2",
  clearTournamentClient: "Ctrl+Shift+3",
  clearDeliveryClient: "Ctrl+Shift+4",
  openHelp: "F1",
  widgetNextTheme: "Ctrl+Shift+T",
  widgetNextSlot: "Ctrl+Shift+S",
  notificationNextSlot: "Ctrl+Shift+N",
  pageNotifications: "Ctrl+1",
  pageDatabase: "Ctrl+2",
  pageWidgetBracket: "Ctrl+3",
  pageWidgetScoreboard: "Ctrl+4",
  pageWidgetElectronicQueue: "Ctrl+5",
  pageIntegrations: "Ctrl+6",
  pageProfiles: "Ctrl+7",
  pageSettings: "Ctrl+8",
  notificationsDebugMode: "Ctrl+Alt+D",
  bracketClearBackground: "Ctrl+Shift+B",
  bracketHideStages: "Ctrl+Shift+H",
  bracketAutoRefresh: "Ctrl+Shift+R",
  p1ScoreUp: "Alt+1",
  p1ScoreDown: "Alt+2",
  p2ScoreUp: "Alt+3",
  p2ScoreDown: "Alt+4",
  p1AddPlayerFromDb: "Ctrl+Alt+1",
  p2AddPlayerFromDb: "Ctrl+Alt+2",
  p1ShowReset: "Alt+Q",
  p1ShowFlag: "Alt+W",
  p1ShowLogo: "Alt+E",
  p2ShowReset: "Alt+A",
  p2ShowFlag: "Alt+S",
  p2ShowLogo: "Alt+D",
  switchSides: "Alt+X",
  resetScores: "Alt+Z",
  toggleFormatVisibility: "Alt+F",
  toggleScoreboardVisibility: "Alt+H",
  gapUp: "Alt+]",
  gapDown: "Alt+[",
  widthUp: "Alt+=",
  widthDown: "Alt+-",
  queueToggleSound: "Alt+M",
  queueSummarize: "Alt+T",
  lobbyFillCells: "Ctrl",
};

export const REPEATABLE_HOTKEY_ACTIONS = new Set(["scaleUp", "scaleDown"]);

const MODIFIER_ORDER = ["Ctrl", "Alt", "Shift", "Meta"];

const SPECIAL_KEYS = {
  Control: "Ctrl",
  Escape: "Esc",
  " ": "Space",
  Spacebar: "Space",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  Delete: "Del",
};

const CODE_KEYS = {
  ControlLeft: "Ctrl",
  ControlRight: "Ctrl",
  ShiftLeft: "Shift",
  ShiftRight: "Shift",
  AltLeft: "Alt",
  AltRight: "Alt",
  MetaLeft: "Meta",
  MetaRight: "Meta",
  Escape: "Esc",
  Enter: "Enter",
  NumpadEnter: "Enter",
  Space: "Space",
  Tab: "Tab",
  Backspace: "Backspace",
  Delete: "Del",
  Insert: "Ins",
  Home: "Home",
  End: "End",
  PageUp: "PgUp",
  PageDown: "PgDn",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  Semicolon: ";",
  Equal: "=",
  Comma: ",",
  Minus: "-",
  Period: ".",
  Slash: "/",
  Backquote: "`",
  BracketLeft: "[",
  Backslash: "\\",
  BracketRight: "]",
  Quote: "'",
};

export function resolveHotkeys(stored) {
  const result = { ...HOTKEY_DEFAULTS };

  Object.keys(HOTKEY_DEFAULTS).forEach((actionId) => {
    const value = stored?.[actionId];
    if (typeof value === "string" && value.trim()) {
      result[actionId] = value;
    }
  });

  return result;
}

export function normalizeKeyName(key) {
  if (!key) return "";
  if (SPECIAL_KEYS[key]) return SPECIAL_KEYS[key];
  if (key.length === 1) return key.toUpperCase();
  return key;
}

function keyFromCode(code) {
  if (!code) return "";
  if (/^Key[A-Z]$/.test(code)) return code.slice(3);
  if (/^Digit[0-9]$/.test(code)) return code.slice(5);
  if (/^Numpad[0-9]$/.test(code)) return `Num${code.slice(6)}`;
  if (/^F([1-9]|1[0-9]|2[0-4])$/.test(code)) return code;
  return CODE_KEYS[code] || "";
}

export function comboFromEvent(event, allowModifierOnly = false) {
  const key = keyFromCode(event.code) || normalizeKeyName(event.key);
  if (!key) return "";

  if (MODIFIER_ORDER.includes(key)) {
    if (!allowModifierOnly) return "";
    if (key === "Shift") return "Shift";
    if (key === "Ctrl") return "Ctrl";
    if (key === "Alt") return "Alt";
    if (key === "Meta") return "Meta";
    return "";
  }

  const modifiers = [];
  if (event.ctrlKey) modifiers.push("Ctrl");
  if (event.altKey) modifiers.push("Alt");
  if (event.shiftKey) modifiers.push("Shift");
  if (event.metaKey) modifiers.push("Meta");

  return [...modifiers, key].join("+");
}

export function normalizeHotkey(value) {
  if (!value) return "";

  const parts = String(value)
    .split("+")
    .map((part) => part.trim())
    .filter(Boolean);
  if (parts.length === 0) return "";

  const modifiers = new Set();
  let key = "";

  for (const part of parts) {
    const lower = part.toLowerCase();

    if (lower === "ctrl" || lower === "control") {
      modifiers.add("Ctrl");
      continue;
    }
    if (lower === "alt" || lower === "option") {
      modifiers.add("Alt");
      continue;
    }
    if (lower === "shift") {
      modifiers.add("Shift");
      continue;
    }
    if (
      lower === "meta" ||
      lower === "cmd" ||
      lower === "command" ||
      lower === "win"
    ) {
      modifiers.add("Meta");
      continue;
    }

    key = normalizeKeyName(part);
  }

  return [
    ...MODIFIER_ORDER.filter((modifier) => modifiers.has(modifier)),
    key,
  ]
    .filter(Boolean)
    .join("+");
}
