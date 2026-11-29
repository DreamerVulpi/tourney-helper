import React, {
  useCallback,
  useMemo,
  useRef,
  useEffect,
  useState,
} from "react";
import {
  Paintbrush,
  Square,
  Play,
  Trophy,
  Loader2,
  Plus,
  Minus,
  Swords,
  ArrowLeftRight,
  Flag,
  ImageIcon,
  RotateCcw,
  Eye, EyeOff,
  Globe,
  User,
  Users,
  ImagePlus,
  Trash2,
  Pencil,
  Link2,
  Layers,
  Move,
  Boxes,
  Crop,
  ShieldCog
} from "lucide-react";
import PanelTemplate from "../components/layout/PanelTemplate.jsx";
import { getLaunchButtonStyle } from "../utils/themeClasses.jsx";
import { Field } from "../components/ui/Field.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import { HotkeyHint } from "../components/ui/HotkeyHint.jsx";
import { TabbedRange } from "../components/ui/TabbedRange.jsx";
import { ScoreOffsetPad } from "../components/ui/ScoreOffsetPad.jsx";
import { CompactStepper } from "../components/ui/CompactStepper.jsx";
import { ButtonFooter } from "../components/ui/ButtonFooter.jsx";
import { ActionButton } from "../components/ui/ActionButton.jsx";
import { useStartToggle } from "../hooks/WidgetScoreboardPanel/useStartToggle.jsx";
import { useGetListFlags } from "../hooks/WidgetScoreboardPanel/useGetListFlags.jsx";
import { useGetListScoreboardThemes } from "../hooks/WidgetScoreboardPanel/useGetListScoreboardThemes.jsx";
import { useGetListLogos } from "../hooks/WidgetScoreboardPanel/useGetListLogos.jsx";
import { useGetListPlanks } from "../hooks/WidgetScoreboardPanel/useGetListPlanks.jsx";
import { useGetListIcons } from "../hooks/WidgetScoreboardPanel/useGetListIcons.jsx";
import { useGetSystemFonts } from "../hooks/WidgetScoreboardPanel/useGetSystemFonts.jsx";
import AddLogoModal from "../components/modals/AddLogoModal.jsx";
import AddPlankModal from "../components/modals/AddPlankModal.jsx";
import AddIconModal from "../components/modals/AddIconModal.jsx";
import ImageCropModal from "../components/modals/ImageCropModal.jsx";
import ElectronicQueueParticipantPickerModal from "../components/modals/ElectronicQueueParticipantPickerModal.jsx";
import { ResetIconPicker, ResetIconPreview } from "../components/ui/ResetIconPicker.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import PromptModal from "../components/modals/PromptModal.jsx";
import { ValidationModal } from "../components/ValidationModal.jsx";
import { CopyButton } from "../components/ui/CopyButton.jsx";
import {
  DeleteIcon,
  DeleteLogo,
  DeletePlank,
  GetIconCropSource,
  GetLogoCropSource,
  GetPlankCropSource,
  OpenURL,
  RenameIcon,
  RenameLogo,
  RenamePlank,
  SaveIconImage,
  SaveLogoImage,
  SavePlankImage,
} from "../../wailsjs/go/application/App.js";
import { EmptyState } from "../components/ui/EmptyState.jsx";
import { getThemeClasses } from "../utils/themeClasses.jsx";
import { useThemeClasses } from "../hooks/App/useThemeClasses";
import { useHotkeyAction } from "../hooks/App/useHotkeys.jsx";
import { resolveHotkeys } from "../utils/hotkeys.js";
import { useAppStore } from "../store/useAppStore";
import {
  FORMAT_OPTIONS,
  filterFormatOptions,
} from "../utils/formatMatches.js"
import { DEFAULT_SCOREBOARD_SIDE as DEFAULT_SIDE, defaultScoreboardSide as defaultSideFor } from "../utils/widgetDefaults.js";
import { PREVIEW_RESOLUTIONS, normalizePreviewResolution } from "../utils/widgetPreview.js";
import { DEFAULT_FORMAT_OFFSET, normalizeFormatOffset } from "../utils/formatOffset.js";
import { normalizeFlagCode } from "../utils/flagCodes.js";
import { buildScoreboardWidgetState } from "../utils/scoreboardWidgetState.js";
import { TabbedSection } from "../components/ui/tabbedSection.jsx";

const SCALE_STEP = 0.05;
const PREVIEW_CACHE_BUST = Date.now().toString(36);

const clampScale = (s) => {
  const n = parseFloat(s);
  if (!Number.isFinite(n) || n <= 0) return 1.0;
  return Math.max(0.01, Math.min(2.0, n));
};

const clampGap = (s) => {
  const n = parseFloat(s);
  if (!Number.isFinite(n)) return 480;
  return Math.max(100, Math.min(900, n));
};

const clampCenterGap = (s) => {
  const n = parseFloat(s);
  if (!Number.isFinite(n)) return 480;
  return Math.max(60, Math.min(900, n));
};

const clampSideWidth = (s) => {
  const n = parseFloat(s);
  if (!Number.isFinite(n)) return 460;
  return Math.max(200, Math.min(1920, n));
};

const clampScoreFontSize = (s) => {
  const n = parseInt(s, 10);
  if (!Number.isFinite(n)) return 28;
  return Math.max(16, Math.min(72, n));
};

const clampMainFontSize = (s) => {
  const n = parseInt(s, 10);
  if (!Number.isFinite(n)) return 24;
  return Math.max(10, Math.min(72, n));
};

const clampPoints = (value) => {
  const n = parseInt(value, 10);
  if (!Number.isFinite(n)) return 0;
  return Math.max(0, Math.min(999, n));
};

const ScoreValueInput = ({ value, onChange, label }) => {
  const cancelRef = useRef(false);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(String(value));

  useEffect(() => {
    if (!editing) setDraft(String(value));
  }, [value, editing]);

  const commit = () => {
    if (cancelRef.current) {
      cancelRef.current = false;
      setDraft(String(value));
      setEditing(false);
      return;
    }

    const parsed = parseInt(draft, 10);
    const next = Number.isFinite(parsed) ? clampPoints(parsed) : value;
    setDraft(String(next));
    setEditing(false);
    if (next !== value) onChange(next);
  };

  return (
    <input
      type="text"
      inputMode="numeric"
      maxLength={3}
      spellCheck={false}
      aria-label={label}
      value={editing ? draft : String(value)}
      onFocus={(event) => {
        const input = event.currentTarget;
        setEditing(true);
        setDraft(String(value));
        requestAnimationFrame(() => input.select());
      }}
      onChange={(event) => {
        setDraft(event.target.value.replace(/[^\d]/g, "").slice(0, 3));
      }}
      onBlur={commit}
      onKeyDown={(event) => {
        if (event.key === "Enter") {
          event.preventDefault();
          event.currentTarget.blur();
        } else if (event.key === "Escape") {
          event.preventDefault();
          cancelRef.current = true;
          setDraft(String(value));
          setEditing(false);
          event.currentTarget.blur();
        }
      }}
      className="text-xl font-bold tabular-nums w-9 text-center translate-y-[11px] bg-transparent p-0 outline-none"
    />
  );
};

const clampResetIconScale = (s) => {
  const n = parseFloat(s);
  if (!Number.isFinite(n)) return 1;
  return Math.max(0.5, Math.min(2.5, n));
};

const stripLogoExtension = (name) =>
  name ? String(name).replace(/\.[^.]+$/, "") : "";

const FORMAT_SELECT_OPTIONS = [
  { value: "", label: "—" },
  ...FORMAT_OPTIONS,
];

const PREVIEW_ZOOM_MIN = 0.25;
const PREVIEW_ZOOM_MAX = 4;
const clampPreviewZoom = (value) =>
  Math.max(PREVIEW_ZOOM_MIN, Math.min(PREVIEW_ZOOM_MAX, value));
const PREVIEW_BACKDROP_STYLE = {
  backgroundColor: "#0f172a",
  backgroundImage:
    "linear-gradient(45deg, rgba(148,163,184,0.12) 25%, transparent 25%), linear-gradient(-45deg, rgba(148,163,184,0.12) 25%, transparent 25%), linear-gradient(45deg, transparent 75%, rgba(148,163,184,0.12) 75%), linear-gradient(-45deg, transparent 75%, rgba(148,163,184,0.12) 75%)",
  backgroundSize: "20px 20px",
  backgroundPosition: "0 0, 0 10px, 10px -10px, -10px 0px",
};

// Хелпер: частичный апдейт стороны P1/P2 + titleMatch через updateConfig
const patchScoreboard = (updateConfig, patch) =>
  updateConfig("widgets", { scoreboard: patch });

const WidgetScoreboardPlate = ({
  locale,
  pickerLocale,
  isActive = true,
  updateConfig,
  selectWidgetSlot,
  renameWidgetSlot,
  resetWidgetSlot,
  isProcessing,
  setIsProcessingWS,
  isWidgetScoreboardRunning,
  setIsWidgetScoreboardRunning,
  iframeRef_WidgetScoreboard,
}) => {
  // ---- store ----
  const theme = useAppStore((s) => s.theme);
  const widgetServerBaseUrl = useAppStore((s) => s.widgetBaseUrl);
  const setStatusWidgetScoreboard = useAppStore(
    (s) => s.setStatusWidgetScoreboard,
  );
  const themeClasses = useThemeClasses(getThemeClasses);
  const widgets = useAppStore((s) => s.widgets);
  const settings = useAppStore((s) => s.settings);
  const activeTab = useAppStore((s) => s.activeTab);
  const isHotkeyPageActive = activeTab === "widgetScoreboard";
  const scoreboard = widgets?.scoreboard;
  const formatOffset = normalizeFormatOffset(
    scoreboard?.formatOffset ?? DEFAULT_FORMAT_OFFSET,
  );

  // ---- поля из конфига (единый источник истины) ----
  const themeScoreboard = scoreboard?.theme || "default";
  const titleMatch = scoreboard?.titleMatch ?? "CUSTOM NAME";
  const fontFamily = scoreboard?.fontFamily ?? "";
  const fontWeight =
    typeof scoreboard?.fontWeight === "number" && scoreboard.fontWeight > 0
      ? scoreboard.fontWeight
      : 700;
  const fontItalic = Boolean(scoreboard?.fontItalic);
  const fontUppercase = scoreboard?.fontUppercase !== false;
  const mainFontSize = scoreboard?.mainFontSize ?? 24;
  const hideLogos = scoreboard?.hideLogos ?? false;
  const hideFlags = scoreboard?.hideFlags ?? false;
  const scale = scoreboard?.scale ?? 1.0;
  const sideGap = scoreboard?.sideGap ?? 480;
  const sideWidth = scoreboard?.sideWidth ?? 460;
  const plateMode =
    scoreboard?.plateMode === "custom" ? "custom" : "builtin";
  const format = scoreboard?.format ?? "FT2";
  const hidden = scoreboard?.hidden === true;
  const seamlessPlates = scoreboard?.seamlessPlates === true;
  const plateBackdropImage = scoreboard?.plateBackdropImage ?? "";
  const plateBackdropEnabled = scoreboard?.plateBackdropEnabled !== false;
  const hotkeysDisabled =
    settings?.DisableHotkeys ?? settings?.disableHotkeys ?? false;
  const visibilityHotkey = hotkeysDisabled
    ? ""
    : resolveHotkeys(settings?.Hotkeys ?? settings?.hotkeys)
        .toggleScoreboardVisibility;
  const visibilityTitleBase = hidden
    ? locale.ShowWidgetTitle
    : locale.HideWidgetTitle;
  const visibilityTitle = visibilityHotkey
    ? `${visibilityTitleBase} · ${locale.WidgetVisibilityHotkey.replace(
        "%v",
        visibilityHotkey,
      )}`
    : visibilityTitleBase;
  const showAnimation = scoreboard?.showAnimation || "default";
  const hideAnimation = scoreboard?.hideAnimation || "default";
  const scoreAnimation = scoreboard?.scoreAnimation || "slide";
  const showAnimationDuration =
    typeof scoreboard?.showAnimationDuration === "number" && scoreboard.showAnimationDuration > 0
      ? scoreboard.showAnimationDuration
      : 500;
  const hideAnimationDuration =
    typeof scoreboard?.hideAnimationDuration === "number" && scoreboard.hideAnimationDuration > 0
      ? scoreboard.hideAnimationDuration
      : 500;
  const scoreAnimationDuration =
    typeof scoreboard?.scoreAnimationDuration === "number" && scoreboard.scoreAnimationDuration > 0
      ? scoreboard.scoreAnimationDuration
      : 220;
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
  const titleOffsetY = Number(scoreboard?.titleOffsetY) || 0;
  const sideOffsetY = Number(scoreboard?.sideOffsetY) || 0;
  const previewResolution =
    PREVIEW_RESOLUTIONS.find(
      (item) => item.value === normalizePreviewResolution(scoreboard?.previewResolution),
    ) || PREVIEW_RESOLUTIONS[0];
  const scoreboardFormatOptions = filterFormatOptions(
    FORMAT_SELECT_OPTIONS,
    settings?.MatchFormatMode ?? settings?.matchFormatMode,
  );
  const p1 = scoreboard?.P1 ?? defaultSideFor("P1");
  const p2 = scoreboard?.P2 ?? defaultSideFor("P2");
  const activeScoreboardSlot = widgets?.activeScoreboardSlot ?? 0;
  const scoreboardSlotNames = widgets?.scoreboardSlotNames ?? [];
  const slotDisplayName = (index) => {
    const stored = String(scoreboardSlotNames[index] ?? "").trim();
    const fallback = `Slot ${index + 1}`;
    if (!stored || stored === fallback) {
      return `${locale.SlotLabel} ${index + 1}`;
    }
    return stored;
  };
  const scoreboardSlotItems = useMemo(
    () =>
      Array.from({ length: 5 }, (_, index) => ({
        value: String(index),
        label: slotDisplayName(index),
      })),
    [scoreboardSlotNames, locale.SlotLabel],
  );

  const [activeTabP1, setActiveTabP1] = useState("logo");
  const [activeTabP2, setActiveTabP2] = useState("logo");

  useEffect(() => {
    if (plateMode === "custom") {
      setActiveTabP1("plank");
      setActiveTabP2("plank");
    } else {
      setActiveTabP1((tab) => (tab === "plank" ? "logo" : tab));
      setActiveTabP2((tab) => (tab === "plank" ? "logo" : tab));
    }
  }, [plateMode]);

  const lastFormatRef = useRef(format || "FT2");

  useEffect(() => {
    if (format) lastFormatRef.current = format;
  }, [format]);

  const themeOptions = useGetListScoreboardThemes();
  const flagOptions = useGetListFlags(locale.FlagNames);
  const { logos: logoOptions, reload: reloadLogos } = useGetListLogos();
  const { planks: plankOptions, reload: reloadPlanks } = useGetListPlanks();
  const { icons: iconOptions, reload: reloadIcons } = useGetListIcons();
  const systemFonts = useGetSystemFonts();
  const fontOptions = useMemo(
    () => [
      { value: "", label: locale.FontDefaultLabel },
      ...systemFonts.map((font) => ({ value: font, label: font })),
    ],
    [systemFonts, locale.FontDefaultLabel],
  );
  const readyScale = clampScale(scale);
  const clampGapForMode = (value) =>
    seamlessPlates ? clampCenterGap(value) : clampGap(value);
  const readyGap = clampGapForMode(sideGap);
  const readySideWidth = clampSideWidth(sideWidth);
  const [iframeLoaded, setIframeLoaded] = useState(false);
  const [activeRangeTab, setActiveRangeTab] = useState("scale");
  const previewContainerRef = useRef(null);
  const [previewContainerSize, setPreviewContainerSize] = useState({
    width: 0,
    height: 0,
  });
  const previewOverlayRef = useRef(null);
  const previewDragRef = useRef(null);
  const [previewZoom, setPreviewZoom] = useState(1);
  const [previewPan, setPreviewPan] = useState({ x: 0, y: 0 });
  const [scaleLimit, setScaleLimit] = useState(2);
  const [previewBoardWidth, setPreviewBoardWidth] = useState(0);
  const scaleMax = useMemo(() => {
    const limit = Math.max(0.01, Math.min(2, Number(scaleLimit) || 2));
    const snapped =
      Math.floor((limit + 0.000001) / SCALE_STEP) * SCALE_STEP;
    return Math.max(0.01, Math.min(2, Number(snapped.toFixed(2))));
  }, [scaleLimit]);
  const scaleMin = Math.min(0.5, scaleMax);
  const [addLogoModal, setAddLogoModal] = useState({ open: false, side: null });
  const [addPlankModal, setAddPlankModal] = useState({ open: false, side: null });
  const [addIconModal, setAddIconModal] = useState({ open: false, side: null });
  const [logoDelete, setLogoDelete] = useState({ open: false, name: null });
  const [logoRename, setLogoRename] = useState({ open: false, name: null });
  const [logoPending, setLogoPending] = useState(false);
  const [logoError, setLogoError] = useState("");
  const [plankDelete, setPlankDelete] = useState({ open: false, name: null });
  const [plankRename, setPlankRename] = useState({ open: false, name: null });
  const [plankPending, setPlankPending] = useState(false);
  const [plankError, setPlankError] = useState("");
  const [iconDelete, setIconDelete] = useState({ open: false, name: null });
  const [iconRename, setIconRename] = useState({ open: false, name: null });
  const [iconPending, setIconPending] = useState(false);
  const [iconError, setIconError] = useState("");
  const [logoEdit, setLogoEdit] = useState({ open: false, name: null, dataUrl: "" });
  const [plankEdit, setPlankEdit] = useState({ open: false, name: null, dataUrl: "" });
  const [iconEdit, setIconEdit] = useState({ open: false, name: null, dataUrl: "" });
  const [slotRename, setSlotRename] = useState({ open: false, index: null });
  const [slotReset, setSlotReset] = useState({ open: false, index: null });
  const [playerPicker, setPlayerPicker] = useState({ open: false, side: null });

  useEffect(() => {
    const el = previewContainerRef.current;
    if (!el) return;

    const update = () => {
      setPreviewContainerSize({
        width: el.clientWidth,
        height: el.clientHeight,
      });
    };

    update();
    const observer = new ResizeObserver(update);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  const previewScale = useMemo(() => {
    const padding = 16;
    const availableWidth = Math.max(0, previewContainerSize.width - padding);
    if (!availableWidth) return 0.01;

    const boardWidth = Math.max(
      1,
      previewBoardWidth || readySideWidth * 2 + readyGap,
    );
    const canvasWidth = Math.max(1, previewResolution.width);
    const widgetScale = Math.max(
      0.1,
      Math.min(1, (canvasWidth - 32) / boardWidth),
    );

    return Math.max(0.01, availableWidth / (boardWidth * widgetScale));
  }, [
    previewContainerSize.width,
    previewResolution,
    previewBoardWidth,
    readySideWidth,
    readyGap,
  ]);

  const clampPreviewPan = useCallback(
    (x, y, scale) => {
      const visualWidth = previewResolution.width * scale;
      const visualHeight = previewResolution.height * scale;
      const maxX = Math.max(
        0,
        (previewContainerSize.width + visualWidth) / 2 - 40,
      );
      const maxY = Math.max(
        0,
        (previewContainerSize.height + visualHeight) / 2 - 40,
      );

      return {
        x: Math.max(-maxX, Math.min(maxX, x)),
        y: Math.max(-maxY, Math.min(maxY, y)),
      };
    },
    [previewContainerSize, previewResolution],
  );

  const resetPreviewTransform = useCallback(() => {
    setPreviewZoom(1);
    setPreviewPan({ x: 0, y: 0 });
  }, []);

  const applyPreviewZoom = useCallback(
    (nextZoom) => {
      const zoom = clampPreviewZoom(nextZoom);
      setPreviewZoom(zoom);
      setPreviewPan((current) =>
        clampPreviewPan(current.x, current.y, previewScale * zoom),
      );
    },
    [previewScale, clampPreviewPan],
  );

  useEffect(() => {
    resetPreviewTransform();
  }, [previewResolution.value, seamlessPlates, resetPreviewTransform]);

  useEffect(() => {
    setScaleLimit(2);
    setPreviewBoardWidth(0);
  }, [
    readySideWidth,
    readyGap,
    seamlessPlates,
    previewResolution.value,
    themeScoreboard,
  ]);

  useEffect(() => {
    if (readyScale <= scaleMax) return;
    patchScoreboard(updateConfig, { scale: scaleMax });
  }, [readyScale, scaleMax, updateConfig]);

  useEffect(() => {
    const handler = (event) => {
      const iframe = iframeRef_WidgetScoreboard?.current;
      if (!iframe || event.source !== iframe.contentWindow) return;

      const data = event.data;
      if (!data || data.type !== "scoreboard:scale-limit") return;

      const max = Number(data.maxScale);
      if (Number.isFinite(max) && max > 0) {
        setScaleLimit(max);
      }

      const boardWidth = Number(data.boardWidth);
      if (Number.isFinite(boardWidth) && boardWidth > 0) {
        setPreviewBoardWidth(boardWidth);
      }
    };

    window.addEventListener("message", handler);
    return () => window.removeEventListener("message", handler);
  }, [iframeRef_WidgetScoreboard]);

  useEffect(() => {
    setPreviewPan((current) =>
      clampPreviewPan(current.x, current.y, previewScale * previewZoom),
    );
  }, [previewScale, previewZoom, clampPreviewPan]);

  useEffect(() => {
    if (!isWidgetScoreboardRunning) return;
    const el = previewOverlayRef.current;
    if (!el) return;

    const handler = (event) => {
      event.preventDefault();
      applyPreviewZoom(previewZoom * (event.deltaY < 0 ? 1.1 : 0.9));
    };

    el.addEventListener("wheel", handler, { passive: false });
    return () => el.removeEventListener("wheel", handler);
  }, [isWidgetScoreboardRunning, previewZoom, applyPreviewZoom]);

  const handlePreviewPointerDown = useCallback(
    (event) => {
      if (event.button !== 0) return;
      event.preventDefault();
      event.currentTarget.setPointerCapture?.(event.pointerId);
      previewDragRef.current = {
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        panX: previewPan.x,
        panY: previewPan.y,
      };
    },
    [previewPan],
  );

  const handlePreviewPointerMove = useCallback(
    (event) => {
      const drag = previewDragRef.current;
      if (!drag) return;
      event.preventDefault();
      const scale = previewScale * previewZoom;
      setPreviewPan(
        clampPreviewPan(
          drag.panX + event.clientX - drag.startX,
          drag.panY + event.clientY - drag.startY,
          scale,
        ),
      );
    },
    [previewScale, previewZoom, clampPreviewPan],
  );

  const handlePreviewPointerUp = useCallback((event) => {
    if (previewDragRef.current?.pointerId === event.pointerId) {
      previewDragRef.current = null;
      event.currentTarget.releasePointerCapture?.(event.pointerId);
    }
  }, []);

  const handleWidgetScoreboardToggle = useStartToggle(
    isWidgetScoreboardRunning,
    setIsWidgetScoreboardRunning,
    isProcessing,
    setIsProcessingWS,
    setStatusWidgetScoreboard,
    widgets,
  );

  const scoreboardState = useMemo(
    () => buildScoreboardWidgetState(scoreboard, settings),
    [scoreboard, settings],
  );

  // ---------- Обработчики конфига ----------
  const handleThemeChange = useCallback(
    (value) => patchScoreboard(updateConfig, { theme: value }),
    [updateConfig],
  );
  const handleScaleChange = useCallback(
    (value) => patchScoreboard(updateConfig, { scale: clampScale(value) }),
    [updateConfig],
  );
  const handleSideGapChange = useCallback(
    (value) =>
      patchScoreboard(updateConfig, {
        sideGap: seamlessPlates ? clampCenterGap(value) : clampGap(value),
      }),
    [updateConfig, seamlessPlates],
  );
  const handleSideWidthChange = useCallback(
    (value) => patchScoreboard(updateConfig, { sideWidth: clampSideWidth(value) }),
    [updateConfig],
  );
  const handlePlateModeChange = useCallback(
    (value) => patchScoreboard(updateConfig, { plateMode: value }),
    [updateConfig],
  );
  const handleTitleChange = useCallback(
    (value) => patchScoreboard(updateConfig, { titleMatch: value }),
    [updateConfig],
  );
  const handleFontFamilyChange = useCallback(
    (value) => patchScoreboard(updateConfig, { fontFamily: value }),
    [updateConfig],
  );
  const handleMainFontSizeChange = useCallback(
    (value) => patchScoreboard(updateConfig, { mainFontSize: clampMainFontSize(value) }),
    [updateConfig],
  );
  const handlePreviewResolutionChange = useCallback(
    (value) =>
      patchScoreboard(updateConfig, {
        previewResolution: normalizePreviewResolution(value),
      }),
    [updateConfig],
  );

  const handleFormatChange = useCallback(
    (value) => {
      const next = Array.isArray(value) ? (value[0] ?? "") : value;
      patchScoreboard(updateConfig, { format: next });
    },
    [updateConfig],
  );

    // Смена сторон (Swap)
  const handleSwitchSides = useCallback(() => {
    const swapSidesSeq = Number(scoreboard?.swapSidesSeq) || 0;
    const mirrorScoreOffset = (side) => ({
      ...side,
      scoreOffsetX: -(Number(side?.scoreOffsetX) || 0),
    });
    const nextP1 = mirrorScoreOffset(p2);
    const nextP2 = mirrorScoreOffset(p1);

    if (plateMode === "custom") {
      nextP1.plateImage = p1?.plateImage ?? "";
      nextP2.plateImage = p2?.plateImage ?? "";
    }

    patchScoreboard(updateConfig, {
      P1: nextP1,
      P2: nextP2,
      swapSidesSeq: swapSidesSeq + 1,
    });
  }, [updateConfig, p1, p2, plateMode, scoreboard]);

  const handleToggleWidgetVisibility = useCallback(() => {
    patchScoreboard(updateConfig, { hidden: !hidden });
  }, [updateConfig, hidden]);

  // Сброс счета (Reset)
  const handleResetScore = useCallback(() => {
    patchScoreboard(updateConfig, {
      P1: { ...p1, points: 0 },
      P2: { ...p2, points: 0 },
    });
  }, [updateConfig, p1, p2]);

  // Обновление стороны
  const updateSide = useCallback(
    (side, patch) => {
      const current = scoreboard?.[side] ?? defaultSideFor(side);
      // Отправляем ПОЛНЫЙ объект стороны, чтобы ничего не затиралось
      patchScoreboard(updateConfig, { 
        [side]: { ...current, ...patch } 
      });
    },
    [updateConfig, scoreboard],
  );

  const handlePlayerPicked = useCallback(
    (player) => {
      const name = String(
        player?.gameNickname ||
          player?.nickname ||
          player?.messengerLogin ||
          "",
      ).trim();
      if (!name || !playerPicker.side) return;

      updateSide(playerPicker.side, { name });
      setPlayerPicker({ open: false, side: null });
    },
    [playerPicker.side, updateSide],
  );

  // Переключение видимости (Глазик)
  const handleToggleVisibility = useCallback(
    (side, field) => {
      const current = scoreboard?.[side]?.[field] ?? (field === "showReset" ? false : true);
      updateSide(side, { [field]: !current });
    },
    [scoreboard, updateSide]
  );

  // Изменение счета
  const handleScoreChange = useCallback(
    (side, delta) => {
      const current = scoreboard?.[side]?.points ?? 0;
      updateSide(side, { points: clampPoints(current + delta) });
    },
    [scoreboard, updateSide],
  );

  const handleDeleteLogo = useCallback(async () => {
    const name = logoDelete.name;
    if (!name) return;

    setLogoPending(true);
    try {
      await DeleteLogo(name);

      const patch = {};
      if (scoreboard?.P1?.logoPath === name) {
        patch.P1 = { ...scoreboard.P1, logoPath: "" };
      }
      if (scoreboard?.P2?.logoPath === name) {
        patch.P2 = { ...scoreboard.P2, logoPath: "" };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      await reloadLogos();
      setLogoDelete({ open: false, name: null });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
    } finally {
      setLogoPending(false);
    }
  }, [logoDelete.name, scoreboard, updateConfig, reloadLogos]);

  const handleRenameLogo = useCallback(async (oldName, newName) => {
    if (!oldName || !newName?.trim()) return;

    setLogoPending(true);
    try {
      const info = await RenameLogo(oldName, newName.trim());

      const patch = {};
      if (scoreboard?.P1?.logoPath === oldName) {
        patch.P1 = { ...scoreboard.P1, logoPath: info.name };
      }
      if (scoreboard?.P2?.logoPath === oldName) {
        patch.P2 = { ...scoreboard.P2, logoPath: info.name };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      await reloadLogos();
      setLogoRename({ open: false, name: null });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
    } finally {
      setLogoPending(false);
    }
  }, [scoreboard, updateConfig, reloadLogos]);

  const handleDeletePlank = useCallback(async () => {
    const name = plankDelete.name;
    if (!name) return;

    setPlankPending(true);
    try {
      await DeletePlank(name);

      const patch = {};
      if (scoreboard?.titlePlateImage === name) {
        patch.titlePlateImage = "";
      }
      if (scoreboard?.formatPlateImage === name) {
        patch.formatPlateImage = "";
      }
      if (scoreboard?.plateBackdropImage === name) {
        patch.plateBackdropImage = "";
      }
      if (scoreboard?.P1?.plateImage === name) {
        patch.P1 = { ...scoreboard.P1, plateImage: "" };
      }
      if (scoreboard?.P2?.plateImage === name) {
        patch.P2 = { ...scoreboard.P2, plateImage: "" };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      await reloadPlanks();
      setPlankDelete({ open: false, name: null });
    } catch (err) {
      setPlankError(String(err?.message ?? err));
    } finally {
      setPlankPending(false);
    }
  }, [plankDelete.name, scoreboard, updateConfig, reloadPlanks]);

  const handleRenamePlank = useCallback(async (oldName, newName) => {
    if (!oldName || !newName?.trim()) return;

    setPlankPending(true);
    try {
      const info = await RenamePlank(oldName, newName.trim());

      const patch = {};
      if (scoreboard?.titlePlateImage === oldName) {
        patch.titlePlateImage = info.name;
      }
      if (scoreboard?.formatPlateImage === oldName) {
        patch.formatPlateImage = info.name;
      }
      if (scoreboard?.plateBackdropImage === oldName) {
        patch.plateBackdropImage = info.name;
      }
      if (scoreboard?.P1?.plateImage === oldName) {
        patch.P1 = { ...scoreboard.P1, plateImage: info.name };
      }
      if (scoreboard?.P2?.plateImage === oldName) {
        patch.P2 = { ...scoreboard.P2, plateImage: info.name };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      await reloadPlanks();
      setPlankRename({ open: false, name: null });
    } catch (err) {
      setPlankError(String(err?.message ?? err));
    } finally {
      setPlankPending(false);
    }
  }, [scoreboard, updateConfig, reloadPlanks]);

  const handleEditLogoApply = useCallback(async (dataUrl) => {
    const oldName = logoEdit.name;
    if (!oldName) return;

    const info = await SaveLogoImage(dataUrl, oldName);
    const finalName = info.name;

    const patch = {};
    if (scoreboard?.P1?.logoPath === oldName) {
      patch.P1 = { ...scoreboard.P1, logoPath: finalName };
    }
    if (scoreboard?.P2?.logoPath === oldName) {
      patch.P2 = { ...scoreboard.P2, logoPath: finalName };
    }
    if (Object.keys(patch).length) {
      patchScoreboard(updateConfig, patch);
    }

    try {
      await DeleteLogo(oldName);
    } catch (err) {
      console.warn("[logo edit] failed to delete old file:", err);
    }

    await reloadLogos();
    setLogoEdit({ open: false, name: null, dataUrl: "" });
  }, [logoEdit.name, scoreboard, updateConfig, reloadLogos]);

  const handleEditPlankApply = useCallback(async (dataUrl) => {
    const oldName = plankEdit.name;
    if (!oldName) return;

    const info = await SavePlankImage(dataUrl, oldName);
    const finalName = info.name;

    const patch = {};
    if (scoreboard?.P1?.plateImage === oldName) {
      patch.P1 = { ...scoreboard.P1, plateImage: finalName };
    }
    if (scoreboard?.P2?.plateImage === oldName) {
      patch.P2 = { ...scoreboard.P2, plateImage: finalName };
    }
    if (Object.keys(patch).length) {
      patchScoreboard(updateConfig, patch);
    }

    try {
      await DeletePlank(oldName);
    } catch (err) {
      console.warn("[plank edit] failed to delete old file:", err);
    }

    await reloadPlanks();
    setPlankEdit({ open: false, name: null, dataUrl: "" });
  }, [plankEdit.name, scoreboard, updateConfig, reloadPlanks]);

  const handleDeleteIcon = useCallback(async () => {
    const name = iconDelete.name;
    if (!name) return;

    setIconPending(true);
    try {
      await DeleteIcon(name);

      const patch = {};
      if (scoreboard?.P1?.resetIcon === name) {
        patch.P1 = { ...scoreboard.P1, resetIcon: "", resetIconData: "" };
      }
      if (scoreboard?.P2?.resetIcon === name) {
        patch.P2 = { ...scoreboard.P2, resetIcon: "", resetIconData: "" };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      await reloadIcons();
      setIconDelete({ open: false, name: null });
    } catch (err) {
      setIconError(String(err?.message ?? err));
    } finally {
      setIconPending(false);
    }
  }, [iconDelete.name, scoreboard, updateConfig, reloadIcons]);

  const handleRenameIcon = useCallback(async (oldName, newName) => {
    if (!oldName || !newName?.trim()) return;

    setIconPending(true);
    try {
      const info = await RenameIcon(oldName, newName.trim());

      const patch = {};
      if (scoreboard?.P1?.resetIcon === oldName) {
        patch.P1 = {
          ...scoreboard.P1,
          resetIcon: info.name,
          resetIconData: "",
        };
      }
      if (scoreboard?.P2?.resetIcon === oldName) {
        patch.P2 = {
          ...scoreboard.P2,
          resetIcon: info.name,
          resetIconData: "",
        };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      await reloadIcons();
      setIconRename({ open: false, name: null });
    } catch (err) {
      setIconError(String(err?.message ?? err));
    } finally {
      setIconPending(false);
    }
  }, [scoreboard, updateConfig, reloadIcons]);

  const openLogoEditor = useCallback(async (item) => {
    if (!item?.value) return;
    try {
      const dataUrl = await GetLogoCropSource(item.value);
      setLogoEdit({
        open: true,
        name: item.value,
        dataUrl: dataUrl || item.dataUrl || "",
      });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
      setLogoEdit({
        open: true,
        name: item.value,
        dataUrl: item.dataUrl || "",
      });
    }
  }, []);

  const openPlankEditor = useCallback(async (item) => {
    if (!item?.value) return;
    try {
      const dataUrl = await GetPlankCropSource(item.value);
      setPlankEdit({
        open: true,
        name: item.value,
        dataUrl: dataUrl || item.dataUrl || "",
      });
    } catch (err) {
      setPlankError(String(err?.message ?? err));
      setPlankEdit({
        open: true,
        name: item.value,
        dataUrl: item.dataUrl || "",
      });
    }
  }, []);

  const openIconEditor = useCallback(async (item) => {
    if (!item?.value) return;
    try {
      const dataUrl = await GetIconCropSource(item.value);
      setIconEdit({
        open: true,
        name: item.value,
        dataUrl: dataUrl || item.dataUrl || "",
      });
    } catch (err) {
      setIconError(String(err?.message ?? err));
      setIconEdit({
        open: true,
        name: item.value,
        dataUrl: item.dataUrl || "",
      });
    }
  }, []);

  const handleEditIconApply = useCallback(async (dataUrl) => {
    const oldName = iconEdit.name;
    if (!oldName) return;

    setIconPending(true);
    try {
      const info = await SaveIconImage(dataUrl, oldName);
      const finalName = info.name;

      const patch = {};
      if (scoreboard?.P1?.resetIcon === oldName) {
        patch.P1 = {
          ...scoreboard.P1,
          resetIcon: finalName,
          resetIconData: "",
        };
      }
      if (scoreboard?.P2?.resetIcon === oldName) {
        patch.P2 = {
          ...scoreboard.P2,
          resetIcon: finalName,
          resetIconData: "",
        };
      }
      if (Object.keys(patch).length) {
        patchScoreboard(updateConfig, patch);
      }

      if (finalName !== oldName) {
        try {
          await DeleteIcon(oldName);
        } catch (err) {
          console.warn("[icon edit] failed to delete old file:", err);
        }
      }

      await reloadIcons();
      setIconEdit({ open: false, name: null, dataUrl: "" });
    } catch (err) {
      setIconError(String(err?.message ?? err));
    } finally {
      setIconPending(false);
    }
  }, [iconEdit.name, scoreboard, updateConfig, reloadIcons]);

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
      `${locale.SlotLabel} ${slotReset.index + 1}`,
    );
    setSlotReset({ open: false, index: null });
  }, [slotReset.index, resetWidgetSlot, locale.SlotLabel]);

  // ---------- URL ----------
  const widgetBaseUrl = `${widgetServerBaseUrl}/widgets/scoreboard`;

  const canvasParam = `${previewResolution.width}x${previewResolution.height}`;

  const scoreboardUrl = useMemo(() => {
    if (!widgetServerBaseUrl) return "";
    const params = new URLSearchParams();
    if (canvasParam) params.set("canvas", canvasParam);
    const query = params.toString();
    return `${widgetServerBaseUrl}/s${query ? `?${query}` : ""}`;
  }, [widgetServerBaseUrl, canvasParam]);

  const settingsPanelUrl = useMemo(
    () => (widgetServerBaseUrl ? `${widgetServerBaseUrl}/p/s` : ""),
    [widgetServerBaseUrl],
  );

  const previewIframeUrl = useMemo(() => {
    const params = new URLSearchParams();
    params.set("preview", "1");
    if (canvasParam) params.set("canvas", canvasParam);
    params.set("v", PREVIEW_CACHE_BUST);
    return `${widgetBaseUrl}?${params.toString()}`;
  }, [widgetBaseUrl, canvasParam]);

  const iframeState = scoreboardState;

  useEffect(() => {
    setIframeLoaded(false);
    setScaleLimit(2);
  }, [previewResolution.value, isWidgetScoreboardRunning]);

  // ---------- postMessage полного состояния в iframe ----------
  useEffect(() => {
    if (!isWidgetScoreboardRunning || !isActive) return;
    if (previewContainerSize.width <= 0) return;
    const iframe = iframeRef_WidgetScoreboard?.current;
    if (!iframe) return;

    const sendState = () => {
      iframe.contentWindow?.postMessage(
        {
          type: "scoreboard:state-changed",
          state: iframeState,
        },
        "*",
      );
    };

    sendState();
    iframe.addEventListener("load", sendState);

    return () => {
      iframe.removeEventListener("load", sendState);
    };
  }, [
    isWidgetScoreboardRunning,
    isActive,
    previewContainerSize.width,
    iframeRef_WidgetScoreboard,
    scoreboardState,
    iframeState,
  ]);

  useEffect(() => {
    if (!isWidgetScoreboardRunning || !isActive) return;
    if (previewContainerSize.width <= 0) return;
    const iframe = iframeRef_WidgetScoreboard?.current;
    if (!iframe) return;

    const refresh = () => {
      iframe.contentWindow?.postMessage(
        { type: "scoreboard:refresh-layout" },
        "*",
      );
    };
    const raf = requestAnimationFrame(refresh);
    iframe.addEventListener("load", refresh);

    return () => {
      cancelAnimationFrame(raf);
      iframe.removeEventListener("load", refresh);
    };
  }, [
    isWidgetScoreboardRunning,
    isActive,
    previewContainerSize.width,
    iframeRef_WidgetScoreboard,
  ]);

  const isStartDisabled = isProcessing || isWidgetScoreboardRunning;
  const isStopDisabled = isProcessing;
  const getButtonStyle = getLaunchButtonStyle(isWidgetScoreboardRunning, false);

  useHotkeyAction("pageStart", () => {
    if (isStartDisabled) return;
    handleWidgetScoreboardToggle();
  }, isHotkeyPageActive);

  useHotkeyAction("pageStop", () => {
    if (!isWidgetScoreboardRunning || isStopDisabled) return;
    handleWidgetScoreboardToggle();
  }, isHotkeyPageActive);

  useHotkeyAction("widgetNextTheme", () => {
    if (plateMode === "custom") return;
    if (themeOptions.length === 0) return;
    const currentIndex = themeOptions.findIndex(
      (option) => option.value === themeScoreboard,
    );
    const next = themeOptions[(currentIndex + 1) % themeOptions.length];
    if (next) handleThemeChange(next.value);
  }, isHotkeyPageActive);

  useHotkeyAction("widgetNextSlot", () => {
    const slotCount = scoreboardSlotItems.length || 5;
    const next = (Number(activeScoreboardSlot) + 1) % slotCount;
    selectWidgetSlot?.("scoreboard", next);
  }, isHotkeyPageActive);

  useHotkeyAction("nextMode", () => {
    const modes = ["builtin", "custom"];
    const currentIndex = modes.indexOf(plateMode);
    handlePlateModeChange(modes[(currentIndex + 1) % modes.length]);
  }, isHotkeyPageActive);

  useHotkeyAction("scaleUp", () => {
    handleScaleChange(clampScale(readyScale + 0.05));
  }, isHotkeyPageActive);

  useHotkeyAction("scaleDown", () => {
    handleScaleChange(clampScale(readyScale - 0.05));
  }, isHotkeyPageActive);

  useHotkeyAction("p1ScoreUp", () => handleScoreChange("P1", 1));
  useHotkeyAction("p1ScoreDown", () => handleScoreChange("P1", -1));
  useHotkeyAction("p2ScoreUp", () => handleScoreChange("P2", 1));
  useHotkeyAction("p2ScoreDown", () => handleScoreChange("P2", -1));

  useHotkeyAction("p1AddPlayerFromDb", () =>
    setPlayerPicker({ open: true, side: "P1" }),
  );
  useHotkeyAction("p2AddPlayerFromDb", () =>
    setPlayerPicker({ open: true, side: "P2" }),
  );

  useHotkeyAction("p1ShowReset", () =>
    handleToggleVisibility("P1", "showReset"),
  );
  useHotkeyAction("p1ShowFlag", () =>
    handleToggleVisibility("P1", "showFlag"),
  );
  useHotkeyAction("p1ShowLogo", () =>
    handleToggleVisibility("P1", "showLogo"),
  );
  useHotkeyAction("p2ShowReset", () =>
    handleToggleVisibility("P2", "showReset"),
  );
  useHotkeyAction("p2ShowFlag", () =>
    handleToggleVisibility("P2", "showFlag"),
  );
  useHotkeyAction("p2ShowLogo", () =>
    handleToggleVisibility("P2", "showLogo"),
  );

  useHotkeyAction("switchSides", handleSwitchSides);
  useHotkeyAction("resetScores", handleResetScore);

  useHotkeyAction("toggleScoreboardVisibility", () => {
    if (!isWidgetScoreboardRunning || isProcessing) return;
    handleToggleWidgetVisibility();
  });

  useHotkeyAction("toggleFormatVisibility", () => {
    if (format) {
      lastFormatRef.current = format;
      handleFormatChange("");
    } else {
      handleFormatChange(lastFormatRef.current || "FT2");
    }
  });

  useHotkeyAction("gapUp", () => {
    handleSideGapChange(clampGapForMode(readyGap + 10));
  });

  useHotkeyAction("gapDown", () => {
    handleSideGapChange(clampGapForMode(readyGap - 10));
  });

  useHotkeyAction("widthUp", () => {
    handleSideWidthChange(clampSideWidth(readySideWidth + 10));
  });

  useHotkeyAction("widthDown", () => {
    handleSideWidthChange(clampSideWidth(readySideWidth - 10));
  });

  const EXTRA_TABS = [
    { id: "logo", icon: ImageIcon, label: locale.LogoLabel },
    { id: "flag", icon: Flag,      label: locale.FlagsLabel },
    ...(plateMode === "custom"
      ? [{ id: "plank", icon: ImageIcon, label: locale.PlankLabel }]
      : []),
    { id: "reset", icon: RotateCcw, label: locale.ResetTab },
    { id: "score", icon: Move, label: locale.ScoreTab },
  ];

  const renderSideControls = (side, activeTab, setActiveTab) => {
  const data = scoreboard?.[side] ?? defaultSideFor(side);
  const selectedFlag = flagOptions.find(
    (f) => f.value === normalizeFlagCode(data.flag),
  );
  const selectedLogo = logoOptions.find((l) => l.value === data.logoPath);
  const logoPreview =
    selectedLogo?.dataUrl ||
    (/^(https?:|data:|blob:)/i.test(data.logoPath || "") ? data.logoPath : "");
  const isP2 = side === "P2";

  // Блок с тегом команды
  const teamNameField = (
    <div key="teamTag" className="w-28 flex-shrink-0">
      <Field
        icon={Users}
        variant="input"
        label={
          <>
            {locale.TeamNameLabel}
            <HelpHint
              hint={locale.TeamNameHint}
              themeClasses={themeClasses}
            />
          </>
        }
        value={data.teamTag ?? ""}
        onChange={(val) => updateSide(side, { teamTag: val })}
        themeClasses={themeClasses}
        placeholder={locale.TeamTagPlaceholder}
      />
    </div>
  );

  // Блок с именем
  const nameField = (
    <div key="name" className={`flex-1 min-w-0 ${isP2 ? "pl-4" : "pr-4"}`}>
      <div className="relative min-w-0">
        <Field
          icon={User}
          variant="input"
          inputClassName="pr-9"
          label={
            <>
              {side}
              <HelpHint
                hint={locale.PlayerNameHint}
                themeClasses={themeClasses}
              />
            </>
          }
          value={data.name}
          onChange={(val) => updateSide(side, { name: val })}
          themeClasses={themeClasses}
          placeholder={locale.PlayerNamePlaceholder}
        />
        <button
          type="button"
          onClick={() => setPlayerPicker({ open: true, side })}
          title={pickerLocale?.PickParticipantButton}
          aria-label={pickerLocale?.PickParticipantButton}
          className="absolute right-1 bottom-[0.3rem] z-10 flex h-6 w-6 items-center justify-center rounded-md border border-blue-500/30 bg-blue-600/10 text-blue-500 transition-colors hover:bg-blue-600 hover:text-white"
        >
          <Plus size={12} />
        </button>
      </div>
    </div>
  );

  // Блок с кнопками +/- (они всегда идут перед счетом)
  // translate-y компенсирует высоту label у Team Name / P1-P2,
  // чтобы центры полей совпали с линией между + и -.
  const buttonsBlock = (
    <div
      key="btns"
      className="flex flex-col items-center gap-1 translate-y-[11px]"
    >
      <button
        onClick={() => handleScoreChange(side, 1)}
        className="w-7 h-7 flex items-center justify-center bg-green-600/10 text-green-500 rounded-lg border border-green-600/20 hover:bg-green-600/20 transition-colors"
      >
        <Plus size={14} />
      </button>
      <button
        onClick={() => handleScoreChange(side, -1)}
        className="w-7 h-7 flex items-center justify-center bg-red-600/10 text-red-500 rounded-lg border border-red-500/20 hover:bg-red-500/20 transition-colors"
      >
        <Minus size={14} />
      </button>
    </div>
  );

  // Блок со счетом
  const scoreBlock = (
    <ScoreValueInput
      key="pts"
      label={side}
      value={data.points ?? 0}
      onChange={(points) => updateSide(side, { points })}
    />
  );

  // Формируем строку в зависимости от стороны
  // P1: [Тег] [Имя] --- [Кнопки] [Счет]
  // P2: [Счет] [Кнопки] --- [Имя] [Тег]
  const topRow = isP2
    ? [scoreBlock, buttonsBlock, nameField, teamNameField]
    : [teamNameField, nameField, buttonsBlock, scoreBlock];

    return (
      <div
        className={`flex flex-col min-w-0 p-3 rounded-xl border gap-6 ${
          themeClasses?.tempSection || "bg-slate-800 border-slate-700"
        }`}
      >
        {/* Верхняя строка */}
        <div className="flex items-center justify-between gap-1 -mt-1.5">
          {topRow}
        </div>

        {/* Табы */}
        <TabbedSection
          tabs={EXTRA_TABS}
          activeTab={activeTab}
          onChange={setActiveTab}
          themeClasses={themeClasses}
          className="flex-1 min-h-0"
          padding="p-3"
          rounding = "rounded-[1rem]"
        >
          {(tab) =>
            tab === "logo" ? (
              <div className="flex gap-2 items-start pt-2">
                {/* Квадрат логотипа */}
                <div className="relative w-18 h-18 flex-shrink-0">
                  <div
                    className={`w-full h-full rounded-lg border flex items-center justify-center overflow-hidden ${
                      themeClasses?.field || "bg-slate-900 border-slate-700"
                    }`}
                  >
                    {logoPreview ? (
                      <img
                        src={logoPreview}
                        alt={data.logoPath}
                        className={`w-full h-full object-contain ${
                          data.showLogo !== false ? "" : "opacity-30 grayscale"
                        }`}
                      />
                    ) : (
                      <ImageIcon
                        className={data.showLogo !== false ? "text-slate-500 opacity-50" : "text-slate-700 opacity-30"}
                        size={24}
                      />
                    )}
                  </div>
                  <button
                    onClick={() => handleToggleVisibility(side, "showLogo")}
                    className={`absolute -bottom-1 -right-1 p-1 rounded-md border shadow-sm transition-colors z-10 ${
                      data.showLogo !== false
                        ? "bg-slate-700 border-slate-600 text-green-400 hover:bg-slate-600"
                        : "bg-slate-800 border-slate-700 text-slate-500 hover:bg-slate-700"
                    }`}
                    title={data.showLogo !== false ? locale.HideLogoTitle : locale.ShowLogoTitle}
                  >
                    {data.showLogo !== false ? <Eye size={12} /> : <EyeOff size={12} />}
                  </button>
                </div>

                {/* Инпуты */}
                <div className="flex flex-col gap-2 flex-1 min-w-0">
                  {logoOptions.length > 0 ? (
                    <Field
                      variant="multiselect"
                      single
                      searchable
                      label={
                        <>
                          {locale.LogoLabel}
                          <HotkeyHint
                            actionId={isP2 ? "p2ShowLogo" : "p1ShowLogo"}
                            hint={locale.LogoHint}
                            themeClasses={themeClasses}
                          />
                        </>
                      }
                      value={data.logoPath ? [data.logoPath] : []}
                      onChange={(values) =>
                        updateSide(side, { logoPath: values?.[0] ?? "" })
                      }
                      items={logoOptions}
                      locale={locale}
                      themeClasses={themeClasses}
                      height="1.9rem"
                      placeholder={locale.LogoPlaceholder}
                      maxVisible={5}
                      renderItem={(item) => (
                        <span className="flex items-center gap-2 min-w-0 flex-1">
                          {item.dataUrl && (
                            <img
                              src={item.dataUrl}
                              alt=""
                              className="w-6 h-6 object-contain rounded-sm shrink-0"
                            />
                          )}
                          <span className="truncate flex-1 min-w-0">
                            {item.label}
                          </span>
                          <span
                            role="button"
                            tabIndex={0}
                            title={locale.EditImageTitle}
                            onMouseDown={(e) => e.stopPropagation()}
                            onClick={(e) => {
                              e.stopPropagation();
                              openLogoEditor(item);
                            }}
                            className="shrink-0 p-1 rounded hover:bg-white/10 cursor-pointer"
                          >
                            <Crop size={12} />
                          </span>
                          <span
                            role="button"
                            tabIndex={0}
                            title={locale.RenameLogoTitle}
                            onMouseDown={(e) => e.stopPropagation()}
                            onClick={(e) => {
                              e.stopPropagation();
                              setLogoRename({ open: true, name: item.value });
                            }}
                            className="shrink-0 p-1 rounded hover:bg-white/10 cursor-pointer"
                          >
                            <Pencil size={12} />
                          </span>
                          <span
                            role="button"
                            tabIndex={0}
                            title={locale.DeleteLogoTitle}
                            onMouseDown={(e) => e.stopPropagation()}
                            onClick={(e) => {
                              e.stopPropagation();
                              setLogoDelete({ open: true, name: item.value });
                            }}
                            className="shrink-0 p-1 rounded text-red-400 hover:bg-red-500/10 cursor-pointer"
                          >
                            <Trash2 size={12} />
                          </span>
                        </span>
                      )}
                    />
                  ) : (
                    <Field
                      icon={Globe}
                      variant="input"
                      value={data.logoPath}
                      onChange={(val) => updateSide(side, { logoPath: val })}
                      themeClasses={themeClasses}
                      placeholder={locale.LogoPathPlaceholder}
                      height="2rem"
                    />
                  )}
                  <Field
                    variant="button"
                    icon={ImagePlus}
                    labelButton={locale.AddLogoButton}
                    height="2.1rem"
                    themeClasses={themeClasses}
                    onClick={() =>
                      setAddLogoModal({ open: true, side })
                    }
                  />
                </div>
              </div>
            ) : tab === "flag" ? (
              <div className="flex gap-2 items-start pt-2 min-w-0">
                {/* Прямоугольник флага */}
                <div className="relative w-26 h-17 flex-shrink-0">
                  <div
                    className={`w-full h-full rounded-lg border flex items-center justify-center overflow-hidden ${
                      themeClasses?.field || "bg-slate-900 border-slate-700"
                    }`}
                  >
                    {selectedFlag?.dataUrl ? (
                      <img
                        src={selectedFlag.dataUrl}
                        alt={selectedFlag.label}
                        className={`w-full h-full object-contain ${
                          data.showFlag !== false ? "" : "opacity-30 grayscale"
                        }`}
                      />
                    ) : (
                      <Flag
                        className={data.showFlag !== false ? "text-slate-500 opacity-50" : "text-slate-700 opacity-30"}
                        size={24}
                      />
                    )}
                  </div>
                  <button
                    onClick={() => handleToggleVisibility(side, "showFlag")}
                    className={`absolute -bottom-1 -right-1 p-1 rounded-md border shadow-sm transition-colors z-10 ${
                      data.showFlag !== false
                        ? "bg-slate-700 border-slate-600 text-green-400 hover:bg-slate-600"
                        : "bg-slate-800 border-slate-700 text-slate-500 hover:bg-slate-700"
                    }`}
                    title={data.showFlag !== false ? locale.HideFlagTitle : locale.ShowFlagTitle}
                  >
                    {data.showFlag !== false ? <Eye size={12} /> : <EyeOff size={12} />}
                  </button>
                </div>

                <div className="flex flex-col gap-2 flex-1 min-w-0">
                  <Field
                    variant="multiselect"
                    single
                    searchable
                    label={
                      <>
                        {locale.FlagsLabel}
                        <HotkeyHint
                          actionId={isP2 ? "p2ShowFlag" : "p1ShowFlag"}
                          hint={locale.FlagsHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    value={data.flag ? [normalizeFlagCode(data.flag)] : []}
                    onChange={(values) =>
                      updateSide(side, { flag: values?.[0] ?? "" })
                    }
                    items={flagOptions}
                    locale={locale}
                    themeClasses={themeClasses}
                    height="1.9rem"
                    placeholder={locale.FlagPlaceholder}
                    maxVisible={5}
                    renderItem={(item) => (
                      <span className="flex items-center gap-2 min-w-0">
                        {item.dataUrl && (
                          <img
                            src={item.dataUrl}
                            alt=""
                            className="w-6 h-4 object-contain rounded-sm shrink-0"
                          />
                        )}
                        <span className="truncate">{item.shortLabel ?? item.label}</span>
                      </span>
                    )}
                  />
                </div>
              </div>
            ) : tab === "plank" ? (
              <div className="flex flex-col gap-2 pt-2 min-w-0">
                {plankOptions.length > 0 && (
                  <Field
                    variant="multiselect"
                    single
                    searchable
                    label={locale.PlankLabel}
                    value={data.plateImage ? [data.plateImage] : []}
                    onChange={(values) =>
                      updateSide(side, { plateImage: values?.[0] ?? "" })
                    }
                    items={plankOptions}
                    locale={locale}
                    themeClasses={themeClasses}
                    height="1.9rem"
                    placeholder={locale.PlankPlaceholder}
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
                          title={locale.EditImageTitle}
                          onMouseDown={(e) => e.stopPropagation()}
                          onClick={(e) => {
                            e.stopPropagation();
                            openPlankEditor(item);
                          }}
                          className="shrink-0 p-1 rounded hover:bg-white/10 cursor-pointer"
                        >
                          <Crop size={12} />
                        </span>
                        <span
                          role="button"
                          tabIndex={0}
                          title={locale.RenamePlankTitle}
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
                          title={locale.DeletePlankTitle}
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
                )}

                <Field
                  variant="button"
                  icon={ImagePlus}
                  labelButton={locale.AddPlankButton}
                  height="2.1rem"
                  themeClasses={themeClasses}
                  onClick={() => setAddPlankModal({ open: true, side })}
                />
              </div>
            ) : tab === "reset" ? (
              <div className="flex gap-2 items-start pt-2">
                <div className="relative w-18 h-18 flex-shrink-0">
                  <div
                    className={`w-full h-full rounded-lg border flex items-center justify-center overflow-hidden ${
                      data.showReset === true ? "" : "opacity-30"
                    } ${themeClasses?.field || "bg-slate-900 border-slate-700"}`}
                  >
                    <ResetIconPreview
                      value={data.resetIcon ?? ""}
                      iconData={data.resetIconData ?? ""}
                      customIcons={iconOptions}
                      size={30}
                    />
                  </div>
                  <button
                    onClick={() => handleToggleVisibility(side, "showReset")}
                    className={`absolute -bottom-1 -right-1 p-1 rounded-md border shadow-sm transition-colors z-10 ${
                      data.showReset === true
                        ? "bg-slate-700 border-slate-600 text-green-400 hover:bg-slate-600"
                        : "bg-slate-800 border-slate-700 text-slate-500 hover:bg-slate-700"
                    }`}
                    title={
                      data.showReset === true
                        ? locale.HideResetTitle
                        : locale.ShowResetTitle
                    }
                  >
                    {data.showReset === true ? (
                      <Eye size={12} />
                    ) : (
                      <EyeOff size={12} />
                    )}
                  </button>
                </div>

                <div className="flex flex-col gap-2 flex-1 min-w-0">
                  <ResetIconPicker
                    value={data.resetIcon ?? ""}
                    iconData={data.resetIconData ?? ""}
                    customIcons={iconOptions}
                    onChange={({ icon, iconData }) =>
                      updateSide(side, {
                        resetIcon: icon,
                        resetIconData: iconData,
                      })
                    }
                    onEditCustom={openIconEditor}
                    onRenameCustom={(item) =>
                      setIconRename({ open: true, name: item.value })
                    }
                    onDeleteCustom={(item) =>
                      setIconDelete({ open: true, name: item.value })
                    }
                    locale={locale}
                    themeClasses={themeClasses}
                  />

                  <div className="flex flex-row items-end gap-2 w-full">
                    <div className="flex flex-col gap-1 shrink-0">
                      <span
                        className={`text-center text-[10px] font-black uppercase italic px-1 ${themeClasses.label}`}
                      >
                        {locale.ResetIconScaleLabel}
                      </span>
                      <CompactStepper
                        value={clampResetIconScale(data.resetIconScale ?? 1)}
                        min={0.5}
                        max={2.5}
                        step={0.05}
                        onChange={(value) =>
                          updateSide(side, {
                            resetIconScale: clampResetIconScale(value),
                          })
                        }
                        formatValue={(value) => `${Number(value).toFixed(2)}×`}
                        resetValue={1}
                        resetLabel={locale.ScoreOffsetReset}
                        themeClasses={themeClasses}
                      />
                    </div>

                    <div className="flex-1 min-w-0">
                      <Field
                        variant="button"
                        icon={ImagePlus}
                        labelButton={locale.AddButton}
                        height="2.1rem"
                        themeClasses={themeClasses}
                        onClick={() => setAddIconModal({ open: true, side })}
                      />
                    </div>
                  </div>
                </div>
              </div>
            ) : tab === "score" ? (
              <div className="flex flex-col gap-2 pt-2 w-full">
                <div className="flex flex-row items-start gap-3 w-full">
                  <div className="flex-shrink-0">
                    <ScoreOffsetPad
                      x={data.scoreOffsetX ?? 0}
                      y={data.scoreOffsetY ?? 0}
                      max={100}
                      themeClasses={themeClasses}
                      resetLabel={locale.ScoreOffsetReset}
                      onChange={(x, y) =>
                        updateSide(side, {
                          scoreOffsetX: x,
                          scoreOffsetY: y,
                        })
                      }
                    />
                  </div>

                  <div className="flex flex-col gap-2 flex-1 min-w-0">
                    <Field
                      variant="combobox"
                      label={locale.FontLabel}
                      labelClassName="text-center"
                      value={fontFamily}
                      onChange={handleFontFamilyChange}
                      items={fontOptions}
                      themeClasses={themeClasses}
                      height="1.9rem"
                    />

                    <div className="flex flex-row items-start gap-2 w-full">
                      <div className="flex flex-col gap-1 items-center flex-1 min-w-0">
                        <span
                          className={`text-[10px] font-black uppercase italic text-center ${themeClasses.label}`}
                        >
                          {locale.MainFontSizeLabel}
                        </span>
                        <CompactStepper
                          value={clampMainFontSize(mainFontSize)}
                          min={10}
                          max={72}
                          step={1}
                          onChange={handleMainFontSizeChange}
                          formatValue={(value) => `${Math.round(value)}px`}
                          resetValue={24}
                          resetLabel={locale.ScoreOffsetReset}
                          themeClasses={themeClasses}
                        />
                      </div>

                      <div className="flex flex-col gap-1 items-center flex-1 min-w-0">
                        <span
                          className={`text-[10px] font-black uppercase italic text-center ${themeClasses.label}`}
                        >
                          {locale.ScoreFontSizeLabel}
                        </span>
                        <CompactStepper
                          value={clampScoreFontSize(data.scoreFontSize ?? 28)}
                          min={16}
                          max={72}
                          step={1}
                          onChange={(value) =>
                            updateSide(side, {
                              scoreFontSize: clampScoreFontSize(value),
                            })
                          }
                          formatValue={(value) => `${Math.round(value)}px`}
                          resetValue={28}
                          resetLabel={locale.ScoreOffsetReset}
                          themeClasses={themeClasses}
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            ) : null
          }
        </TabbedSection>
      </div>
    );
  };

  const rangeTabs = [
    {
      id: "scale",
      label: locale.ScaleTab,
      min: scaleMin,
      max: scaleMax,
      step: SCALE_STEP,
      value: readyScale,
      onChange: handleScaleChange,
      resetValue: Math.min(1.0, scaleMax),
      formatValue: (value) => `${parseFloat(value).toFixed(2)}×`,
      rangeMinIcon: Minus,
      rangeMaxIcon: Plus,
    },
    {
      id: "gap",
      label: seamlessPlates ? locale.CenterPlateWidthTab : locale.GapTab,
      min: seamlessPlates ? 60 : 100,
      max: 900,
      step: 10,
      value: readyGap,
      onChange: handleSideGapChange,
      resetValue: 480,
      formatValue: (value) => `${Math.round(parseFloat(value))}px`,
      rangeMinIcon: Minus,
      rangeMaxIcon: Plus,
    },
    {
      id: "sideWidth",
      label: locale.PlateWidthTab,
      min: 200,
      max: 1920,
      step: 10,
      value: readySideWidth,
      onChange: handleSideWidthChange,
      resetValue: 460,
      formatValue: (value) => `${Math.round(parseFloat(value))}px`,
      rangeMinIcon: Minus,
      rangeMaxIcon: Plus,
    },
  ];

  return (
    <PanelTemplate themeClasses={themeClasses}>
      <div className="flex flex-col gap-4 flex-1 min-h-0 w-full">
        <div className="col-span-16 min-h-0 flex flex-col gap-4 h-full">
          {/* Превью (Iframe) */}
          <div
            ref={previewContainerRef}
            className={`relative w-full flex-1 min-h-[9.5rem] overflow-hidden rounded-[0.5rem] ${themeClasses.button}`}
          >
            {isWidgetScoreboardRunning && (
              <div className="absolute bottom-14 left-3 z-20 w-auto max-w-[calc(100%-1.5rem)] translate-y-[8px]">
                <div className={`flex flex-col gap-0.5 rounded-xl border px-2 py-0.5 ${themeClasses.solidField || themeClasses.field}`}>
                  <span className="flex w-full items-center justify-center text-[10px] font-black uppercase italic">
                    {locale.WidgetSizeLabel}
                    <HelpHint
                      title={locale.WidgetSizeLabel}
                      text={locale.PreviewZoomHint}
                      themeClasses={themeClasses}
                      iconSize={12}
                    />
                  </span>

                  <div className="flex flex-nowrap items-center gap-1 whitespace-nowrap">
                    <div className="w-52">
                      <Field
                        variant="select"
                        value={previewResolution.value}
                        onChange={(value) => {
                          resetPreviewTransform();
                          handlePreviewResolutionChange(value);
                        }}
                        items={PREVIEW_RESOLUTIONS.map(({ value, label }) => ({
                          value,
                          label,
                        }))}
                        themeClasses={{
                          ...themeClasses,
                          field: themeClasses.solidField || themeClasses.field,
                        }}
                        height="1.6rem"
                      />
                    </div>
                    <button
                      type="button"
                      onClick={resetPreviewTransform}
                      title={locale.PreviewZoomReset}
                      aria-label={locale.PreviewZoomReset}
                      className={`flex h-[1.6rem] w-[1.6rem] shrink-0 items-center justify-center rounded-lg border transition-colors hover:bg-white/10 ${
                        themeClasses.solidField || themeClasses.field
                      }`}
                    >
                      <RotateCcw size={12} />
                    </button>
                  </div>
                </div>
              </div>
            )}

            {!isWidgetScoreboardRunning && (
              <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 z-0 pointer-events-none flex flex-col gap-2 w-80">
                <EmptyState
                  icon={Swords}
                  title={locale.WidgetNotRunning}
                  description={locale.ClickStartDescription}
                />
              </div>
            )}

            {isWidgetScoreboardRunning && scoreboardUrl && (
              <>
                <div className="absolute inset-0 flex items-start justify-center overflow-hidden">
                  <div
                    className="relative overflow-hidden rounded-[0.5rem] border border-white/15"
                    style={{
                      ...PREVIEW_BACKDROP_STYLE,
                      width: previewResolution.width,
                      height: previewResolution.height,
                      flex: "0 0 auto",
                      transform: `translate(${previewPan.x}px, ${previewPan.y}px) scale(${previewScale * previewZoom})`,
                      transformOrigin: "top center",
                    }}
                  >
                    <iframe
                      src={previewIframeUrl}
                      ref={iframeRef_WidgetScoreboard}
                      className="absolute inset-0 w-full h-full border-0 select-none"
                      title="Scoreboard"
                      allowtransparency="true"
                      draggable={false}
                      onLoad={() => setIframeLoaded(true)}
                      style={{ background: "transparent", userSelect: "none" }}
                    />
                  </div>
                </div>

                <div
                  ref={previewOverlayRef}
                  onPointerDown={handlePreviewPointerDown}
                  onPointerMove={handlePreviewPointerMove}
                  onPointerUp={handlePreviewPointerUp}
                  onPointerCancel={handlePreviewPointerUp}
                  className="absolute inset-0 z-[5] touch-none cursor-grab active:cursor-grabbing"
                />

                <div className={`absolute bottom-4 left-3 z-10 flex flex-row items-center gap-2 translate-y-[8px] ${
                  seamlessPlates ? "right-[28rem]" : "right-[22rem]"
                }`}>
                  <div className="w-72 shrink-0">
                    <Field
                      variant="copy"
                      icon={Link2}
                      iconHint={locale.LinkOfWidgetHint}
                      value={scoreboardUrl}
                      height="2rem"
                      solid
                      themeClasses={themeClasses}
                    />
                  </div>

                  {settingsPanelUrl && (
                    <div className="w-auto min-w-0 max-w-[18rem] shrink">
                      <div
                        role="link"
                        tabIndex={0}
                        onClick={() => OpenURL(settingsPanelUrl)}
                        onKeyDown={(event) => {
                          if (event.key === "Enter" || event.key === " ") {
                            event.preventDefault();
                            OpenURL(settingsPanelUrl);
                          }
                        }}
                        style={{ height: "2rem" }}
                        className={`relative flex cursor-pointer items-center rounded-xl border px-3 font-mono text-xs font-bold transition-colors ${
                          theme === "dark"
                            ? "bg-amber-500/10 border-amber-500/30 text-amber-400 hover:bg-amber-500/15"
                            : "bg-amber-50 border-amber-200 text-amber-700 hover:bg-amber-100"
                        }`}
                      >
                        <div className="flex w-full min-w-0 items-center gap-2">
                          <span
                            className="flex shrink-0 items-center"
                            onClick={(event) => event.stopPropagation()}
                          >
                            <ShieldCog size={14} className="shrink-0" />
                            <HelpHint
                              hint={locale.SettingsPanelLinkHint}
                              themeClasses={themeClasses}
                              className="ml-1 translate-y-[1px]"
                            />
                          </span>

                          <span className="min-w-0 flex-1 truncate text-center text-xs font-mono font-bold leading-none select-text">
                            {settingsPanelUrl}
                          </span>

                          <span
                            className="shrink-0"
                            onClick={(event) => event.stopPropagation()}
                          >
                            <CopyButton
                              text={settingsPanelUrl}
                              themeClasses={themeClasses}
                            />
                          </span>
                        </div>
                      </div>
                    </div>
                  )}
                </div>

                <div className={`absolute bottom-4 right-4 z-10 translate-y-[8px] ${
                  seamlessPlates ? "w-[26rem]" : "w-80"
                }`}>
                  <TabbedRange
                    tabs={rangeTabs}
                    activeTab={activeRangeTab}
                    onChangeTab={setActiveRangeTab}
                    themeClasses={themeClasses}
                  />
                </div>

              </>
            )}

            {!iframeLoaded && isWidgetScoreboardRunning && scoreboardUrl && (
              <div className="absolute inset-0 flex items-center rounded-[0.5rem] justify-center z-20 bg-slate-900/80 backdrop-blur-sm">
                <EmptyState
                  icon={Loader2}
                  title={locale.LoadScoreboard}
                  description={locale.FetchData}
                />
              </div>
            )}

          </div>

          {/* Игроки: P1 — центр — P2 */}
          <div className="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] gap-3 items-start shrink-0 min-w-0">
            {/* Левая сторона (P1) */}
            {renderSideControls("P1", activeTabP1, setActiveTabP1)}

            {/* Центр (Настройки матча) */}
            <div className="flex flex-col gap-2 items-center w-[18rem]">
              {/* Слот + формат */}
              <div className="w-full flex flex-row gap-1 items-start">
                <div className="flex-1 min-w-0">
                  <Field
                    variant="multiselect"
                    single
                    label={
                      <>
                        {locale.SlotLabel}
                        <HotkeyHint
                          actionId="widgetNextSlot"
                          hint={locale.SlotHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    icon={Boxes}
                    value={[String(activeScoreboardSlot)]}
                    onChange={(values) =>
                      selectWidgetSlot?.(
                        "scoreboard",
                        Number(values?.[0] ?? 0),
                      )
                    }
                    items={scoreboardSlotItems}
                    locale={locale}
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
                          title={locale.RenameSlotTitle}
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
                          title={locale.ResetSlotTitle}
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
                </div>

                <div className="w-[8rem] shrink-0">
                  <Field
                    variant="multiselect"
                    single
                    searchable
                    icon={Swords}
                    label={
                      <>
                        {locale.Format}
                        <HotkeyHint
                          actionId="toggleFormatVisibility"
                          hint={locale.FormatHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    value={[format]}
                    onChange={handleFormatChange}
                    items={scoreboardFormatOptions}
                    locale={locale}
                    themeClasses={themeClasses}
                    height="1.9rem"
                    placeholder={locale.FormatPlaceholder}
                  />
                </div>
              </div>

              {/* Title Event + тема */}
              <div className="w-full flex flex-row gap-1 items-end">
                <div className="flex-1 min-w-0">
                  <Field
                    variant="input"
                    label={locale.TitleEventLabel}
                    value={titleMatch}
                    onChange={handleTitleChange}
                    themeClasses={themeClasses}
                    icon={Trophy}
                    height="1.9rem"
                    placeholder={locale.TitleEventPlaceholder}
                  />
                </div>
                <div className="w-[8.5rem] shrink-0">
                  <Field
                    variant="select"
                    label={
                      <>
                        {locale.ListOfThemes}
                        <HotkeyHint
                          actionId="widgetNextTheme"
                          hint={locale.ThemeHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    icon={Paintbrush}
                    onChange={handleThemeChange}
                    value={themeScoreboard}
                    disabled={plateMode === "custom"}
                    themeClasses={themeClasses}
                    items={themeOptions}
                    height="1.9rem"
                  />
                </div>
              </div>

              {/* Кнопки сторон + режим плашек */}
              <div className="w-full flex flex-row items-end gap-1">
                <div className="flex flex-1 min-w-0 flex-row items-end justify-center gap-1">
                  <div className="flex flex-col items-center gap-0.5 shrink-0">
                    <HotkeyHint
                      actionId="switchSides"
                      hint={locale.SwitchSidesHint}
                      themeClasses={themeClasses}
                      className=""
                    />
                    <button
                      type="button"
                      onClick={handleSwitchSides}
                      style={{ height: "1.9rem" }}
                      className={`w-9 shrink-0 flex items-center justify-center rounded-xl border text-xs font-black uppercase italic ${themeClasses.button}`}
                      title={locale.SwitchSidesTitle}
                    >
                      <ArrowLeftRight size={16} className="text-blue-500" />
                    </button>
                  </div>
                  <div className="flex flex-col items-center gap-0.5 shrink-0">
                    <HotkeyHint
                      actionId="resetScores"
                      hint={locale.ResetScoreHint}
                      themeClasses={themeClasses}
                      className=""
                    />
                    <button
                      type="button"
                      onClick={handleResetScore}
                      style={{ height: "1.9rem" }}
                      className={`w-9 shrink-0 flex items-center justify-center rounded-xl border text-xs font-black uppercase italic ${themeClasses.button}`}
                      title={locale.ResetScoreTitle}
                    >
                      <RotateCcw size={16} className="text-blue-500" />
                    </button>
                  </div>
                </div>

                <div className="w-[11rem] shrink-0">
                  <ToggleSwitch
                    label={
                      <>
                        {locale.PlateModeLabel}
                        <HelpHint
                          hint={locale.PlateModeHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    value={plateMode}
                    options={[
                      {
                        value: "builtin",
                        label: locale.BuiltInMode,
                        icon: Layers,
                      },
                      {
                        value: "custom",
                        label: locale.CustomMode,
                        icon: ImageIcon,
                      },
                    ]}
                    color="amber"
                    compact
                    solid
                    bare
                    themeClasses={themeClasses}
                    onChange={handlePlateModeChange}
                  />
                </div>
              </div>

              {/* Start / Stop + visibility */}
              <div className="w-full mt-2 flex items-stretch justify-center gap-2">
                <ActionButton
                  icon={isWidgetScoreboardRunning ? Square : Play}
                  loading={isProcessing}
                  disabled={
                    isWidgetScoreboardRunning ? isStopDisabled : isStartDisabled
                  }
                  className={`${getButtonStyle} flex-1`}
                  iconClassName="fill-white"
                  onClick={handleWidgetScoreboardToggle}
                >
                  {isWidgetScoreboardRunning ? locale.Stop : locale.Start}
                </ActionButton>

                <button
                  type="button"
                  onClick={handleToggleWidgetVisibility}
                  disabled={!isWidgetScoreboardRunning || isProcessing}
                  title={visibilityTitle}
                  aria-label={visibilityTitle}
                  className={`flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl border transition-colors disabled:cursor-not-allowed disabled:opacity-40 ${
                    hidden
                      ? "bg-slate-800 border-slate-700 text-slate-500 hover:bg-slate-700"
                      : "bg-slate-700 border-slate-600 text-green-400 hover:bg-slate-600"
                  }`}
                >
                  {hidden ? <EyeOff size={20} /> : <Eye size={20} />}
                </button>
              </div>

            </div>

            {/* Правая сторона (P2) */}
            {renderSideControls("P2", activeTabP2, setActiveTabP2)}
          </div>
          
        </div>
      </div>

      <AddLogoModal
        isOpen={addLogoModal.open}
        onClose={() => setAddLogoModal({ open: false, side: null })}
        onAdded={async (info) => {
          if (addLogoModal.side && info?.name) {
            updateSide(addLogoModal.side, { logoPath: info.name });
          }
          await reloadLogos();
        }}
        themeClasses={themeClasses}
        locale={locale}
      />

      <AddPlankModal
        isOpen={addPlankModal.open}
        onClose={() => setAddPlankModal({ open: false, side: null })}
        onAdded={async (info) => {
          if (addPlankModal.side && info?.name) {
            updateSide(addPlankModal.side, { plateImage: info.name });
          }
          await reloadPlanks();
        }}
        themeClasses={themeClasses}
        locale={locale}
        recommendedWidth={460}
        recommendedHeight={64}
      />

      <AddIconModal
        isOpen={addIconModal.open}
        onClose={() => setAddIconModal({ open: false, side: null })}
        onAdded={async (info) => {
          if (addIconModal.side && info?.name) {
            updateSide(addIconModal.side, {
              resetIcon: info.name,
              resetIconData: "",
            });
          }
          await reloadIcons();
        }}
        themeClasses={themeClasses}
        locale={locale}
      />

      <PromptModal
        isOpen={slotRename.open}
        onClose={() => setSlotRename({ open: false, index: null })}
        onConfirm={handleRenameSlot}
        title={locale.RenameSlotModalTitle}
        label={locale.SlotNameLabel}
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
            : `${locale.SlotLabel} ${slotRename.index + 1}`
        }
        resetLabel={locale.ResetSlotNameButton}
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={slotReset.open}
        onClose={() => setSlotReset({ open: false, index: null })}
        onConfirm={handleResetSlot}
        title={locale.ResetSlotModalTitle}
        message={
          (() => {
            const parts = locale.ResetSlotModalMessage.split("%v");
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
        confirmLabel={locale.ResetSlotConfirmButton}
        icon={RotateCcw}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <ImageCropModal
        isOpen={logoEdit.open}
        imageSrc={logoEdit.dataUrl}
        aspectRatio={1}
        outputWidth={256}
        outputHeight={256}
        title={locale.EditImageTitle}
        onClose={() => setLogoEdit({ open: false, name: null, dataUrl: "" })}
        onApply={handleEditLogoApply}
        themeClasses={themeClasses}
        locale={locale}
      />

      <ImageCropModal
        isOpen={plankEdit.open}
        imageSrc={plankEdit.dataUrl}
        aspectRatio={460 / 64}
        outputWidth={460}
        outputHeight={64}
        title={locale.EditImageTitle}
        onClose={() => setPlankEdit({ open: false, name: null, dataUrl: "" })}
        onApply={handleEditPlankApply}
        themeClasses={themeClasses}
        locale={locale}
      />

      <ImageCropModal
        isOpen={iconEdit.open}
        imageSrc={iconEdit.dataUrl}
        aspectRatio={1}
        outputWidth={256}
        outputHeight={256}
        title={locale.EditImageTitle}
        onClose={() => setIconEdit({ open: false, name: null, dataUrl: "" })}
        onApply={handleEditIconApply}
        themeClasses={themeClasses}
        locale={locale}
      />

      <ConfirmModal
        isOpen={iconDelete.open}
        onClose={() => setIconDelete({ open: false, name: null })}
        onConfirm={handleDeleteIcon}
        loading={iconPending}
        title={locale.DeleteIconModalTitle}
        message={
          (() => {
            const parts = locale.DeleteIconModalMessage.split("%v");
            return (
              <>
                {parts[0]}
                <span className="text-red-500 font-black italic">
                  {iconDelete.name}
                </span>
                {parts[1]}
              </>
            );
          })()
        }
        confirmLabel={locale.DeleteIconConfirmButton}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <PromptModal
        isOpen={iconRename.open}
        onClose={() => setIconRename({ open: false, name: null })}
        onConfirm={(newName) => handleRenameIcon(iconRename.name, newName)}
        loading={iconPending}
        title={locale.RenameIconModalTitle}
        label={locale.FileNameLabel}
        defaultValue={stripLogoExtension(iconRename.name)}
        confirmLabel={locale.SaveButton}
        validate={(value) =>
          value.trim() ? null : locale.NameCannotBeEmpty
        }
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ValidationModal
        isOpen={!!iconError}
        onClose={() => setIconError("")}
        message={iconError}
        locale={{ ErrorFillParams: locale.ErrorTitle, OkButtonLabel: locale.OkButtonLabel }}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={logoDelete.open}
        onClose={() => setLogoDelete({ open: false, name: null })}
        onConfirm={handleDeleteLogo}
        loading={logoPending}
        title={locale.DeleteLogoModalTitle}
        message={
          (() => {
            const parts = locale.DeleteLogoModalMessage.split("%v");
            return (
              <>
                {parts[0]}
                <span className="text-red-500 font-black italic">
                  {logoDelete.name}
                </span>
                {parts[1]}
              </>
            );
          })()
        }
        confirmLabel={locale.DeleteLogoConfirmButton}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <PromptModal
        isOpen={logoRename.open}
        onClose={() => setLogoRename({ open: false, name: null })}
        onConfirm={(newName) => handleRenameLogo(logoRename.name, newName)}
        loading={logoPending}
        title={locale.RenameLogoModalTitle}
        label={locale.FileNameLabel}
        defaultValue={stripLogoExtension(logoRename.name)}
        confirmLabel={locale.SaveButton}
        validate={(value) =>
          value.trim() ? null : locale.NameCannotBeEmpty
        }
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={plankDelete.open}
        onClose={() => setPlankDelete({ open: false, name: null })}
        onConfirm={handleDeletePlank}
        loading={plankPending}
        title={locale.DeletePlankModalTitle}
        message={
          (() => {
            const parts = locale.DeletePlankModalMessage.split("%v");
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
        confirmLabel={locale.DeletePlankConfirmButton}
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
        title={locale.RenamePlankModalTitle}
        label={locale.FileNameLabel}
        defaultValue={stripLogoExtension(plankRename.name)}
        confirmLabel={locale.SaveButton}
        validate={(value) =>
          value.trim() ? null : locale.NameCannotBeEmpty
        }
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ValidationModal
        isOpen={!!plankError}
        onClose={() => setPlankError("")}
        message={plankError}
        locale={{ ErrorFillParams: locale.ErrorTitle, OkButtonLabel: locale.OkButtonLabel }}
        themeClasses={themeClasses}
      />

      <ValidationModal
        isOpen={!!logoError}
        onClose={() => setLogoError("")}
        message={logoError}
        locale={{ ErrorFillParams: locale.ErrorTitle, OkButtonLabel: locale.OkButtonLabel }}
        themeClasses={themeClasses}
      />

      <ElectronicQueueParticipantPickerModal
        isOpen={playerPicker.open}
        onClose={() => setPlayerPicker({ open: false, side: null })}
        onSelect={handlePlayerPicked}
        locale={pickerLocale}
        themeClasses={themeClasses}
      />
    </PanelTemplate>
  );
};

export default WidgetScoreboardPlate;