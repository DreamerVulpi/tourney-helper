import React, {
  useCallback,
  useState,
  useMemo,
  useRef,
  useEffect,
} from "react";
import {
  Globe,
  Paintbrush,
  Square,
  Play,
  List,
  GitGraph,
  ZoomIn,
  Layers,
  Trophy,
  GitBranch,
  GitFork,
  Loader2,
  AlertCircle,
  RefreshCw,
  Hash,
  Link2,
  Boxes,
  Pencil,
  RotateCcw,
  ShieldCog,
} from "lucide-react";
import PanelTemplate from "../components/layout/PanelTemplate.jsx";
import { getLaunchButtonStyle } from "../utils/themeClasses.jsx";
import { Field } from "../components/ui/Field.jsx";
import { HotkeyHint } from "../components/ui/HotkeyHint.jsx";
import { ButtonFooter } from "../components/ui/ButtonFooter.jsx";
import { ActionButton } from "../components/ui/ActionButton.jsx";
import { useStartToggle } from "../hooks/WidgetBracketPanel/useStartToggle.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import { useGetListThemes } from "../hooks/WidgetBracketPanel/useGetListThemes.jsx";
import { EmptyState } from "../components/ui/EmptyState.jsx";
import { CopyButton } from "../components/ui/CopyButton.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import PromptModal from "../components/modals/PromptModal.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import { MessageBox } from "../components/modals/MessageBox.jsx";
import { ValidateTournamentURL, ParseTournamentURLForWidget, OpenURL } from "../../wailsjs/go/application/App.js"
import { debounce } from "../utils/debounce.jsx";
import { UrlValidationMessage } from "../hooks/App/useValidationUrl.jsx";
import { useThemeClasses } from "../hooks/App/useThemeClasses"
import { useHotkeyAction } from "../hooks/App/useHotkeys.jsx";
import { getThemeClasses } from "../utils/themeClasses";
import { useAppStore } from "../store/useAppStore";

const clampScale = (s) => {
  const n = parseFloat(s);
  if (!Number.isFinite(n) || n <= 0) return 1.0;
  return Math.max(0.5, Math.min(2.0, n));
};

// Все флаги передаём явно (0/1). Это делает инициализацию виджета
// детерминированной и не зависит от localStorage браузера.
const buildBracketURL = (
  baseUrl,
  bracketId,
  {
    theme,
    lang,
    clearBackground,
    hideStages,
    bracketMode,
    autoRefresh,
    showMatchIdentifier,
    preview = false,
    cacheBust = false,
  },
) => {
  if (!baseUrl || !bracketId) return "";

  const params = new URLSearchParams();
  params.set("theme", theme || "StartGG");
  if (lang) params.set("lang", lang);
  if (preview) params.set("preview", "1");

  params.set("transparent", clearBackground ? "1" : "0");
  params.set("hideRounds", hideStages ? "1" : "0");
  params.set("bracketMode", bracketMode || "all");
  params.set("autoRefresh", autoRefresh ? "1" : "0");
  params.set("showMatchIdentifier", showMatchIdentifier ? "1" : "0");

  if (cacheBust) params.set("_ts", String(Date.now()));

  return `${baseUrl}/widgets/bracket/${bracketId}?${params.toString()}`;
};

function StartHint({ hint, onClose, theme }) {
  const [rect, setRect] = useState(null);

  useEffect(() => {
    if (!hint) {
      setRect(null);
      return;
    }

    const selector = `[data-hint="${hint.target}"]`;
    const update = () => {
      const el = document.querySelector(selector);
      if (!el) {
        setRect(null);
        return;
      }
      const r = el.getBoundingClientRect();
      setRect({
        left: r.left,
        top: r.top,
        right: r.right,
        bottom: r.bottom,
        width: r.width,
        height: r.height,
      });
    };

    const target = document.querySelector(selector);
    target?.classList.add("start-hint-target");
    target?.scrollIntoView?.({ block: "nearest", inline: "nearest", behavior: "smooth" });
    update();

    window.addEventListener("resize", update);
    window.addEventListener("scroll", update, true);
    const timer = setTimeout(onClose, 5000);
    const onKeyDown = (event) => {
      if (event.key === "Escape") onClose();
    };
    const onMouseDown = (event) => {
      if (event.target.closest?.(".start-hint")) return;
      onClose();
    };
    window.addEventListener("keydown", onKeyDown);
    document.addEventListener("mousedown", onMouseDown, true);

    return () => {
      clearTimeout(timer);
      window.removeEventListener("resize", update);
      window.removeEventListener("scroll", update, true);
      window.removeEventListener("keydown", onKeyDown);
      document.removeEventListener("mousedown", onMouseDown, true);
      document.querySelector(selector)?.classList.remove("start-hint-target");
    };
  }, [hint, onClose]);

  if (!hint || !rect) return null;

  const dark = theme === "dark";
  const bubbleClass = dark
    ? "border-amber-500/40 bg-[#111111] text-amber-100"
    : "border-amber-300 bg-white text-amber-800";
  const arrowBg = dark ? "bg-[#111111]" : "bg-white";
  const arrowBorder = dark ? "border-amber-500/40" : "border-amber-300";

  let style;
  let arrowClass;
  if (hint.position === "right") {
    style = {
      left: rect.right + 12,
      top: rect.top + rect.height / 2,
      transform: "translateY(-50%)",
    };
    arrowClass = "-left-[6px] top-1/2 -translate-y-1/2 border-t-0 border-r-0";
  } else if (hint.position === "left") {
    style = {
      left: rect.left - 12,
      top: rect.top + rect.height / 2,
      transform: "translate(-100%, -50%)",
    };
    arrowClass = "-right-[6px] top-1/2 -translate-y-1/2 border-b-0 border-l-0";
  } else {
    style = {
      left: rect.left + rect.width / 2,
      top: rect.bottom + 12,
      transform: "translateX(-50%)",
    };
    arrowClass = "-top-[6px] left-1/2 -translate-x-1/2 border-b-0 border-r-0";
  }

  return (
    <div
      role="status"
      className={`start-hint fixed z-[100] max-w-xs rounded-xl border px-4 py-3 text-xs font-bold leading-relaxed shadow-2xl ${bubbleClass}`}
      style={style}
    >
      <span
        className={`absolute h-3 w-3 rotate-45 border ${arrowBorder} ${arrowBg} ${arrowClass}`}
      />
      <span className="relative">{hint.message}</span>
    </div>
  );
}

const WidgetBracketPanel = ({
  locale,
  updateConfig,
  selectWidgetSlot,
  renameWidgetSlot,
  resetWidgetSlot,
  isProcessing,
  setIsProcessingWB,
  isWidgetBracketRunning,
  setIsWidgetBracketRunning,
  iframeRef_WidgetBracket,
  urlValidation,
  setURLValidation,
}) => {
     // ---- store ----
  const theme          = useAppStore((s) => s.theme);
  const lang           = useAppStore((s) => s.lang);
  const widgetBaseUrl  = useAppStore((s) => s.widgetBaseUrl);
  const setStatusWidgetBracket = useAppStore((s) => s.setStatusWidgetBracket);
  const activeTab = useAppStore((s) => s.activeTab);
  const isHotkeyPageActive = activeTab === "widgetBracket";
  
  // ---- производные ----
  const themeClasses = useThemeClasses(getThemeClasses);
  
  const widgets = useAppStore((s) => s.widgets);
  const bracket = widgets?.bracket;

  const activeBracketSlot = widgets?.activeBracketSlot ?? 0;
  const bracketSlotNames = widgets?.bracketSlotNames ?? [];
  const slotDisplayName = (index) => {
    const stored = String(bracketSlotNames[index] ?? "").trim();
    const fallback = `Slot ${index + 1}`;
    if (!stored || stored === fallback) {
      return `${locale.SlotLabel} ${index + 1}`;
    }
    return stored;
  };
  const bracketSlotItems = useMemo(
    () =>
      Array.from({ length: 5 }, (_, index) => ({
        value: String(index),
        label: slotDisplayName(index),
      })),
    [bracketSlotNames, locale.SlotLabel],
  );

  const urlToTournament = bracket?.urlToTournament ?? "";
  const bracketId       = bracket?.bracketId       ?? "";
  const themeBracket    = bracket?.theme           ?? "StartGG";

  const themeOptions = useGetListThemes();

  const [iframeLoaded, setIframeLoaded] = useState(false);
  const [bracketScale, setBracketScale] = useState(1.0);
  const [playerPathActive, setPlayerPathActive] = useState(false);
  const [slotRename, setSlotRename] = useState({ open: false, index: null });
  const [slotReset, setSlotReset] = useState({ open: false, index: null });
  const [platformMismatchOpen, setPlatformMismatchOpen] = useState(false);
  const [startHint, setStartHint] = useState(null);
  const closeStartHint = useCallback(() => setStartHint(null), []);

  const clearBackground = true;
  const hideStages      = bracket?.hideStages      ?? false;
  const bracketMode     = bracket?.bracketMode     ?? "all";
  const autoRefresh     = bracket?.autoRefresh     ?? false;
  const showMatchIdentifier = bracket?.showMatchIdentifier ?? false;

  const settings = useAppStore((s) => s.settings);
  const rawBracketWidgetLanguage = String(
    settings?.BracketWidgetLanguage ?? settings?.bracketWidgetLanguage ?? "",
  ).toUpperCase();
  const bracketWidgetLanguage = ["EN", "RU"].includes(rawBracketWidgetLanguage)
    ? rawBracketWidgetLanguage
    : "";
  const widgetLang = bracketWidgetLanguage || lang;
  const selections = settings?.integrationsSelections || {};
  const authorizations = useAppStore((s) => s.authorizations);
  const hasAuthorizedTournamentClient = useMemo(
    () =>
      ["startgg", "challonge"].some((platform) =>
        (authorizations?.[platform]?.slots || []).some(
          (slot) => slot?.status === "authorized",
        ),
      ),
    [authorizations],
  );

  const bracketRef = selections?.widgetBracket?.tourney?.[0] ?? null;
  const bracketPlatform = bracketRef?.split(":")[0] || "startgg";
  const isChallonge = bracketPlatform === "challonge";
  const isPlatformMismatch =
    urlValidation.valid === true &&
    !!urlValidation.platform &&
    urlValidation.platform !== bracketPlatform;

  const handleWidgetBracketToggle = useStartToggle(
    isWidgetBracketRunning,
    setIsWidgetBracketRunning,
    isProcessing,
    setIsProcessingWB,
    setStatusWidgetBracket,
    { ref: bracketRef, authorizations, widgets },
  );

  const requestWidgetBracketToggle = useCallback(() => {
    if (!isWidgetBracketRunning && isPlatformMismatch) {
      setPlatformMismatchOpen(true);
      return;
    }
    handleWidgetBracketToggle();
  }, [handleWidgetBracketToggle, isPlatformMismatch, isWidgetBracketRunning]);

  const handleRenameSlot = useCallback(
    (newName) => {
      if (slotRename.index === null) return;
      renameWidgetSlot?.("bracket", slotRename.index, newName);
      setSlotRename({ open: false, index: null });
    },
    [slotRename.index, renameWidgetSlot],
  );

  const handleResetSlot = useCallback(() => {
    if (slotReset.index === null) return;
    resetWidgetSlot?.(
      "bracket",
      slotReset.index,
      `${locale.SlotLabel} ${slotReset.index + 1}`,
    );
    setSlotReset({ open: false, index: null });
  }, [slotReset.index, resetWidgetSlot, locale.SlotLabel]);

  const readyScale = clampScale(bracketScale);

  const debouncedParseGridId = useMemo(
  () => debounce(async (rawUrl) => {
    if (!rawUrl || !rawUrl.trim()) {
      updateConfig("widgets", {
        bracket: { urlToTournament: rawUrl, bracketId: "" },
      });
      return;
    }

    try {
      const id = await ParseTournamentURLForWidget(bracketPlatform, rawUrl);
      updateConfig("widgets", {
        bracket: { urlToTournament: rawUrl, bracketId: id },
      });
    } catch (err) {
      updateConfig("widgets", {
        bracket: { urlToTournament: rawUrl, bracketId: "" },
      });
    }
  }, 300),
  [updateConfig, bracketPlatform],
);

  const debouncedValidateUrl = useMemo(
      () => debounce(async (value) => {
          if (!value || !value.trim()) {
              setURLValidation({ valid: null, platform: "" });
              return;
          }
          try {
              const result = await ValidateTournamentURL(value);
              setURLValidation({
                  valid: result.valid,
                  platform: result.platform,
              });
          } catch (err) {
              setURLValidation({ valid: false, platform: "unknown" });
          }
      }, 400),
      [],
  );

  const lastValidatedUrlRef = useRef(null);

  // При монтировании / смене URL в конфиге (например, при переключении вкладок) —
  // валидируем и парсим URL один раз, если он есть.
  useEffect(() => {
    if (!urlToTournament || !urlToTournament.trim()) {
      setURLValidation({ valid: null, platform: "" });
      lastValidatedUrlRef.current = null;

      if (bracketId) {
        updateConfig("widgets", {
          bracket: { urlToTournament: "", bracketId: "" },
        });
      }
      return;
    }

    const validationKey = `${bracketPlatform}|${urlToTournament}`;
    if (lastValidatedUrlRef.current === validationKey) return;
    lastValidatedUrlRef.current = validationKey;

    debouncedValidateUrl(urlToTournament);
    debouncedParseGridId(urlToTournament);
  }, [urlToTournament, bracketPlatform, debouncedValidateUrl, debouncedParseGridId]);

  const handleTournamentUrlChange = useCallback(
    (value) => {
      updateConfig("widgets", {
        bracket: { urlToTournament: value },
      });
    },
    [updateConfig],
  );

  const handleThemeBracketChange = useCallback(
    (value) => {
      updateConfig("widgets", {
        bracket: { theme: value },
      });
    },
    [updateConfig],
  );

  // ---------- Обработчики тумблеров ----------
  // Обновляем флаги в App через setBracketFlags (functional update)
  const handleHideStagesChange = useCallback((value) => {
    updateConfig("widgets", {
      bracket: { hideStages: value },
    });
  }, [updateConfig]);

  const handleBracketModeChange = useCallback((value) => {
    updateConfig("widgets", {
      bracket: { bracketMode: value },
    });
  }, [updateConfig]);

  const handleScaleChange = useCallback((value) => {
    const num = clampScale(value);
    setBracketScale(num);

    const iframe = iframeRef_WidgetBracket?.current;
    if (iframe?.contentWindow) {
      iframe.contentWindow.postMessage(
        { type: "bracket:scale-changed", scale: num },
        "*",
      );
    }
  }, [iframeRef_WidgetBracket]);

  const handleAutoRefreshChange = useCallback((value) => {
    updateConfig("widgets", {
      bracket: { autoRefresh: value },
    });
  }, [updateConfig]);

  const handleShowMatchIdentifierChange = useCallback((value) => {
    updateConfig("widgets", {
      bracket: { showMatchIdentifier: value },
    });
  }, [updateConfig]);

  const getButtonStyle = getLaunchButtonStyle(isWidgetBracketRunning, false);

  // Короткая ссылка для показа и копирования; состояние берётся с сервера.
  const bracketUrl = useMemo(
    () => (widgetBaseUrl ? `${widgetBaseUrl}/b` : ""),
    [widgetBaseUrl],
  );

  const settingsPanelUrl = useMemo(
    () => (widgetBaseUrl ? `${widgetBaseUrl}/p/b` : ""),
    [widgetBaseUrl],
  );


  // ---------- URL iframe на момент старта ----------
  // Храним в state, а не в ref: iframe должен сразу грузиться с актуальными
  // флагами и cache-buster'ом, иначе браузер может отдать старую версию
  // виджета (без центрирования), а повторная установка src приводила к
  // лишней перезагрузке на baseIframeUrl.
  const [iframeSrc, setIframeSrc] = useState("");

  useEffect(() => {
      if (!isWidgetBracketRunning || !bracketId) {
          setIframeSrc("");
          setIframeLoaded(false);
          return;
      }

      setIframeSrc(buildBracketURL(widgetBaseUrl, bracketId, {
          theme: themeBracket,
          lang: widgetLang,
          clearBackground,
          hideStages,
          bracketMode,
          autoRefresh,
          showMatchIdentifier,
          preview: true,
          cacheBust: true,
      }));
      setIframeLoaded(false);
      // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isWidgetBracketRunning, widgetBaseUrl, bracketId, themeBracket, widgetLang]);

  // При смене сетки/перезагрузке iframe путь игрока сбрасывается.
  useEffect(() => {
      setPlayerPathActive(false);
  }, [bracketId, iframeSrc]);

 

  // ---------- Отправка postMessage в iframe ----------
  useEffect(() => {
      if (!isWidgetBracketRunning) return;
      const iframe = iframeRef_WidgetBracket?.current;
      if (!iframe) return;

      const sendFlags = () => {
          if (!iframe.contentWindow) return;
          iframe.contentWindow.postMessage(
              {
                  type: "bracket:flags-changed",
                  flags: {
                      transparent: clearBackground,
                      hideRounds: hideStages,
                      bracketMode: bracketMode,
                      autoRefresh: autoRefresh,
                      showMatchIdentifier: showMatchIdentifier,
                      lang: widgetLang,
                  },
              },
              "*",
          );
      };

      sendFlags();
      iframe.addEventListener("load", sendFlags);
      return () => iframe.removeEventListener("load", sendFlags);
  }, [
      clearBackground,
      hideStages,
      bracketMode,
      autoRefresh,
      showMatchIdentifier,
      widgetLang,
      isWidgetBracketRunning,
      iframeSrc,
      iframeRef_WidgetBracket,
  ]);

  // ---------- Синхронизация зума из виджета ----------
  // Внутри iframe есть кнопки зума и Ctrl+колесо. Виджет сообщает
  // актуальный масштаб, чтобы ползунок панели показывал текущее значение.
  useEffect(() => {
      if (!isWidgetBracketRunning) return;

      const handleMessage = (event) => {
          const data = event.data;
          if (!data || data.type !== "bracket:zoom-changed") return;

          setBracketScale(clampScale(data.scale));
      };

      window.addEventListener("message", handleMessage);
      return () => window.removeEventListener("message", handleMessage);
  }, [isWidgetBracketRunning]);

  // ---------- Блокировка режима отображения в режиме пути игрока ----------
  useEffect(() => {
      if (!isWidgetBracketRunning) {
          setPlayerPathActive(false);
          return;
      }

      const handlePlayerPathState = (event) => {
          const data = event.data;
          if (!data || data.type !== "bracket:player-search-active") return;
          setPlayerPathActive(!!data.active);
      };

      window.addEventListener("message", handlePlayerPathState);
      return () => window.removeEventListener("message", handlePlayerPathState);
  }, [isWidgetBracketRunning]);
    // Start доступен, только если:
  //  - виджет ещё не запущен
  //  - URL валиден
  //  - не идёт обработка
  const selectedClient = useMemo(() => {
  if (!bracketRef) return null;
  const [platform, slotStr] = bracketRef.split(":");
  const slotIndex = Number(slotStr);
  if (!platform || Number.isNaN(slotIndex)) return null;
    return authorizations?.[platform]?.slots?.[slotIndex] ?? null;
  }, [bracketRef, authorizations]);

  const isClientAuthorized = selectedClient?.status === "authorized";

  const showStartHint = useCallback(() => {
    if (isProcessing || isWidgetBracketRunning) return;

    if (!bracketRef) {
      if (!hasAuthorizedTournamentClient) {
        setStartHint({
          target: "integrations",
          position: "right",
          message: locale.StartHintAuthorizeClient,
        });
      } else {
        setStartHint({
          target: "bracket-oauth-client",
          position: "below",
          message: locale.StartHintSelectClient,
        });
      }
      return;
    }

    if (!isClientAuthorized) {
      setStartHint({
        target: "integrations",
        position: "right",
        message: locale.StartHintAuthorizeClient,
      });
      return;
    }

    if (urlValidation.valid !== true) {
      setStartHint({
        target: "bracket-url",
        position: "left",
        message: locale.StartHintEnterLink,
      });
    }
  }, [
    bracketRef,
    hasAuthorizedTournamentClient,
    isClientAuthorized,
    isProcessing,
    isWidgetBracketRunning,
    locale,
    urlValidation.valid,
  ]);

  const isStartDisabled =
    isProcessing ||
    isWidgetBracketRunning ||
    urlValidation.valid !== true ||
    !bracketRef ||
    !isClientAuthorized;
  // Stop доступен всегда, пока виджет запущен,
  // даже если URL сейчас невалиден или пустой.
  // Блокируется только во время обработки.
  const isStopDisabled = isProcessing; 

  useHotkeyAction("pageStart", () => {
    if (isStartDisabled) return;
    requestWidgetBracketToggle();
  }, isHotkeyPageActive);

  useHotkeyAction("pageStop", () => {
    if (!isWidgetBracketRunning || isStopDisabled) return;
    requestWidgetBracketToggle();
  }, isHotkeyPageActive);

  useHotkeyAction("widgetNextTheme", () => {
    if (isChallonge || themeOptions.length === 0) return;
    const currentIndex = themeOptions.findIndex(
      (option) => option.value === themeBracket,
    );
    const next = themeOptions[(currentIndex + 1) % themeOptions.length];
    if (next) handleThemeBracketChange(next.value);
  }, isHotkeyPageActive);

  useHotkeyAction("widgetNextSlot", () => {
    const slotCount = bracketSlotItems.length || 5;
    const next = (Number(activeBracketSlot) + 1) % slotCount;
    selectWidgetSlot?.("bracket", next);
  }, isHotkeyPageActive);

  useHotkeyAction("nextMode", () => {
    if (isChallonge) return;
    const modes = ["all", "winners", "losers"];
    const currentIndex = modes.indexOf(bracketMode);
    handleBracketModeChange(modes[(currentIndex + 1) % modes.length]);
  }, isHotkeyPageActive);

  useHotkeyAction("scaleUp", () => {
    handleScaleChange(clampScale(readyScale + 0.05));
  }, isHotkeyPageActive);

  useHotkeyAction("scaleDown", () => {
    handleScaleChange(clampScale(readyScale - 0.05));
  }, isHotkeyPageActive);

  useHotkeyAction("bracketHideStages", () => {
    if (isChallonge) return;
    handleHideStagesChange(!hideStages);
  });

  useHotkeyAction("bracketAutoRefresh", () => {
    if (isChallonge) return;
    handleAutoRefreshChange(!autoRefresh);
  });

  return (
    <PanelTemplate themeClasses={themeClasses}>
      <div className="grid grid-cols-17 gap-8 items-stretch flex-1 min-h-0">
        <div className="col-span-12 min-h-0 h-full">
          <div className={`relative w-full h-full rounded-[0.5rem] ${themeClasses.button}`}>
            {/* ============================================================
            * 1. Ошибка валидации — приоритет №1
            * ============================================================ */}
            {urlValidation.valid === false && (
                <div className="absolute inset-0 flex items-center justify-center rounded-[0.5rem] z-30 bg-slate-900/80 backdrop-blur-sm">
                    <EmptyState
                        icon={AlertCircle}
                        title={locale.ValidationUrlBracket.InvalidUrlTitle}
                        description={
                            urlValidation.platform === "unknown"
                                ? (locale.ValidationUrlBracket.UnsupportedPlatform)
                                : (locale.ValidationUrlBracket.InvalidUrlDescription)
                        }
                    />
                </div>
            )}

            {/* ============================================================
            * 2. Пустой URL (и валидации не было) — приоритет №2
            * ============================================================ */}
            {urlValidation.valid !== false && !urlToTournament && (
                <div className="absolute inset-0 flex items-center justify-center rounded-[0.5rem]">
                    <EmptyState
                        icon={Globe}
                        title={locale.ValidationUrlBracket.EnterUrlTitle}
                        description={locale.ValidationUrlBracket.EnterUrlDescription}
                    />
                </div>
            )}

            {/* ============================================================
            * 3. Виджет не запущен (но URL введён и валиден) — приоритет №3
            * ============================================================ */}
            {urlValidation.valid !== false && !!urlToTournament && !isWidgetBracketRunning && (
                <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 z-10 flex flex-col gap-2 w-80">
                    <EmptyState
                        icon={GitFork}
                        title={locale.WidgetNotRunning}
                        description={locale.ClickStartDescription}
                    />
                </div>
            )}

            {/* ============================================================
            * 4. Iframe — когда виджет запущен, URL валиден, есть bracketUrl
            * ============================================================ */}
            {urlValidation.valid !== false && isWidgetBracketRunning && bracketUrl && iframeSrc && (
                <>
                    <iframe
                        key={iframeSrc}
                        src={iframeSrc}
                        ref={iframeRef_WidgetBracket}
                        className="absolute inset-0 block w-full h-full border-0 rounded-[0.5rem]"
                        title="Tournament Bracket"
                        allowtransparency="true"
                        draggable={false}
                        onLoad={() => setIframeLoaded(true)}
                        style={{ background: "transparent", userSelect: "none" }}
                    />

                    {/* Плавающая панель сверху */}
                    {!isChallonge && (
                      <div className="absolute top-4 right-4 z-10 flex flex-col gap-2 w-80">
                          <ToggleSwitch
                              solid={true}
                              disabled={playerPathActive}
                              label={
                                  <>
                                      {locale.BracketDisplayMode}
                                      <HotkeyHint
                                          actionId="nextMode"
                                          hint={locale.BracketDisplayModeHint}
                                          themeClasses={themeClasses}
                                      />
                                  </>
                              }
                              value={bracketMode}
                              options={[
                                  { value: "all", label: locale.AllMode, icon: Layers },
                                  { value: "winners", label: locale.WinnersMode, icon: GitBranch },
                                  { value: "losers", label: locale.LosersMode, icon: GitGraph },
                              ]}
                              color="amber"
                              themeClasses={themeClasses}
                              onChange={handleBracketModeChange}
                          />
                      </div>
                    )}

                    <div className="absolute bottom-4 left-3 z-10 flex w-72 flex-col gap-2">
                      {isWidgetBracketRunning && settingsPanelUrl && (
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
                              ? "bg-[#1d293d] border-white/10 text-amber-400 hover:bg-[#2a3a55] hover:text-amber-300"
                              : "bg-[#c1c4c7] border-slate-300 text-amber-700 hover:bg-[#d1d4d7] hover:text-amber-800"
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
                      )}

                      {isWidgetBracketRunning && bracketUrl && (
                        <Field
                          solid={true}
                          variant="copy"
                          icon={Link2}
                          iconHint={locale.LinkOfWidgetHint}
                          value={bracketUrl}
                          height="2rem"
                          themeClasses={themeClasses}
                        />
                      )}
                    </div>

                    {/* Плавающая панель снизу */}
                    <div className="absolute bottom-4 right-4 z-10 flex flex-col gap-2 w-80">
                        <Field
                            solid={true}
                            variant="range"
                            icon={ZoomIn}
                            min={0.5}
                            max={2.0}
                            step={0.05}
                            onChange={handleScaleChange}
                            value={readyScale}
                            valueHint={locale.ScaleHint}
                            valueHintActions={["scaleUp", "scaleDown"]}
                            themeClasses={themeClasses}
                        />
                    </div>
                </>
            )}

            {/* ============================================================
            * 5. Заглушка загрузки iframe — только поверх iframe
            * ============================================================ */}
            {!iframeLoaded && isWidgetBracketRunning && bracketUrl && urlValidation.valid !== false && (
                <div className="absolute inset-0 flex items-center rounded-[0.5rem] justify-center z-20 bg-slate-900/80 backdrop-blur-sm">
                    <EmptyState
                        icon={Loader2}
                        title={locale.LoadBracket}
                        description={locale.FetchData}
                    />
                </div>
            )}
            </div>
        </div>

        {/* Правая часть */}
        <div className="col-span-5 flex flex-col h-full">
          <div className="space-y-2">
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
              value={[String(activeBracketSlot)]}
              onChange={(values) =>
                selectWidgetSlot?.("bracket", Number(values?.[0] ?? 0))
              }
              items={bracketSlotItems}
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
            <div className="space-y-2">
                <Field
                    label={locale.UrlToBracketLabel + "*"}
                    witdh="320"
                    dataHint="bracket-url"
                    icon={Globe}
                    onChange={handleTournamentUrlChange}
                    value={urlToTournament}
                    themeClasses={themeClasses}
                />
                <UrlValidationMessage
                    validation={urlValidation}
                    theme={theme}
                    locale={locale.ValidationUrlBracket}
                />
                {isChallonge && (
                  <MessageBox
                    icon={AlertCircle}
                    iconColor="text-amber-500"
                    borderClass="bg-amber-500/10 border-amber-500/20"
                    textClass={theme === "dark" ? "text-slate-300" : "text-slate-600"}
                  >
                    {locale.ChallongeEmbedNotice}
                  </MessageBox>
                )}
            </div>
            {!isChallonge && (
              <>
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
                  onChange={handleThemeBracketChange}
                  value={themeBracket}
                  themeClasses={themeClasses}
                  items={themeOptions}
                />
                <ToggleSwitch
                  label={
                    <>
                      {locale.HideTheStages}
                      <HotkeyHint
                        actionId="bracketHideStages"
                        hint={locale.HideStagesHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  icon={List}
                  checked={hideStages}
                  color="amber"
                  themeClasses={themeClasses}
                  onChange={handleHideStagesChange}
                />
                <ToggleSwitch
                  label={
                    <>
                      {locale.AutoRefresh}
                      <HotkeyHint
                        actionId="bracketAutoRefresh"
                        hint={locale.AutoRefreshHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  icon={RefreshCw}
                  checked={autoRefresh}
                  color="amber"
                  themeClasses={themeClasses}
                  onChange={handleAutoRefreshChange}
                />
                <ToggleSwitch
                  label={
                    <>
                      {locale.MatchIdentifier}
                      <HelpHint
                        hint={locale.MatchIdentifierHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  icon={Hash}
                  checked={showMatchIdentifier}
                  color="amber"
                  themeClasses={themeClasses}
                  onChange={handleShowMatchIdentifierChange}
                />
              </>
            )}
          </div>
          <ButtonFooter
            absolute={false}
            className="mt-auto flex justify-center w-full"
          >
            <ActionButton
                icon={isWidgetBracketRunning ? Square : Play}
                loading={isProcessing}
                disabled={isWidgetBracketRunning ? isStopDisabled : isStartDisabled}
                onDisabledClick={!isWidgetBracketRunning && !isProcessing ? showStartHint : undefined}
                className={getButtonStyle}
                iconClassName="fill-white"
                onClick={requestWidgetBracketToggle}
            >
                {isWidgetBracketRunning ? locale.Stop : locale.Start}
            </ActionButton>
          </ButtonFooter>
        </div>
      </div>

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

      <StartHint hint={startHint} onClose={closeStartHint} theme={theme} />

      <ConfirmModal
        isOpen={platformMismatchOpen}
        onClose={() => setPlatformMismatchOpen(false)}
        onConfirm={() => setPlatformMismatchOpen(false)}
        title={locale.PlatformMismatchTitle}
        message={locale.PlatformMismatchMessage}
        confirmLabel={locale.OkButtonLabel}
        icon={AlertCircle}
        iconColor="amber"
        iconColorClass="text-amber-500"
        borderClass={theme === "dark" ? "bg-amber-500/10 border-amber-500/20" : "bg-amber-50 border-amber-200"}
        textClass={theme === "dark" ? "text-amber-300" : "text-amber-700"}
        confirmTone="amber"
        danger={false}
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={slotReset.open}
        onClose={() => setSlotReset({ open: false, index: null })}
        onConfirm={handleResetSlot}
        title={locale.ResetSlotModalTitle}
        message={(() => {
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
        })()}
        confirmLabel={locale.ResetSlotConfirmButton}
        icon={RotateCcw}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />
    </PanelTemplate>
  );
};

export default WidgetBracketPanel;
