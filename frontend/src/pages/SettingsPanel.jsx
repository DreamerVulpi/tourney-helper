import { useCallback, useEffect, useState } from "react";
import {
  FileUp,
  FolderOpen,
  ImagePlus,
  KeyRound,
  Keyboard,
  KeyboardOff,
  Languages,
  Lock,
  Move,
  Palette,
  Pencil,
  Crop,
  RefreshCw,
  RotateCcw,
  ScrollText,
  Search,
  ShieldCheck,
  Send,
  Database,
  GitFork,
  Swords,
  ListOrdered,
  Tag,
  Trash2,
} from "lucide-react";

import PanelTemplate from "../components/layout/PanelTemplate";
import { Field } from "../components/ui/Field.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import { CompactStepper } from "../components/ui/CompactStepper.jsx";
import { ColorPicker } from "../components/ui/ColorPicker.jsx";
import { EmptyState } from "../components/ui/EmptyState.jsx";
import AddPlankModal from "../components/modals/AddPlankModal.jsx";
import ImageCropModal from "../components/modals/ImageCropModal.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import PromptModal from "../components/modals/PromptModal.jsx";
import PanelPasswordsModal from "../components/modals/PanelPasswordsModal.jsx";
import NothingToExportModal from "../components/modals/NothingToExportModal.jsx";
import { ValidationModal } from "../components/ValidationModal.jsx";
import { createLoadLogs } from "../hooks/App/useLogs.jsx";
import { LOG_SOURCE } from "../utils/logSources.js";
import { useGetListPlanks } from "../hooks/WidgetScoreboardPanel/useGetListPlanks.jsx";
import { useAppStore } from "../store/useAppStore";
import { useThemeClasses } from "../hooks/App/useThemeClasses";
import { getThemeClasses } from "../utils/themeClasses";
import {
  HOTKEY_DEFAULTS,
  comboFromEvent,
  normalizeHotkey,
  resolveHotkeys,
} from "../utils/hotkeys";
import {
  OpenLogsFolder,
  ExportCurrentLog,
  ExportSourceLog,
  HasSourceLogs,
  GetVersion,
  GetPanelSecurityStatuses,
  SetPanelPasswordEnabled,
  RegeneratePanelPassword,
  DeletePlank,
  GetPlankCropSource,
  RenamePlank,
  SavePlankImage,
} from "../../wailsjs/go/application/App.js";
import {
  DEFAULT_FORMAT_OFFSET,
  FORMAT_OFFSET_STEP,
  MAX_FORMAT_OFFSET,
  MIN_FORMAT_OFFSET,
  normalizeFormatOffset,
} from "../utils/formatOffset.js";

const MIN_SCALE = 0.8;
const MAX_SCALE = 1.4;
const SCALE_STEP = 0.05;

const PLATE_CROP_SIZES = {
  titlePlateImage: { width: 480, height: 64 },
  formatPlateImage: { width: 160, height: 32 },
};

const plateCropSize = (target, scoreboard) => {
  if (target === "plateBackdropImage") {
    const sideWidth = Number(scoreboard?.sideWidth) || 460;
    const sideGap = Number(scoreboard?.sideGap) || 480;
    return {
      width: Math.max(1, Math.round(sideWidth * 2 + sideGap)),
      height: 64,
    };
  }
  return PLATE_CROP_SIZES[target] ?? PLATE_CROP_SIZES.titlePlateImage;
};

const normalizeScale = (value) => {
  const numeric = Number(value);
  if (!Number.isFinite(numeric) || numeric <= 0) return 1;
  return Math.min(MAX_SCALE, Math.max(MIN_SCALE, numeric));
};

const normalizeSearchText = (value) =>
  String(value ?? "")
    .toLowerCase()
    .replace(/[«»"'„“”‘’`]/g, "")
    .replace(/\s+/g, " ")
    .trim();

const matches = (text, query) =>
  normalizeSearchText(text).includes(normalizeSearchText(query));

const BUTTON_TONES = {
  blue: "bg-blue-700 hover:bg-blue-600 text-white",
  slate: "bg-slate-700 hover:bg-slate-600 text-white",
  amber: "bg-amber-600 hover:bg-amber-500 text-white",
};

const SettingButton = ({
  icon: Icon,
  label,
  onClick,
  disabled = false,
  busy = false,
  tone = "blue",
}) => (
  <button
    type="button"
    onClick={onClick}
    disabled={disabled || busy}
    className={`flex h-11 items-center justify-center gap-2 rounded-xl px-4
      text-[10px] font-black uppercase italic tracking-wider whitespace-nowrap
      transition-colors disabled:cursor-not-allowed disabled:opacity-40
      ${BUTTON_TONES[tone] || BUTTON_TONES.blue}`}
  >
    {busy ? (
      <span className="h-4 w-4 shrink-0 animate-spin rounded-full border-2 border-white border-t-transparent" />
    ) : (
      Icon && <Icon size={16} className="shrink-0" />
    )}
    <span>{label}</span>
  </button>
);

const LOG_LEVEL_CLASSES = {
  success: "text-green-500",
  error: "text-red-500",
  warning: "text-orange-500",
  debug: "text-amber-500",
};

const InlineLogViewer = ({ logs, locale, themeClasses }) => (
  <div
    className={`h-40 overflow-y-auto custom-scrollbar rounded-xl border p-3 space-y-1 font-mono text-[10px] select-text ${themeClasses.field}`}
  >
    {logs.length === 0 ? (
      <div className="flex h-full items-center justify-center text-slate-500 opacity-40 uppercase italic tracking-[0.2em]">
        {locale.NoLogs}
      </div>
    ) : (
      logs.map((log, index) => (
        <div
          key={index}
          className={`flex gap-3 ${LOG_LEVEL_CLASSES[log.type] || "text-blue-400"}`}
        >
          <span className={themeClasses.logText}>[{log.time.split(" ").pop()}]</span>
          {log.source && (
            <span className="font-bold uppercase opacity-80 text-slate-500">[{log.source}]</span>
          )}
          <span className="font-bold uppercase">[{log.type}]</span>
          <span className={themeClasses.logText}>{log.msg}</span>
        </div>
      ))
    )}
  </div>
);

const HotkeyIconButton = ({
  icon: Icon,
  title,
  onClick,
  disabled = false,
  className = "",
}) => (
  <button
    type="button"
    onClick={onClick}
    disabled={disabled}
    title={title}
    aria-label={title}
    className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border
      transition-colors disabled:cursor-not-allowed disabled:opacity-30 ${className}`}
  >
    <Icon size={15} />
  </button>
);

const HotkeyRow = ({
  actionId,
  label,
  value,
  defaultBinding,
  locale,
  themeClasses,
  validate,
  onChange,
  onReset,
  allowModifierOnly = false,
}) => {
  const [recording, setRecording] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!recording) return;

    const handleKeyDown = (event) => {
      event.preventDefault();
      event.stopPropagation();

      if (event.key === "Escape") {
        setRecording(false);
        setError("");
        return;
      }

      const combo = comboFromEvent(event, allowModifierOnly);
      if (!combo) return;

      const validationError = validate?.(actionId, combo);
      if (validationError) {
        setError(validationError);
        return;
      }

      setError("");
      onChange(actionId, combo);
      setRecording(false);
    };

    window.addEventListener("keydown", handleKeyDown, true);
    return () => window.removeEventListener("keydown", handleKeyDown, true);
  }, [actionId, allowModifierOnly, onChange, recording, validate]);

  const normalizedValue = normalizeHotkey(value);
  const isDefault =
    normalizedValue === normalizeHotkey(defaultBinding);

  const handleEdit = () => {
    setError("");
    setRecording(true);
  };

  const handleReset = () => {
    const validationError = validate?.(actionId, defaultBinding);
    if (validationError) {
      setError(validationError);
      return;
    }

    setError("");
    onReset(actionId);
  };

  return (
    <div className="space-y-1">
      <div className="flex flex-nowrap items-center gap-2">
        <span
          title={label}
          className={`min-w-0 flex-1 truncate whitespace-nowrap text-[10px] font-black uppercase italic ${themeClasses.label}`}
        >
          {label}
        </span>

        <div className="w-[14rem] shrink-0">
          <Field
            value={recording ? locale.HotkeyRecording : normalizedValue}
            icon={Keyboard}
            readOnly
            height="2.75rem"
            inputClassName="pl-10"
            themeClasses={themeClasses}
          />
        </div>

        <HotkeyIconButton
          icon={Pencil}
          title={locale.HotkeyEdit}
          onClick={handleEdit}
          className="border-blue-500/20 bg-blue-600/10 text-blue-500 hover:bg-blue-600 hover:text-white"
        />
        <HotkeyIconButton
          icon={RotateCcw}
          title={locale.HotkeyReset}
          onClick={handleReset}
          disabled={isDefault}
          className="border-amber-500/20 bg-amber-600/10 text-amber-500 hover:bg-amber-600 hover:text-white"
        />
      </div>

      {error && (
        <p className="px-1 text-[9px] font-bold uppercase italic text-red-500">
          {error}
        </p>
      )}
    </div>
  );
};

const SettingsPanel = ({
  locale,
  scoreboardLocale,
  selectWidgetSlot,
  renameWidgetSlot,
  resetWidgetSlot,
  updateConfig,
}) => {
  const theme = useAppStore((s) => s.theme);
  const lang = useAppStore((s) => s.lang);
  const setLang = useAppStore((s) => s.setLang);
  const settings = useAppStore((s) => s.settings);
  const widgets = useAppStore((s) => s.widgets);

  const themeClasses = useThemeClasses(getThemeClasses);

  const [query, setQuery] = useState("");
  const [busyAction, setBusyAction] = useState(null);
  const [emptyExportOpen, setEmptyExportOpen] = useState(false);
  const [logs, setLogs] = useState([]);
  const [version, setVersion] = useState("");
  const [plateImageModal, setPlateImageModal] = useState({
    open: false,
    target: null,
  });
  const [plankEdit, setPlankEdit] = useState({
    open: false,
    name: null,
    dataUrl: "",
    target: null,
  });
  const [plankRename, setPlankRename] = useState({ open: false, name: null });
  const [plankDelete, setPlankDelete] = useState({ open: false, name: null });
  const [slotRename, setSlotRename] = useState({ open: false, index: null });
  const [slotReset, setSlotReset] = useState({ open: false, index: null });
  const [plankPending, setPlankPending] = useState(false);
  const [plankError, setPlankError] = useState("");
  const [panelSecurity, setPanelSecurity] = useState([]);
  const [panelSecurityBusy, setPanelSecurityBusy] = useState(null);
  const [panelPinReveal, setPanelPinReveal] = useState({
    open: false,
    passwords: [],
  });
  const { planks, reload: reloadPlanks } = useGetListPlanks();

  const uiScale = normalizeScale(settings?.UiScale ?? settings?.uiScale ?? 1);
  const checkUpdatesOnStartUp =
    settings?.CheckUpdatesOnStartUp ?? settings?.checkUpdatesOnStartUp ?? false;
  const hideLogsWindow =
    settings?.HideLogsWindow ?? settings?.hideLogsWindow ?? false;
  const disableHotkeys =
    settings?.DisableHotkeys ?? settings?.disableHotkeys ?? false;
  const matchFormatMode =
    settings?.MatchFormatMode ?? settings?.matchFormatMode ?? "all";
  const scoreboard = widgets?.scoreboard;
  const formatOffset = normalizeFormatOffset(
    scoreboard?.formatOffset ?? DEFAULT_FORMAT_OFFSET,
  );
  const titlePlateImage = scoreboard?.titlePlateImage ?? "";
  const formatPlateImage = scoreboard?.formatPlateImage ?? "";
  const plateBackdropImage = scoreboard?.plateBackdropImage ?? "";
  const plateBackdropEnabled = scoreboard?.plateBackdropEnabled !== false;
  const seamlessPlates = scoreboard?.seamlessPlates === true;
  const fontWeight =
    typeof scoreboard?.fontWeight === "number" && scoreboard.fontWeight > 0
      ? scoreboard.fontWeight
      : 700;
  const fontItalic = Boolean(scoreboard?.fontItalic);
  const fontUppercase = scoreboard?.fontUppercase !== false;
  const elementShadow = scoreboard?.elementShadow !== false;
  const textShadow = scoreboard?.textShadow !== false;
  const textStroke = Boolean(scoreboard?.textStroke);
  const textStrokeColor = /^#[0-9a-fA-F]{6}$/.test(
    String(scoreboard?.textStrokeColor || ""),
  )
    ? String(scoreboard.textStrokeColor)
    : "#000000";
  const textStrokeWidth = Math.max(
    1,
    Math.min(8, Number(scoreboard?.textStrokeWidth) || 1),
  );
  const titleOffsetY = Number.isFinite(Number(scoreboard?.titleOffsetY))
    ? Number(scoreboard.titleOffsetY)
    : 0;
  const sideOffsetY = Number.isFinite(Number(scoreboard?.sideOffsetY))
    ? Number(scoreboard.sideOffsetY)
    : 0;
  const showAnimation = scoreboard?.showAnimation || "default";
  const hideAnimation = scoreboard?.hideAnimation || "default";
  const scoreAnimation = scoreboard?.scoreAnimation || "slide";
  const showAnimationDuration =
    typeof scoreboard?.showAnimationDuration === "number" &&
    scoreboard.showAnimationDuration > 0
      ? scoreboard.showAnimationDuration
      : 500;
  const hideAnimationDuration =
    typeof scoreboard?.hideAnimationDuration === "number" &&
    scoreboard.hideAnimationDuration > 0
      ? scoreboard.hideAnimationDuration
      : 500;
  const scoreAnimationDuration =
    typeof scoreboard?.scoreAnimationDuration === "number" &&
    scoreboard.scoreAnimationDuration > 0
      ? scoreboard.scoreAnimationDuration
      : 220;
  const scoreAnimationOptions = [
    { value: "none", label: locale.ScoreAnimNone },
    { value: "slide", label: locale.ScoreAnimSlide },
    { value: "pop", label: locale.ScoreAnimPop },
    { value: "fade", label: locale.ScoreAnimFade },
    { value: "flip", label: locale.ScoreAnimFlip },
  ];
  const animationOptions = [
    { value: "default", label: locale.AnimDefault },
    { value: "fade", label: locale.AnimFade },
    { value: "slide-bottom", label: locale.AnimSlideBottom },
    { value: "slide-left", label: locale.AnimSlideLeft },
    { value: "slide-right", label: locale.AnimSlideRight },
    { value: "zoom", label: locale.AnimZoom },
    { value: "flip", label: locale.AnimFlip },
    { value: "blur", label: locale.AnimBlur },
    { value: "wipe", label: locale.AnimWipe },
    { value: "pop", label: locale.AnimPop },
  ];
  const fontWeightOptions = [
    { value: "100", label: `${locale.FontWeightThin} 100` },
    { value: "200", label: `${locale.FontWeightExtraLight} 200` },
    { value: "300", label: `${locale.FontWeightLight} 300` },
    { value: "400", label: `${locale.FontWeightRegular} 400` },
    { value: "500", label: `${locale.FontWeightMedium} 500` },
    { value: "600", label: `${locale.FontWeightSemiBold} 600` },
    { value: "700", label: `${locale.FontWeightBold} 700` },
    { value: "800", label: `${locale.FontWeightExtraBold} 800` },
    { value: "900", label: `${locale.FontWeightBlack} 900` },
  ];
  const activeScoreboardSlot = widgets?.activeScoreboardSlot ?? 0;
  const scoreboardSlotNames = widgets?.scoreboardSlotNames ?? [];
  const slotDisplayName = (index) => {
    const stored = String(scoreboardSlotNames[index] ?? "").trim();
    const fallback = `Slot ${index + 1}`;
    if (!stored || stored === fallback) {
      return `${scoreboardLocale?.SlotLabel ?? "Slot"} ${index + 1}`;
    }
    return stored;
  };
  const scoreboardSlotItems = Array.from({ length: 5 }, (_, index) => ({
    value: String(index),
    label: slotDisplayName(index),
  }));
  const rawBracketWidgetLanguage =
    settings?.BracketWidgetLanguage ?? settings?.bracketWidgetLanguage ?? "";
  const bracketWidgetLanguage = ["EN", "RU"].includes(
    String(rawBracketWidgetLanguage).toUpperCase(),
  )
    ? String(rawBracketWidgetLanguage).toUpperCase()
    : "";
  const ignoredVersion = settings?.IgnoredVersion ?? settings?.ignoredVersion ?? "";
  const storedHotkeys = settings?.Hotkeys ?? settings?.hotkeys ?? {};
  const hotkeys = resolveHotkeys(storedHotkeys);

  const loadLogs = useCallback(createLoadLogs(setLogs), []);

  useEffect(() => {
    GetVersion()
      .then(setVersion)
      .catch((err) => {
        console.error("[settings] version load failed:", err);
      });
  }, []);

  useEffect(() => {
    if (!hideLogsWindow) return;

    loadLogs();
    const interval = setInterval(loadLogs, 1000);

    return () => clearInterval(interval);
  }, [hideLogsWindow, loadLogs]);

  const loadPanelSecurity = useCallback(async () => {
    try {
      const statuses = await GetPanelSecurityStatuses();
      setPanelSecurity(Array.isArray(statuses) ? statuses : []);
    } catch (err) {
      console.error("[settings] panel security load failed:", err);
    }
  }, []);

  useEffect(() => {
    loadPanelSecurity();
  }, [loadPanelSecurity]);

  const handlePanelSecurityToggle = async (kind, enabled) => {
    setPanelSecurityBusy(kind);
    try {
      await SetPanelPasswordEnabled(kind, enabled);
      await loadPanelSecurity();
    } catch (err) {
      console.error("[settings] panel security toggle failed:", err);
    } finally {
      setPanelSecurityBusy(null);
    }
  };

  const handleRegeneratePanelPin = async (kind) => {
    setPanelSecurityBusy(kind);
    try {
      const pin = await RegeneratePanelPassword(kind);
      if (pin) {
        setPanelPinReveal({ open: true, passwords: [{ kind, pin }] });
      }
      await loadPanelSecurity();
    } catch (err) {
      console.error("[settings] panel PIN regeneration failed:", err);
    } finally {
      setPanelSecurityBusy(null);
    }
  };

  const handleLanguageChange = (value) => {
    setLang(value);
    updateConfig("settings", { Language: value });
  };

  const handleScaleChange = (value) => {
    updateConfig("settings", { UiScale: normalizeScale(value) });
  };

  const handleCheckUpdatesChange = (value) => {
    updateConfig("settings", { CheckUpdatesOnStartUp: value });
  };

  const handleHideLogsWindowChange = (value) => {
    updateConfig("settings", { HideLogsWindow: value });
  };

  const handleDisableHotkeysChange = (value) => {
    updateConfig("settings", { DisableHotkeys: value });
  };

  const handleMatchFormatModeChange = (value) => {
    updateConfig("settings", { MatchFormatMode: value });
  };

  const handleFormatOffsetChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { formatOffset: normalizeFormatOffset(value) },
    });
  };

  const handleSeamlessPlatesChange = (value) => {
    const next = Boolean(value);
    const patch = { seamlessPlates: next };
    if (!next) {
      const currentGap = Number(scoreboard?.sideGap);
      if (Number.isFinite(currentGap) && currentGap < 100) {
        patch.sideGap = 100;
      }
    }
    updateConfig("widgets", { scoreboard: patch });
  };

  const handlePlateBackdropEnabledChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { plateBackdropEnabled: Boolean(value) },
    });
  };

  const handleFontWeightChange = (value) => {
    const numeric = Math.max(100, Math.min(900, Number(value) || 700));
    updateConfig("widgets", {
      scoreboard: { fontWeight: numeric },
    });
  };

  const handleFontItalicChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { fontItalic: Boolean(value) },
    });
  };

  const handleFontUppercaseChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { fontUppercase: Boolean(value) },
    });
  };

  const handleElementShadowChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { elementShadow: Boolean(value) },
    });
  };

  const handleTextShadowChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { textShadow: Boolean(value) },
    });
  };

  const handleTextStrokeChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { textStroke: Boolean(value) },
    });
  };

  const handleTextStrokeColorChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        textStrokeColor: /^#[0-9a-fA-F]{6}$/.test(String(value))
          ? String(value)
          : "#000000",
      },
    });
  };

  const handleTextStrokeWidthChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        textStrokeWidth: Math.max(
          1,
          Math.min(8, Math.round(Number(value) || 1)),
        ),
      },
    });
  };

  const handleTitleOffsetYChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        titleOffsetY: Math.max(-200, Math.min(200, Math.round(Number(value) || 0))),
      },
    });
  };

  const handleSideOffsetYChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        sideOffsetY: Math.max(-200, Math.min(200, Math.round(Number(value) || 0))),
      },
    });
  };

  const handleShowAnimationChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { showAnimation: value || "default" },
    });
  };

  const handleHideAnimationChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { hideAnimation: value || "default" },
    });
  };

  const handleScoreAnimationChange = (value) => {
    updateConfig("widgets", {
      scoreboard: { scoreAnimation: value || "slide" },
    });
  };

  const handleShowAnimationDurationChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        showAnimationDuration: Math.max(
          100,
          Math.min(2000, Math.round(Number(value) || 500)),
        ),
      },
    });
  };

  const handleHideAnimationDurationChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        hideAnimationDuration: Math.max(
          100,
          Math.min(2000, Math.round(Number(value) || 500)),
        ),
      },
    });
  };

  const handleScoreAnimationDurationChange = (value) => {
    updateConfig("widgets", {
      scoreboard: {
        scoreAnimationDuration: Math.max(
          50,
          Math.min(2000, Math.round(Number(value) || 220)),
        ),
      },
    });
  };

  const handleRenameSlot = useCallback(
    (newName) => {
      if (slotRename.index === null) return;
      renameWidgetSlot?.("scoreboard", slotRename.index, newName);
      setSlotRename({ open: false, index: null });
    },
    [slotRename.index, renameWidgetSlot],
  );

  const handleResetSlot = useCallback(() => {
    if (slotReset.index === null) return;
    resetWidgetSlot?.(
      "scoreboard",
      slotReset.index,
      `${scoreboardLocale?.SlotLabel ?? "Slot"} ${slotReset.index + 1}`,
    );
    setSlotReset({ open: false, index: null });
  }, [slotReset.index, resetWidgetSlot, scoreboardLocale?.SlotLabel]);

  const handlePlateImageAdded = async (info) => {
    const target = plateImageModal.target;
    if (!target || !info?.name) return;

    updateConfig("widgets", { scoreboard: { [target]: info.name } });
    await reloadPlanks();
    setPlateImageModal({ open: false, target: null });
  };

  const replacePlankReference = useCallback(
    (oldName, newName) => {
      if (!oldName) return;

      const patch = {};
      if (scoreboard?.titlePlateImage === oldName) {
        patch.titlePlateImage = newName;
      }
      if (scoreboard?.formatPlateImage === oldName) {
        patch.formatPlateImage = newName;
      }
      if (scoreboard?.plateBackdropImage === oldName) {
        patch.plateBackdropImage = newName;
      }
      if (scoreboard?.P1?.plateImage === oldName) {
        patch.P1 = { ...scoreboard.P1, plateImage: newName };
      }
      if (scoreboard?.P2?.plateImage === oldName) {
        patch.P2 = { ...scoreboard.P2, plateImage: newName };
      }

      if (Object.keys(patch).length > 0) {
        updateConfig("widgets", { scoreboard: patch });
      }
    },
    [scoreboard, updateConfig],
  );

  const handleDeletePlank = useCallback(async () => {
    const name = plankDelete.name;
    if (!name) return;

    setPlankPending(true);
    try {
      await DeletePlank(name);
      replacePlankReference(name, "");
      await reloadPlanks();
      setPlankDelete({ open: false, name: null });
    } catch (err) {
      setPlankError(String(err?.message ?? err));
    } finally {
      setPlankPending(false);
    }
  }, [plankDelete.name, reloadPlanks, replacePlankReference]);

  const handleRenamePlank = useCallback(
    async (oldName, newName) => {
      if (!oldName || !newName?.trim()) return;

      setPlankPending(true);
      try {
        const info = await RenamePlank(oldName, newName.trim());
        replacePlankReference(oldName, info.name);
        await reloadPlanks();
        setPlankRename({ open: false, name: null });
      } catch (err) {
        setPlankError(String(err?.message ?? err));
      } finally {
        setPlankPending(false);
      }
    },
    [reloadPlanks, replacePlankReference],
  );

  const handleEditPlankApply = useCallback(
    async (dataUrl) => {
      const oldName = plankEdit.name;
      if (!oldName) return;

      try {
        const info = await SavePlankImage(dataUrl, oldName);
        const finalName = info.name;
        replacePlankReference(oldName, finalName);

        if (finalName !== oldName) {
          try {
            await DeletePlank(oldName);
          } catch (err) {
            console.warn("[plank edit] failed to delete old file:", err);
          }
        }

        await reloadPlanks();
        setPlankEdit({ open: false, name: null, dataUrl: "", target: null });
      } catch (err) {
        setPlankError(String(err?.message ?? err));
      }
    },
    [plankEdit.name, reloadPlanks, replacePlankReference],
  );

  const openPlankEditor = useCallback(async (item, target) => {
    if (!item?.value) return;
    try {
      const dataUrl = await GetPlankCropSource(item.value);
      setPlankEdit({
        open: true,
        name: item.value,
        dataUrl: dataUrl || item.dataUrl || "",
        target,
      });
    } catch (err) {
      setPlankError(String(err?.message ?? err));
      setPlankEdit({
        open: true,
        name: item.value,
        dataUrl: item.dataUrl || "",
        target,
      });
    }
  }, []);

  const renderPlateImageField = (target, label, value) => {
    return (
      <div className="flex min-w-0 flex-col gap-2">
        <Field
          variant="multiselect"
          single
          searchable
          label={label}
          value={value ? [value] : []}
          onChange={(values) =>
            updateConfig("widgets", {
              scoreboard: { [target]: values?.[0] ?? "" },
            })
          }
          items={planks}
          locale={scoreboardLocale}
          themeClasses={themeClasses}
          height="1.9rem"
          placeholder={scoreboardLocale?.PlankPlaceholder}
          maxVisible={5}
          renderItem={(item) => (
            <span className="flex items-center gap-2 min-w-0 flex-1">
              {item.dataUrl && (
                <img
                  src={item.dataUrl}
                  alt=""
                  className="w-7 h-4 object-contain rounded-sm shrink-0"
                />
              )}
              <span className="truncate flex-1 min-w-0">
                {item.label}
              </span>
              <span
                role="button"
                tabIndex={0}
                title={scoreboardLocale?.EditImageTitle}
                onMouseDown={(e) => e.stopPropagation()}
                onClick={(e) => {
                  e.stopPropagation();
                  openPlankEditor(item, target);
                }}
                className="shrink-0 p-1 rounded hover:bg-white/10 cursor-pointer"
              >
                <Crop size={12} />
              </span>
              <span
                role="button"
                tabIndex={0}
                title={scoreboardLocale?.RenamePlankTitle}
                onMouseDown={(e) => e.stopPropagation()}
                onClick={(e) => {
                  e.stopPropagation();
                  setPlankRename({ open: true, name: item.value });
                }}
                className="shrink-0 p-1 rounded hover:bg-white/10 cursor-pointer"
              >
                <Pencil size={12} />
              </span>
              <span
                role="button"
                tabIndex={0}
                title={scoreboardLocale?.DeletePlankTitle}
                onMouseDown={(e) => e.stopPropagation()}
                onClick={(e) => {
                  e.stopPropagation();
                  setPlankDelete({ open: true, name: item.value });
                }}
                className="shrink-0 p-1 rounded text-red-400 hover:bg-red-500/10 cursor-pointer"
              >
                <Trash2 size={12} />
              </span>
            </span>
          )}
        />

        <Field
          variant="button"
          icon={ImagePlus}
          labelButton={scoreboardLocale?.AddPlankButton ?? "Add"}
          height="2.1rem"
          themeClasses={themeClasses}
          onClick={() => setPlateImageModal({ open: true, target })}
        />
      </div>
    );
  };

  const handleBracketWidgetLanguageChange = (value) => {
    updateConfig("settings", {
      BracketWidgetLanguage: value === "EN" || value === "RU" ? value : "",
    });
  };

  const handleHotkeyChange = (actionId, combo) => {
    updateConfig("settings", {
      Hotkeys: { ...hotkeys, [actionId]: combo },
    });
  };

  const handleHotkeyReset = (actionId) => {
    updateConfig("settings", {
      Hotkeys: { ...hotkeys, [actionId]: HOTKEY_DEFAULTS[actionId] },
    });
  };

  const handleResetIgnoredVersion = () => {
    updateConfig("settings", { IgnoredVersion: "" });
  };

  const runAction = async (id, action) => {
    setBusyAction(id);
    try {
      await action();
    } catch (err) {
      console.error(`[settings] ${id} failed:`, err);
    } finally {
      setBusyAction(null);
    }
  };

  const handleOpenLogsFolder = () => {
    runAction("openLogs", () => OpenLogsFolder());
  };

  const handleExportCurrentLog = () => {
    runAction("exportLog", () => ExportCurrentLog());
  };

  const handleExportSourceLog = (source, actionId) => {
    runAction(actionId, async () => {
      const hasLogs = await HasSourceLogs(source);
      if (!hasLogs) {
        setEmptyExportOpen(true);
        return;
      }
      await ExportSourceLog(source);
    });
  };

  const hotkeyGroups = [
    {
      id: "general",
      title: locale.HotkeysGeneralSection,
      actions: [
        { id: "sidePanelToggle", label: locale.HotkeyToggleSidePanel },
        { id: "toggleTheme", label: locale.HotkeyToggleTheme },
        { id: "nextLanguage", label: locale.HotkeyNextLanguage },
        {
          id: "toggleLogsWindow",
          label: locale.HotkeyToggleLogsWindow,
        },
        {
          id: "cycleTournamentClient",
          label: locale.HotkeyCycleTournamentClient,
        },
        {
          id: "cycleDeliveryClient",
          label: locale.HotkeyCycleDeliveryClient,
        },
        {
          id: "clearTournamentClient",
          label: locale.HotkeyClearTournamentClient,
        },
        {
          id: "clearDeliveryClient",
          label: locale.HotkeyClearDeliveryClient,
        },
        { id: "openHelp", label: locale.HotkeyOpenHelp },
        { id: "pageNotifications", label: locale.HotkeyPageNotifications },
        { id: "pageDatabase", label: locale.HotkeyPageDatabase },
        { id: "nextGame", label: locale.HotkeyNextGame },
        { id: "pageWidgetBracket", label: locale.HotkeyPageWidgetBracket },
        { id: "pageWidgetScoreboard", label: locale.HotkeyPageWidgetScoreboard },
        {
          id: "pageWidgetElectronicQueue",
          label: locale.HotkeyPageWidgetElectronicQueue,
        },
        { id: "pageIntegrations", label: locale.HotkeyPageIntegrations },
        { id: "pageProfiles", label: locale.HotkeyPageProfiles },
        { id: "pageSettings", label: locale.HotkeyPageSettings },
      ],
    },
    {
      id: "toolsWidgets",
      title: locale.HotkeysToolsWidgetsSection,
      actions: [
        { id: "pageStart", label: locale.HotkeyPageStart },
        { id: "pagePause", label: locale.HotkeyPagePause },
        { id: "pageStop", label: locale.HotkeyPageStop },
        {
          id: "notificationsDebugMode",
          label: locale.HotkeyDebugModeAction,
        },
        { id: "nextMode", label: locale.HotkeyNextMode },
        { id: "nextPlayerFilter", label: locale.HotkeyNextPlayerFilter },
        { id: "scaleUp", label: locale.HotkeyScaleUp },
        { id: "scaleDown", label: locale.HotkeyScaleDown },
        { id: "widgetNextTheme", label: locale.HotkeyWidgetNextTheme },
        { id: "widgetNextSlot", label: locale.HotkeyWidgetNextSlot },
        {
          id: "notificationNextSlot",
          label: locale.HotkeyNotificationNextSlot,
        },
      ],
    },
    {
      id: "bracketWidget",
      title: locale.HotkeysBracketWidgetSection,
      actions: [
        {
          id: "bracketClearBackground",
          label: locale.HotkeyBracketClearBackground,
        },
        { id: "bracketHideStages", label: locale.HotkeyBracketHideStages },
        { id: "bracketAutoRefresh", label: locale.HotkeyBracketAutoRefresh },
      ],
    },
    {
      id: "scoreboardWidget",
      title: locale.HotkeysScoreboardWidgetSection,
      actions: [
        { id: "switchSides", label: locale.HotkeySwitchSides },
        { id: "resetScores", label: locale.HotkeyResetScores },
        {
          id: "toggleFormatVisibility",
          label: locale.HotkeyFormatVisibility,
        },
        {
          id: "toggleScoreboardVisibility",
          label: locale.HotkeyScoreboardVisibility,
        },
        { id: "gapUp", label: locale.HotkeyGapUp },
        { id: "gapDown", label: locale.HotkeyGapDown },
        { id: "widthUp", label: locale.HotkeyWidthUp },
        { id: "widthDown", label: locale.HotkeyWidthDown },
      ],
      subgroups: [
        {
          id: "p1",
          title: "P1",
          actions: [
            { id: "p1ScoreUp", label: locale.HotkeyP1ScoreUp },
            { id: "p1ScoreDown", label: locale.HotkeyP1ScoreDown },
            {
              id: "p1AddPlayerFromDb",
              label: locale.HotkeyP1AddPlayerFromDb,
            },
            { id: "p1ShowReset", label: locale.HotkeyP1ShowReset },
            { id: "p1ShowFlag", label: locale.HotkeyP1ShowFlag },
            { id: "p1ShowLogo", label: locale.HotkeyP1ShowLogo },
          ],
        },
        {
          id: "p2",
          title: "P2",
          actions: [
            { id: "p2ScoreUp", label: locale.HotkeyP2ScoreUp },
            { id: "p2ScoreDown", label: locale.HotkeyP2ScoreDown },
            {
              id: "p2AddPlayerFromDb",
              label: locale.HotkeyP2AddPlayerFromDb,
            },
            { id: "p2ShowReset", label: locale.HotkeyP2ShowReset },
            { id: "p2ShowFlag", label: locale.HotkeyP2ShowFlag },
            { id: "p2ShowLogo", label: locale.HotkeyP2ShowLogo },
          ],
        },
      ],
    },
    {
      id: "electronicQueueWidget",
      title: locale.HotkeysElectronicQueueSection,
      actions: [
        { id: "queueToggleSound", label: locale.HotkeyQueueSound },
        { id: "queueSummarize", label: locale.HotkeyQueueSummarize },
        { id: "lobbyFillCells", label: locale.HotkeyLobbyFillCells },
      ],
    },
  ];

  const allHotkeyActions = hotkeyGroups.flatMap((group) => [
    ...group.actions,
    ...(group.subgroups ?? []).flatMap((subgroup) => subgroup.actions),
  ]);

  const validateHotkey = (actionId, combo) => {
    const normalized = normalizeHotkey(combo);
    if (!normalized) return "";

    const conflict = allHotkeyActions.find(
      (action) =>
        action.id !== actionId &&
        normalizeHotkey(hotkeys[action.id]) === normalized,
    );

    return conflict
      ? `${locale.HotkeyAlreadyUsed}: ${conflict.label}`
      : "";
  };

  const hotkeyKeywords = hotkeyGroups
    .flatMap((group) => [
      group.title,
      ...group.actions.map((action) => action.label),
      ...(group.subgroups ?? []).flatMap((subgroup) => [
        subgroup.title,
        ...subgroup.actions.map((action) => action.label),
      ]),
    ])
    .join(" ");

  const normalizedQuery = normalizeSearchText(query);
  const showAllHotkeys =
    !normalizedQuery ||
    matches(`${locale.HotkeysTitle} hotkeys keyboard shortcuts`, normalizedQuery);

  const visibleHotkeyGroups = showAllHotkeys
    ? hotkeyGroups
    : hotkeyGroups
        .map((group) => {
          const groupMatches = matches(group.title, normalizedQuery);

          const actions = groupMatches
            ? group.actions
            : group.actions.filter((action) =>
                matches(action.label, normalizedQuery),
              );

          const subgroups = (group.subgroups ?? [])
            .map((subgroup) => {
              const subgroupMatches = matches(
                subgroup.title,
                normalizedQuery,
              );

              return {
                ...subgroup,
                actions: subgroupMatches
                  ? subgroup.actions
                  : subgroup.actions.filter((action) =>
                      matches(action.label, normalizedQuery),
                    ),
              };
            })
            .filter((subgroup) => subgroup.actions.length > 0);

          return { ...group, actions, subgroups };
        })
        .filter(
          (group) =>
            group.actions.length > 0 ||
            (group.subgroups?.length ?? 0) > 0,
        );

  const renderHotkeyRow = (action) => (
    <HotkeyRow
      key={action.id}
      actionId={action.id}
      label={action.label}
      value={hotkeys[action.id]}
      defaultBinding={HOTKEY_DEFAULTS[action.id]}
      locale={locale}
      themeClasses={themeClasses}
      validate={validateHotkey}
      onChange={handleHotkeyChange}
      onReset={handleHotkeyReset}
      allowModifierOnly={action.id === "lobbyFillCells"}
    />
  );

  const sections = [
    {
      id: "appearance",
      title: locale.AppearanceTitle,
      icon: Palette,
      keywords: `appearance interface language scale format mode ${locale.LanguageLabel} ${locale.InterfaceScaleLabel} ${locale.MatchFormatModeLabel}`,
      items: [
        {
          id: "appearanceControls",
          keywords: `language locale scale zoom ${locale.LanguageLabel} ${locale.InterfaceScaleLabel}`,
          node: (
            <div className="flex flex-wrap items-end gap-3">
              <div className="w-full max-w-[8rem]">
                <Field
                  label={locale.LanguageLabel}
                  variant="select"
                  value={lang}
                  icon={Languages}
                  height="2.75rem"
                  selectTextClassName="text-sm"
                  onChange={handleLanguageChange}
                  items={[
                    { label: "EN", value: "EN" },
                    { label: "RU", value: "RU" },
                  ]}
                  themeClasses={themeClasses}
                />
              </div>

              <div className="flex w-[9rem] shrink-0 flex-col items-center gap-1">
                <span
                  className={`text-center text-[10px] font-black uppercase italic px-1 whitespace-nowrap ${themeClasses.label}`}
                >
                  {locale.InterfaceScaleLabel}
                </span>
                <CompactStepper
                  value={uiScale}
                  min={MIN_SCALE}
                  max={MAX_SCALE}
                  step={SCALE_STEP}
                  onChange={handleScaleChange}
                  formatValue={(value) => `${Number(value).toFixed(2)}×`}
                  resetValue={1}
                  resetLabel={locale.HotkeyReset}
                  className="h-11"
                  themeClasses={themeClasses}
                />
              </div>
            </div>
          ),
        },
        {
          id: "matchFormatMode",
          keywords: `match format mode ft bo ${locale.MatchFormatModeLabel} ${locale.FormatModeAll} ${locale.FormatModeFT} ${locale.FormatModeBO}`,
          node: (
            <div className="w-full max-w-[18rem]">
              <ToggleSwitch
                label={locale.MatchFormatModeLabel}
                value={matchFormatMode}
                onChange={handleMatchFormatModeChange}
                options={[
                  { value: "all", label: locale.FormatModeAll },
                  { value: "ft", label: locale.FormatModeFT },
                  { value: "bo", label: locale.FormatModeBO },
                ]}
                color="blue"
                themeClasses={themeClasses}
              />
            </div>
          ),
        },
      ],
    },
    {
      id: "customization",
      title: locale.CustomizationTitle,
      icon: Move,
      keywords: `customization appearance scoreboard format offset px ${locale.FormatOffsetLabel} widget language ${locale.BracketWidgetLanguageLabel} ${locale.ScoreboardWidgetLabel} ${locale.BracketWidgetLabel} ${locale.TitlePlateImageLabel} ${locale.FormatPlateImageLabel} ${locale.SeamlessPlatesLabel} ${locale.PlateBackdropImageLabel} ${locale.PlateBackdropEnabledLabel} ${locale.FontWeightLabel} ${locale.FontItalicLabel} ${locale.FontUppercaseLabel} ${locale.ShowAnimationLabel} ${locale.HideAnimationLabel} ${locale.ScoreAnimationLabel} ${locale.ShowAnimationDurationLabel} ${locale.HideAnimationDurationLabel} ${locale.ScoreAnimationDurationLabel} ${locale.ElementShadowLabel} ${locale.TextShadowLabel} ${locale.TextStrokeLabel} ${locale.TextStrokeColorLabel} ${locale.TextStrokeWidthLabel} ${locale.TitleOffsetLabel} ${locale.SideOffsetLabel}`,
      items: [
        {
          id: "customizationLayout",
          keywords: `widget language locale bracket ${locale.BracketWidgetLanguageLabel} scoreboard format offset px ${locale.FormatOffsetLabel} ${locale.ScoreboardWidgetLabel} ${locale.BracketWidgetLabel} ${locale.TitlePlateImageLabel} ${locale.FormatPlateImageLabel} ${locale.SeamlessPlatesLabel} ${locale.PlateBackdropImageLabel} ${locale.PlateBackdropEnabledLabel} ${locale.FontWeightLabel} ${locale.FontItalicLabel} ${locale.FontUppercaseLabel} ${locale.ShowAnimationLabel} ${locale.HideAnimationLabel} ${locale.ScoreAnimationLabel} ${locale.ShowAnimationDurationLabel} ${locale.HideAnimationDurationLabel} ${locale.ScoreAnimationDurationLabel} ${locale.ElementShadowLabel} ${locale.TextShadowLabel} ${locale.TextStrokeLabel} ${locale.TextStrokeColorLabel} ${locale.TextStrokeWidthLabel} ${locale.TitleOffsetLabel} ${locale.SideOffsetLabel}`,
          node: (
            <div className="flex flex-col gap-4">
              <div
                className={`order-2 w-full space-y-3 rounded-xl border p-3 ${themeClasses.section}`}
              >
                <div className="flex items-center gap-2 border-b border-current/5 pb-1">
                  <span className="text-[10px] font-black uppercase italic tracking-[0.12em]">
                    {locale.BracketWidgetLabel}
                  </span>
                </div>

                <Field
                  label={locale.BracketWidgetLanguageLabel}
                  variant="select"
                  value={bracketWidgetLanguage}
                  icon={Languages}
                  height="2.75rem"
                  selectTextClassName="text-sm"
                  onChange={handleBracketWidgetLanguageChange}
                  items={[
                    { label: "-", value: "" },
                    { label: "EN", value: "EN" },
                    { label: "RU", value: "RU" },
                  ]}
                  themeClasses={themeClasses}
                />
              </div>

              <div
                className={`order-1 w-full space-y-3 rounded-xl border p-3 ${themeClasses.section}`}
              >
                <div className="flex items-center gap-2 border-b border-current/5 pb-1">
                  <span className="text-[10px] font-black uppercase italic tracking-[0.12em]">
                    {locale.ScoreboardWidgetLabel}
                  </span>
                </div>

                <Field
                  variant="multiselect"
                  single
                  label={scoreboardLocale?.SlotLabel ?? "Slot"}
                  value={[String(activeScoreboardSlot)]}
                  onChange={(values) =>
                    selectWidgetSlot?.(
                      "scoreboard",
                      Number(values?.[0] ?? 0),
                    )
                  }
                  items={scoreboardSlotItems}
                  locale={scoreboardLocale}
                  themeClasses={themeClasses}
                  height="1.9rem"
                  maxVisible={5}
                  renderItem={(item) => (
                    <span className="flex items-center gap-2 min-w-0 flex-1">
                      <span className="truncate flex-1 min-w-0">
                        {item.label}
                      </span>
                      <span
                        role="button"
                        tabIndex={0}
                        title={scoreboardLocale?.RenameSlotTitle}
                        onMouseDown={(e) => e.stopPropagation()}
                        onClick={(e) => {
                          e.stopPropagation();
                          setSlotRename({
                            open: true,
                            index: Number(item.value),
                          });
                        }}
                        className="shrink-0 p-1 rounded hover:bg-white/10 cursor-pointer"
                      >
                        <Pencil size={12} />
                      </span>
                      <span
                        role="button"
                        tabIndex={0}
                        title={scoreboardLocale?.ResetSlotTitle}
                        onMouseDown={(e) => e.stopPropagation()}
                        onClick={(e) => {
                          e.stopPropagation();
                          setSlotReset({
                            open: true,
                            index: Number(item.value),
                          });
                        }}
                        className="shrink-0 p-1 rounded text-red-400 hover:bg-red-500/10 cursor-pointer"
                      >
                        <RotateCcw size={12} />
                      </span>
                    </span>
                  )}
                />

                <div className="grid grid-cols-1 items-end gap-3 md:grid-cols-3">
                  <div className="mx-auto flex w-full max-w-[20rem] flex-col items-center gap-1">
                    <span className={`text-center text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}>
                      {locale.TitleOffsetLabel}
                    </span>
                    <CompactStepper
                      value={titleOffsetY}
                      min={-200}
                      max={200}
                      step={1}
                      onChange={handleTitleOffsetYChange}
                      editable
                      suffix="px"
                      valueClassName="w-16"
                      resetValue={0}
                      resetLabel={locale.HotkeyReset}
                      className="h-10"
                      themeClasses={themeClasses}
                    />
                  </div>
                  <div className="mx-auto flex w-full max-w-[20rem] flex-col items-center gap-1">
                    <span className={`text-center text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}>
                      {locale.SideOffsetLabel}
                    </span>
                    <CompactStepper
                      value={sideOffsetY}
                      min={-200}
                      max={200}
                      step={1}
                      onChange={handleSideOffsetYChange}
                      editable
                      suffix="px"
                      valueClassName="w-16"
                      resetValue={0}
                      resetLabel={locale.HotkeyReset}
                      className="h-10"
                      themeClasses={themeClasses}
                    />
                  </div>
                  <div className="mx-auto flex w-full max-w-[20rem] flex-col items-center gap-1">
                    <span
                      className={`text-center text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}
                    >
                      {locale.FormatOffsetLabel}
                    </span>
                    <CompactStepper
                      value={formatOffset}
                      min={MIN_FORMAT_OFFSET}
                      max={MAX_FORMAT_OFFSET}
                      step={FORMAT_OFFSET_STEP}
                      onChange={handleFormatOffsetChange}
                      editable
                      suffix="px"
                      valueClassName="w-16"
                      resetValue={DEFAULT_FORMAT_OFFSET}
                      resetLabel={locale.HotkeyReset}
                      className="h-11"
                      themeClasses={themeClasses}
                    />
                  </div>
                </div>

                <div className="w-full max-w-[20rem]">
                  <ToggleSwitch
                    label={
                      <>
                        {locale.SeamlessPlatesLabel}
                        <HelpHint
                          hint={locale.SeamlessPlatesHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    checked={seamlessPlates}
                    onChange={handleSeamlessPlatesChange}
                    className="h-11"
                    themeClasses={themeClasses}
                  />
                </div>

                <div className="grid grid-cols-1 items-end gap-3 md:grid-cols-2">
                  <ToggleSwitch
                    label={
                      <>
                        {locale.ElementShadowLabel}
                        <HelpHint
                          hint={locale.ElementShadowHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    checked={elementShadow}
                    onChange={handleElementShadowChange}
                    className="h-11"
                    themeClasses={themeClasses}
                  />
                  <Field
                    variant="select"
                    label={locale.FontWeightLabel}
                    value={String(fontWeight)}
                    onChange={handleFontWeightChange}
                    items={fontWeightOptions}
                    themeClasses={themeClasses}
                    height="2.75rem"
                  />
                </div>

                <div className="w-full max-w-[20rem]">
                  <ToggleSwitch
                    label={locale.TextShadowLabel}
                    checked={textShadow}
                    onChange={handleTextShadowChange}
                    className="h-11"
                    themeClasses={themeClasses}
                  />
                </div>

                <div className="grid grid-cols-1 items-end gap-3 md:grid-cols-3">
                  <ToggleSwitch
                    label={locale.TextStrokeLabel}
                    checked={textStroke}
                    onChange={handleTextStrokeChange}
                    className="h-11"
                    themeClasses={themeClasses}
                  />
                  <div className="flex flex-col gap-1">
                    <span className={`text-[10px] font-black uppercase italic ${themeClasses.label}`}>
                      {locale.TextStrokeColorLabel}
                    </span>
                    <ColorPicker
                      value={textStrokeColor}
                      onChange={handleTextStrokeColorChange}
                      themeClasses={themeClasses}
                    />
                  </div>
                  <div className="flex flex-col gap-1">
                    <span className={`text-[10px] font-black uppercase italic ${themeClasses.label}`}>
                      {locale.TextStrokeWidthLabel}
                    </span>
                    <CompactStepper
                      value={textStrokeWidth}
                      min={1}
                      max={8}
                      step={1}
                      onChange={handleTextStrokeWidthChange}
                      editable
                      suffix="px"
                      valueClassName="w-16"
                      resetValue={1}
                      resetLabel={locale.HotkeyReset}
                      className="h-10"
                      themeClasses={themeClasses}
                    />
                  </div>
                </div>

                <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                  <ToggleSwitch
                    label={locale.FontItalicLabel}
                    checked={fontItalic}
                    onChange={handleFontItalicChange}
                    className="h-11"
                    themeClasses={themeClasses}
                  />
                  <ToggleSwitch
                    label={locale.FontUppercaseLabel}
                    checked={fontUppercase}
                    onChange={handleFontUppercaseChange}
                    className="h-11"
                    themeClasses={themeClasses}
                  />
                </div>

                <div className="grid grid-cols-1 items-start gap-3 md:grid-cols-2">
                  <div className="flex flex-col gap-1">
                    <Field
                      variant="select"
                      label={locale.ShowAnimationLabel}
                      value={showAnimation}
                      onChange={handleShowAnimationChange}
                      items={animationOptions}
                      themeClasses={themeClasses}
                      height="2.75rem"
                    />
                    <div className="flex items-center justify-between gap-2">
                      <span className={`text-[10px] font-black uppercase italic ${themeClasses.label}`}>
                        {locale.ShowAnimationDurationLabel}
                      </span>
                      <CompactStepper
                        value={showAnimationDuration}
                        min={100}
                        max={2000}
                        step={50}
                        onChange={handleShowAnimationDurationChange}
                        editable
                        suffix="ms"
                        valueClassName="w-16"
                        resetValue={500}
                        resetLabel={locale.HotkeyReset}
                        className="h-10"
                        themeClasses={themeClasses}
                      />
                    </div>
                  </div>

                  <div className="flex flex-col gap-1">
                    <Field
                      variant="select"
                      label={locale.HideAnimationLabel}
                      value={hideAnimation}
                      onChange={handleHideAnimationChange}
                      items={animationOptions}
                      themeClasses={themeClasses}
                      height="2.75rem"
                    />
                    <div className="flex items-center justify-between gap-2">
                      <span className={`text-[10px] font-black uppercase italic ${themeClasses.label}`}>
                        {locale.HideAnimationDurationLabel}
                      </span>
                      <CompactStepper
                        value={hideAnimationDuration}
                        min={100}
                        max={2000}
                        step={50}
                        onChange={handleHideAnimationDurationChange}
                        editable
                        suffix="ms"
                        valueClassName="w-16"
                        resetValue={500}
                        resetLabel={locale.HotkeyReset}
                        className="h-10"
                        themeClasses={themeClasses}
                      />
                    </div>
                  </div>
                </div>

                <div className="grid grid-cols-1 items-end gap-3 md:grid-cols-2">
                  <Field
                    variant="select"
                    label={locale.ScoreAnimationLabel}
                    value={scoreAnimation}
                    onChange={handleScoreAnimationChange}
                    items={scoreAnimationOptions}
                    themeClasses={themeClasses}
                    height="2.75rem"
                  />
                  <div className="flex flex-col gap-1">
                    <span className={`text-[10px] font-black uppercase italic ${themeClasses.label}`}>
                      {locale.ScoreAnimationDurationLabel}
                    </span>
                    <div className="flex items-center justify-between gap-2">
                      <CompactStepper
                        value={scoreAnimationDuration}
                        min={50}
                        max={2000}
                        step={10}
                        onChange={handleScoreAnimationDurationChange}
                        editable
                        suffix="ms"
                        valueClassName="w-16"
                        resetValue={220}
                        resetLabel={locale.HotkeyReset}
                        className="h-10"
                        themeClasses={themeClasses}
                      />
                    </div>
                  </div>
                </div>

                <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                  {renderPlateImageField(
                    "titlePlateImage",
                    locale.TitlePlateImageLabel,
                    titlePlateImage,
                  )}
                  {renderPlateImageField(
                    "formatPlateImage",
                    locale.FormatPlateImageLabel,
                    formatPlateImage,
                  )}
                </div>

                <div className="flex w-full flex-col gap-2">
                  <div className="w-full max-w-[20rem]">
                    <ToggleSwitch
                      label={locale.PlateBackdropEnabledLabel}
                      checked={plateBackdropEnabled}
                      onChange={handlePlateBackdropEnabledChange}
                      className="h-11"
                      themeClasses={themeClasses}
                    />
                  </div>
                  {renderPlateImageField(
                    "plateBackdropImage",
                    locale.PlateBackdropImageLabel,
                    plateBackdropImage,
                  )}
                </div>
              </div>
            </div>
          ),
        },
      ],
    },
    {
      id: "updates",
      title: locale.UpdatesTitle,
      icon: RefreshCw,
      keywords: "updates version startup ignored",
      items: [
        {
          id: "updatesControls",
          keywords: `check updates startup version ignored skip reset ${locale.CurrentVersionLabel} ${locale.CheckUpdatesOnStartUpLabel} ${locale.IgnoredVersionLabel} ${ignoredVersion}`,
          node: (
            <div className="space-y-3">
              <div className="w-full max-w-[10.5rem]">
                <Field
                  label={locale.CurrentVersionLabel}
                  value={version || "—"}
                  icon={Tag}
                  readOnly
                  width="10.5rem"
                  height="2.75rem"
                  inputClassName="pl-11"
                  themeClasses={themeClasses}
                />
              </div>

              <div className="flex flex-nowrap items-end gap-2">
                <div className="min-w-0 flex-1">
                  <ToggleSwitch
                    className="h-11"
                    label={locale.CheckUpdatesOnStartUpLabel}
                    icon={RefreshCw}
                    checked={checkUpdatesOnStartUp}
                    onChange={handleCheckUpdatesChange}
                    color="blue"
                    themeClasses={themeClasses}
                  />
                </div>
                <div className="shrink-0">
                  <Field
                    label={locale.IgnoredVersionLabel}
                    value={ignoredVersion || locale.IgnoredVersionEmpty}
                    icon={Tag}
                    readOnly
                    width="10.5rem"
                    height="2.75rem"
                    inputClassName="pl-11"
                    themeClasses={themeClasses}
                  />
                </div>
                <HotkeyIconButton
                  icon={RotateCcw}
                  title={locale.ResetIgnoredVersion}
                  onClick={handleResetIgnoredVersion}
                  disabled={!ignoredVersion}
                  className="border-amber-500/20 bg-amber-600/10 text-amber-500 hover:bg-amber-600 hover:text-white"
                />
              </div>
            </div>
          ),
        },
      ],
    },
    {
      id: "security",
      title: locale.PanelSecurityTitle,
      icon: ShieldCheck,
      keywords: `security pin password panels queue scoreboard bracket ${locale.PanelQueueLabel} ${locale.PanelScoreboardLabel} ${locale.PanelBracketLabel}`,
      items: [
        {
          id: "panelSecurity",
          keywords: `security pin password panels queue scoreboard bracket ${locale.PanelQueueLabel} ${locale.PanelScoreboardLabel} ${locale.PanelBracketLabel}`,
          node: (
            <div className="w-full max-w-[30rem] space-y-3">
              <p className="text-[11px] font-bold leading-relaxed text-slate-400">
                {locale.PanelSecurityDescription}
              </p>
              {[
                { kind: "queue", label: locale.PanelQueueLabel },
                { kind: "scoreboard", label: locale.PanelScoreboardLabel },
                { kind: "bracket", label: locale.PanelBracketLabel },
              ].map((panel) => {
                const status = panelSecurity.find((item) => item.kind === panel.kind);
                const busy = panelSecurityBusy === panel.kind;
                return (
                  <div
                    key={panel.kind}
                    className={`rounded-xl border p-3 space-y-2 ${themeClasses.field}`}
                  >
                    <ToggleSwitch
                      label={panel.label}
                      icon={ShieldCheck}
                      checked={Boolean(status?.enabled)}
                      onChange={(value) => handlePanelSecurityToggle(panel.kind, value)}
                      color="amber"
                      themeClasses={themeClasses}
                    />
                    <div className="flex items-center justify-between gap-2">
                      <span className={`text-[9px] font-black uppercase italic tracking-[0.08em] ${status?.hasPassword ? "text-green-500" : "text-slate-500"}`}>
                        {status?.hasPassword
                          ? locale.PanelPasswordStatusSet
                          : locale.PanelPasswordStatusMissing}
                      </span>
                      <SettingButton
                        icon={KeyRound}
                        label={locale.PanelPasswordRegenerate}
                        onClick={() => handleRegeneratePanelPin(panel.kind)}
                        busy={busy}
                        disabled={busy}
                        tone="amber"
                      />
                    </div>
                  </div>
                );
              })}
              <p className="text-[9px] font-black uppercase italic tracking-[0.08em] text-amber-500/80">
                {locale.PanelPasswordWarning}
              </p>
            </div>
          ),
        },
      ],
    },
    {
      id: "logs",
      title: locale.LogsTitle,
      icon: ScrollText,
      keywords: `logs folder export hide window ${locale.HideLogsWindowLabel}`,
      items: [
        {
          id: "logControls",
          keywords: `logs folder export hide window ${locale.HideLogsWindowLabel} ${locale.OpenLogsFolder} ${locale.ExportCurrentLog}`,
          node: (
            <div className="space-y-3">
              <div className="flex flex-wrap items-center gap-2">
                <div className="w-full max-w-[20rem]">
                  <ToggleSwitch
                    className="h-11"
                    label={locale.HideLogsWindowLabel}
                    icon={ScrollText}
                    checked={hideLogsWindow}
                    onChange={handleHideLogsWindowChange}
                    color="blue"
                    themeClasses={themeClasses}
                  />
                </div>
                <SettingButton
                  icon={FolderOpen}
                  label={locale.OpenLogsFolder}
                  onClick={handleOpenLogsFolder}
                  busy={busyAction === "openLogs"}
                />
                <SettingButton
                  icon={FileUp}
                  label={locale.ExportCurrentLog}
                  onClick={handleExportCurrentLog}
                  busy={busyAction === "exportLog"}
                  tone="slate"
                />
              </div>

              {hideLogsWindow && (
                <InlineLogViewer
                  logs={logs}
                  locale={locale}
                  themeClasses={themeClasses}
                />
              )}
            </div>
          ),
        },
        {
          id: "logSourceExport",
          keywords: `export logs source ${locale.ExportLogsBySourceTitle} ${locale.ExportNotificationsLog} ${locale.ExportDataStorageLog} ${locale.ExportBracketWidgetLog} ${locale.ExportScoreboardWidgetLog} ${locale.ExportElectronicQueueWidgetLog}`,
          node: (
            <div className="space-y-2">
              <p className="text-[9px] font-black uppercase italic tracking-[0.08em] text-slate-500">
                {locale.ExportLogsBySourceTitle}
              </p>
              <div className="flex flex-wrap items-center gap-2">
                <SettingButton
                  icon={Send}
                  label={locale.ExportNotificationsLog}
                  onClick={() =>
                    handleExportSourceLog(
                      LOG_SOURCE.notifications,
                      "exportNotificationsLog",
                    )
                  }
                  busy={busyAction === "exportNotificationsLog"}
                  tone="slate"
                />
                <SettingButton
                  icon={Database}
                  label={locale.ExportDataStorageLog}
                  onClick={() =>
                    handleExportSourceLog(
                      LOG_SOURCE.dataStorage,
                      "exportDataStorageLog",
                    )
                  }
                  busy={busyAction === "exportDataStorageLog"}
                  tone="slate"
                />
                <SettingButton
                  icon={GitFork}
                  label={locale.ExportBracketWidgetLog}
                  onClick={() =>
                    handleExportSourceLog(
                      LOG_SOURCE.bracket,
                      "exportBracketWidgetLog",
                    )
                  }
                  busy={busyAction === "exportBracketWidgetLog"}
                  tone="slate"
                />
                <SettingButton
                  icon={Swords}
                  label={locale.ExportScoreboardWidgetLog}
                  onClick={() =>
                    handleExportSourceLog(
                      LOG_SOURCE.scoreboard,
                      "exportScoreboardWidgetLog",
                    )
                  }
                  busy={busyAction === "exportScoreboardWidgetLog"}
                  tone="slate"
                />
                <SettingButton
                  icon={ListOrdered}
                  label={locale.ExportElectronicQueueWidgetLog}
                  onClick={() =>
                    handleExportSourceLog(
                      LOG_SOURCE.electronicQueue,
                      "exportElectronicQueueWidgetLog",
                    )
                  }
                  busy={busyAction === "exportElectronicQueueWidgetLog"}
                  tone="slate"
                />
              </div>
            </div>
          ),
        },
      ],
    },
    {
      id: "hotkeys",
      title: locale.HotkeysTitle,
      icon: Keyboard,
      keywords: `hotkeys keyboard shortcuts ${hotkeyKeywords} ${locale.DisableHotkeysLabel}`,
      items: [
        {
          id: "hotkeyBindings",
          keywords: `hotkeys keyboard ${hotkeyKeywords} ${locale.DisableHotkeysLabel}`,
          node: (
            <div className="space-y-4">
              <div className="w-full max-w-[22rem]">
                <ToggleSwitch
                  className="h-11"
                  label={locale.DisableHotkeysLabel}
                  icon={KeyboardOff}
                  checked={disableHotkeys}
                  onChange={handleDisableHotkeysChange}
                  color="amber"
                  themeClasses={themeClasses}
                />
              </div>

              {visibleHotkeyGroups.map((group) => (
                <div
                  key={group.id}
                  className={`space-y-2 ${
                    disableHotkeys
                      ? "pointer-events-none select-none opacity-40"
                      : ""
                  }`}
                >
                  <div className="flex items-center gap-2">
                    <span className="text-[10px] font-black uppercase italic text-blue-500">
                      {group.title}
                    </span>
                    {disableHotkeys && (
                      <Lock size={11} className="shrink-0 text-amber-500" />
                    )}
                    <div className="h-px flex-1 bg-current/10" />
                  </div>

                  {group.actions.length > 0 && (
                    <div className="space-y-2">
                      {group.actions.map(renderHotkeyRow)}
                    </div>
                  )}

                  {(group.subgroups ?? []).map((subgroup) => (
                    <div
                      key={subgroup.id}
                      className="ml-2 space-y-2 pl-2"
                    >
                      <div className="flex items-center gap-2">
                        <span className="text-[9px] font-black uppercase italic opacity-70">
                          {subgroup.title}
                        </span>
                        {disableHotkeys && (
                          <Lock size={10} className="shrink-0 text-amber-500" />
                        )}
                        <div className="h-px flex-1 bg-current/10" />
                      </div>
                      <div className="space-y-2">
                        {subgroup.actions.map(renderHotkeyRow)}
                      </div>
                    </div>
                  ))}
                </div>
              ))}
            </div>
          ),
        },
      ],
    },
  ];

  const visibleSections = normalizedQuery
    ? sections
        .map((section) => {
          const sectionMatches = matches(
            `${section.title} ${section.keywords}`,
            normalizedQuery,
          );

          return {
            ...section,
            items: sectionMatches
              ? section.items
              : section.items.filter((item) =>
                  matches(item.keywords, normalizedQuery),
                ),
          };
        })
        .filter((section) => section.items.length > 0)
    : sections;

  const pairedSectionIds = ["appearance", "updates"];
  const widgetSectionIds = ["customization", "security"];
  const pairedSections = visibleSections.filter((section) =>
    pairedSectionIds.includes(section.id),
  );
  const widgetSections = visibleSections.filter((section) =>
    widgetSectionIds.includes(section.id),
  );
  const otherSections = visibleSections.filter(
    (section) =>
      !pairedSectionIds.includes(section.id) &&
      !widgetSectionIds.includes(section.id),
  );

  const renderSection = (section) => {
    const Icon = section.icon;

    return (
      <section
        key={section.id}
        className={`rounded-2xl border p-4 duration-300 ${themeClasses.section}`}
      >
        <div className="flex items-center gap-2 border-b border-current/5 pb-2 mb-3">
          <Icon size={13} className="text-blue-500" />
          <h3 className="text-[10px] font-black uppercase italic tracking-[0.12em]">
            {section.title}
          </h3>
        </div>

        <div className="space-y-3">
          {section.items.map((item) => (
            <div key={item.id}>{item.node}</div>
          ))}
        </div>
      </section>
    );
  };

  return (
    <PanelTemplate themeClasses={themeClasses}>
      <div className="w-full flex-1 min-h-0 flex flex-col gap-4 p-4">
        <div className="relative w-full shrink-0">
          <Search
            size={16}
            className="absolute left-5 top-1/2 -translate-y-1/2 text-slate-500"
          />
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            type="text"
            placeholder={locale.SearchLabel}
            aria-label={locale.SearchLabel}
            className={`w-full pl-12 pr-6 h-11 rounded-xl border text-[12px] font-bold outline-none focus:ring-2 focus:ring-blue-600/20 ${
              theme === "dark"
                ? "bg-black/40 border-white/10 text-white"
                : "bg-white border-slate-200"
            }`}
          />
        </div>

        <div className="flex-1 min-h-0 overflow-y-auto custom-scrollbar pr-2 space-y-4">
          {visibleSections.length === 0 ? (
            <div className="flex h-full items-center justify-center">
              <EmptyState
                icon={Search}
                title={locale.NoResultsTitle}
                description={locale.NoResultsDescription}
              />
            </div>
          ) : (
            <>
              {pairedSections.length > 0 && (
                <div
                  className={`grid gap-4 items-start ${
                    pairedSections.length > 1
                      ? "grid-cols-1 xl:grid-cols-[20rem_minmax(0,1fr)]"
                      : "grid-cols-1"
                  }`}
                >
                  {pairedSections.map(renderSection)}
                </div>
              )}
              {widgetSections.length > 0 && (
                <div
                  className={`grid gap-4 items-start ${
                    widgetSections.length > 1
                      ? "xl:grid-cols-[minmax(0,1.7fr)_minmax(0,1fr)]"
                      : "grid-cols-1"
                  }`}
                >
                  {widgetSections.map(renderSection)}
                </div>
              )}
              {otherSections.map(renderSection)}
            </>
          )}
        </div>
      </div>

      <PanelPasswordsModal
        isOpen={panelPinReveal.open}
        passwords={panelPinReveal.passwords}
        locale={locale}
        themeClasses={themeClasses}
        onClose={() => setPanelPinReveal({ open: false, passwords: [] })}
      />

      <NothingToExportModal
        isOpen={emptyExportOpen}
        onClose={() => setEmptyExportOpen(false)}
        title={locale.NothingToExportTitle}
        message={locale.NothingToExportMessage}
        themeClasses={themeClasses}
      />

      <ImageCropModal
        isOpen={plankEdit.open}
        imageSrc={plankEdit.dataUrl}
        aspectRatio={
          plateCropSize(plankEdit.target, scoreboard).width /
          plateCropSize(plankEdit.target, scoreboard).height
        }
        outputWidth={plateCropSize(plankEdit.target, scoreboard).width}
        outputHeight={plateCropSize(plankEdit.target, scoreboard).height}
        title={scoreboardLocale?.EditImageTitle}
        onClose={() =>
          setPlankEdit({ open: false, name: null, dataUrl: "", target: null })
        }
        onApply={handleEditPlankApply}
        themeClasses={themeClasses}
        locale={scoreboardLocale}
      />

      <ConfirmModal
        isOpen={plankDelete.open}
        onClose={() => setPlankDelete({ open: false, name: null })}
        onConfirm={handleDeletePlank}
        loading={plankPending}
        title={scoreboardLocale?.DeletePlankModalTitle}
        message={
          (() => {
            const parts = String(
              scoreboardLocale?.DeletePlankModalMessage ?? "",
            ).split("%v");
            return (
              <>
                {parts[0]}
                <span className="text-red-500 font-black italic">
                  {plankDelete.name}
                </span>
                {parts[1]}
              </>
            );
          })()
        }
        confirmLabel={scoreboardLocale?.DeletePlankConfirmButton}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <PromptModal
        isOpen={plankRename.open}
        onClose={() => setPlankRename({ open: false, name: null })}
        onConfirm={(newName) => handleRenamePlank(plankRename.name, newName)}
        loading={plankPending}
        title={scoreboardLocale?.RenamePlankModalTitle}
        label={locale.FileNameLabel}
        defaultValue={(plankRename.name ?? "").replace(/\.[^.]+$/, "")}
        confirmLabel={locale.SaveButton}
        validate={(value) =>
          value.trim() ? null : locale.NameCannotBeEmpty
        }
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <PromptModal
        isOpen={slotRename.open}
        onClose={() => setSlotRename({ open: false, index: null })}
        onConfirm={handleRenameSlot}
        title={scoreboardLocale?.RenameSlotModalTitle}
        label={scoreboardLocale?.SlotNameLabel}
        defaultValue={
          slotRename.index === null ? "" : slotDisplayName(slotRename.index)
        }
        confirmLabel={locale.SaveButton}
        validate={(value) =>
          value.trim() ? null : locale.NameCannotBeEmpty
        }
        resetValue={
          slotRename.index === null
            ? undefined
            : `${scoreboardLocale?.SlotLabel ?? "Slot"} ${slotRename.index + 1}`
        }
        resetLabel={scoreboardLocale?.ResetSlotNameButton}
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={slotReset.open}
        onClose={() => setSlotReset({ open: false, index: null })}
        onConfirm={handleResetSlot}
        title={scoreboardLocale?.ResetSlotModalTitle}
        message={
          (() => {
            const parts = String(
              scoreboardLocale?.ResetSlotModalMessage ?? "",
            ).split("%v");
            const index = slotReset.index ?? 0;
            const name = slotDisplayName(index);
            return (
              <>
                {parts[0]}
                <span className="text-red-500 font-black italic">{name}</span>
                {parts[1]}
              </>
            );
          })()
        }
        confirmLabel={scoreboardLocale?.ResetSlotConfirmButton}
        icon={RotateCcw}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <ValidationModal
        isOpen={!!plankError}
        onClose={() => setPlankError("")}
        message={plankError}
        locale={{
          ErrorFillParams: locale.ErrorTitle,
          OkButtonLabel: locale.OkButtonLabel,
        }}
        themeClasses={themeClasses}
      />

      <AddPlankModal
        isOpen={plateImageModal.open}
        onClose={() => setPlateImageModal({ open: false, target: null })}
        onAdded={handlePlateImageAdded}
        themeClasses={themeClasses}
        locale={scoreboardLocale}
        recommendedWidth={plateCropSize(plateImageModal.target, scoreboard).width}
        recommendedHeight={plateCropSize(plateImageModal.target, scoreboard).height}
      />
    </PanelTemplate>
  );
};

export default SettingsPanel;
