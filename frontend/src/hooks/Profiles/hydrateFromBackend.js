import {
  LoadSettingsApp,
  LoadToolsCfg,
  LoadWidgetsCfg,
  LoadAuthorizations,
  RestoreClientStatuses,
  SaveSettingsApp,
  GetActiveProfileName,
  GetOAuthBaseURL,
  GetWidgetBaseURL,
} from "../../../wailsjs/go/application/App.js";
import { useAppStore } from "../../store/useAppStore";
import { pruneSelections } from "../../utils/integrations.js";
import { normalizePreviewResolution } from "../../utils/widgetPreview.js";
import { DEFAULT_FORMAT_OFFSET, normalizeFormatOffset } from "../../utils/formatOffset.js";
import { resolveHotkeys } from "../../utils/hotkeys.js";
import { normalizeFlagCode } from "../../utils/flagCodes.js";
import { normalizeInvitationStructure } from "../../utils/NotificationSystemPanel.jsx/invitationStructure.js";

const normalizeSide = (side, fallbackName) => ({
  teamTag:    side?.teamTag    ?? "",
  name:       side?.name       ?? fallbackName,
  resetIcon:     side?.resetIcon     ?? "",
  resetIconData: side?.resetIconData ?? "",
  resetIconScale: typeof side?.resetIconScale === "number" && side.resetIconScale > 0 ? side.resetIconScale : 1,
  logoPath:   side?.logoPath   ?? "",
  flag:       normalizeFlagCode(side?.flag ?? ""),
  plateImage:   side?.plateImage   ?? "",
  points:       side?.points       ?? 0,
  scoreOffsetX: side?.scoreOffsetX ?? 0,
  scoreOffsetY: side?.scoreOffsetY ?? 0,
  scoreFontSize: side?.scoreFontSize ?? 28,
  showLogo:   side?.showLogo   ?? true,
  showFlag:   side?.showFlag   ?? true,
  showReset:  side?.showReset  ?? false,
});

const normalizeBracket = (b) => ({
  urlToTournament: b?.urlToTournament ?? "",
  bracketId:       b?.bracketId       ?? "",
  theme:           b?.theme           ?? "StartGG",
  clearBackground: true,
  hideStages:      b?.hideStages      ?? false,
  bracketMode:     b?.bracketMode     ?? "all",
  scale:           typeof b?.scale === "number" && b.scale > 0 ? b.scale : 1.0,
  autoRefresh:     b?.autoRefresh     ?? false,
  showMatchIdentifier: b?.showMatchIdentifier ?? false,
});

const normalizeSideGap = (value, seamless) => {
  const numeric = Number(value);
  if (!Number.isFinite(numeric)) return 480;
  const min = seamless ? 60 : 100;
  return Math.max(min, Math.min(900, numeric));
};

const normalizeScoreboard = (s) => ({
  theme:           s?.theme === "Default" ? "default" : (s?.theme || "default"),
  titleMatch:      s?.titleMatch      ?? "CUSTOM NAME",
  fontFamily:      s?.fontFamily      ?? "",
  fontWeight:
    typeof s?.fontWeight === "number" && s.fontWeight > 0
      ? s.fontWeight
      : 700,
  fontItalic:      Boolean(s?.fontItalic),
  fontUppercase:   s?.fontUppercase !== false,
  mainFontSize:    typeof s?.mainFontSize === "number" && s.mainFontSize > 0 ? s.mainFontSize : 24,
  hideLogos:       s?.hideLogos       ?? false,
  hideFlags:       s?.hideFlags       ?? false,
  scale:           typeof s?.scale === "number" && s.scale > 0 ? s.scale : 1.0,
  sideGap:         normalizeSideGap(s?.sideGap, s?.seamlessPlates === true),
  sideWidth:       typeof s?.sideWidth === "number" && s.sideWidth > 0 ? s.sideWidth : 460,
  plateMode:       s?.plateMode       || "builtin",
  format:          s?.format          ?? "FT2",
  hidden:          Boolean(s?.hidden),
  showAnimation:   s?.showAnimation   || "default",
  hideAnimation:   s?.hideAnimation   || "default",
  scoreAnimation:  s?.scoreAnimation  || "slide",
  showAnimationDuration:
    typeof s?.showAnimationDuration === "number" && s.showAnimationDuration > 0
      ? s.showAnimationDuration
      : 500,
  hideAnimationDuration:
    typeof s?.hideAnimationDuration === "number" && s.hideAnimationDuration > 0
      ? s.hideAnimationDuration
      : 500,
  scoreAnimationDuration:
    typeof s?.scoreAnimationDuration === "number" && s.scoreAnimationDuration > 0
      ? s.scoreAnimationDuration
      : 220,
  elementShadow: s?.elementShadow !== false,
  textShadow: s?.textShadow !== false,
  textStroke: Boolean(s?.textStroke),
  textStrokeColor: /^#[0-9a-fA-F]{6}$/.test(String(s?.textStrokeColor || ""))
    ? String(s.textStrokeColor)
    : "#000000",
  textStrokeWidth: Math.max(1, Math.min(8, Number(s?.textStrokeWidth) || 1)),
  titleOffsetY: Number.isFinite(Number(s?.titleOffsetY))
    ? Number(s.titleOffsetY)
    : 0,
  sideOffsetY: Number.isFinite(Number(s?.sideOffsetY))
    ? Number(s.sideOffsetY)
    : 0,
  formatOffset: normalizeFormatOffset(s?.formatOffset ?? DEFAULT_FORMAT_OFFSET),
  syncWithQueue:   Boolean(s?.syncWithQueue),
  previewMode:     s?.previewMode === "fixed" ? "fixed" : "auto",
  previewResolution: normalizePreviewResolution(s?.previewResolution),
  titlePlateImage: s?.titlePlateImage ?? "",
  formatPlateImage: s?.formatPlateImage ?? "",
  plateBackdropImage: s?.plateBackdropImage ?? "",
  plateBackdropEnabled: s?.plateBackdropEnabled !== false,
  seamlessPlates: s?.seamlessPlates === true,
  P1: normalizeSide(s?.P1, "Player 1"),
  P2: normalizeSide(s?.P2, "Player 2"),
});

const normalizeElectronicQueue = (e) => ({
  theme: e?.theme || "default",
  mode:
    e?.mode === "offline" ||
    e?.mode === "lobby" ||
    e?.mode === "matchmaking" ||
    e?.mode === "trial"
      ? e.mode
      : "online",
  onlineScale:
    typeof e?.onlineScale === "number" && e.onlineScale > 0
      ? e.onlineScale
      : 150,
  offlineScale:
    typeof e?.offlineScale === "number" && e.offlineScale > 0
      ? e.offlineScale
      : 130,
  lobbyScale:
    typeof e?.lobbyScale === "number" && e.lobbyScale > 0
      ? e.lobbyScale
      : 180,
  trialPointValue:
    typeof e?.trialPointValue === "number" && e.trialPointValue > 0
      ? e.trialPointValue
      : 1,
  trialFailPenalty:
    typeof e?.trialFailPenalty === "number" && e.trialFailPenalty > 0
      ? e.trialFailPenalty
      : 1,
  trialWinStreakBonus:
    typeof e?.trialWinStreakBonus === "number" &&
    e.trialWinStreakBonus >= 0
      ? e.trialWinStreakBonus
      : 1,
  lobbyPointValue:
    typeof e?.lobbyPointValue === "number" && e.lobbyPointValue > 0
      ? e.lobbyPointValue
      : 1,
  lobbyWinStreakBonus:
    typeof e?.lobbyWinStreakBonus === "number" && e.lobbyWinStreakBonus > 0
      ? e.lobbyWinStreakBonus
      : 1,
  lobbyRoundPointValue:
    typeof e?.lobbyRoundPointValue === "number" && e.lobbyRoundPointValue > 0
      ? e.lobbyRoundPointValue
      : 1,
  lobbyWinStreakLimit:
    typeof e?.lobbyWinStreakLimit === "number" && e.lobbyWinStreakLimit > 0
      ? e.lobbyWinStreakLimit
      : 3,
  lobbyRoundCells:
    typeof e?.lobbyRoundCells === "number" &&
    e.lobbyRoundCells >= 1 &&
    e.lobbyRoundCells <= 5
      ? e.lobbyRoundCells
      : 5,
  muted: Boolean(e?.muted),
});

const SLOT_COUNT = 5;

const clampSlotIndex = (value) => {
  const index = Number(value);
  return Number.isInteger(index) && index >= 0 && index < SLOT_COUNT ? index : 0;
};

const normalizeSlots = (slots, fallback, normalize) => {
  const list = Array.isArray(slots) ? slots.slice(0, SLOT_COUNT).map(normalize) : [];
  while (list.length < SLOT_COUNT) list.push(normalize(fallback));
  return list;
};

const normalizeSlotNames = (names) => {
  const list = Array.isArray(names) ? names.slice(0, SLOT_COUNT) : [];
  while (list.length < SLOT_COUNT) list.push("");
  return list.map((name, index) => {
    const value = String(name ?? "").trim();
    return value || `Slot ${index + 1}`;
  });
};

const normalizeNotificationSystemCfg = (ns) => ({
  urlToTournament: ns?.urlToTournament ?? "",
  tournamentSlug: ns?.tournamentSlug ?? "",
  bracketID: ns?.bracketID ?? "",
  defaultLocale: ns?.defaultLocale ?? "en",
  rules: {
    standardFormat: normalizeFormat(ns?.rules?.standardFormat, "FT2"),
    finalsFormat: normalizeFormat(ns?.rules?.finalsFormat, "FT3"),
    rounds: Number(ns?.rules?.rounds) || 3,
    duration: Number(ns?.rules?.duration) || 60,
    stage: ns?.rules?.stage ?? "Random",
  },
  stream: {
    area: ns?.stream?.area ?? "Any",
    language: ns?.stream?.language ?? "EN",
    conn: ns?.stream?.conn ?? "Wired",
    crossplatform: ns?.stream?.crossplatform ?? false,
    passcode: ns?.stream?.passcode ?? "0000",
    linkToLobby: ns?.stream?.linkToLobby ?? "",
  },
  logo: { img: ns?.logo?.img ?? "" },
  game: { name: ns?.game?.name ?? "-" },
  invitationStructure: normalizeInvitationStructure(ns?.invitationStructure),
});

export async function hydrateFromBackend({ markLoaded = false } = {}) {
  const store = useAppStore.getState();

  const activeProfile = await GetActiveProfileName();
  store.setActiveProfile(activeProfile || "");

  const [oauthBaseUrl, widgetBaseUrl] = await Promise.all([
    GetOAuthBaseURL(),
    GetWidgetBaseURL(),
  ]);
  store.setOAuthBaseUrl(oauthBaseUrl || "");
  store.setWidgetBaseUrl(widgetBaseUrl || "");

  const settings = await LoadSettingsApp();
  
  let integrationsSelections = {};
  if (settings) {
    const lang  = settings.Language || settings.language || "EN";
    const theme = (settings.Theme || settings.theme || "dark").toLowerCase();
    const checkUpdatesOnStartUp =
      settings.CheckUpdatesOnStartUp ?? settings.checkUpdatesOnStartUp ?? false;
    const ignoredVersion =
      settings.IgnoredVersion || settings.ignoredVersion || "";
    const sidePanelCollapsed =
      settings.SidePanelCollapsed ?? settings.sidePanelCollapsed ?? false;
    const debugMode =
      settings.DebugMode ?? settings.debugMode ?? false;
    const formatOffset = normalizeFormatOffset(
      settings.FormatOffset ?? settings.formatOffset ?? DEFAULT_FORMAT_OFFSET,
    );
    const rawUiScale = Number(settings.UiScale ?? settings.uiScale ?? 1);
    const uiScale =
      Number.isFinite(rawUiScale) && rawUiScale > 0
        ? Math.min(1.4, Math.max(0.8, rawUiScale))
        : 1;
    const hideLogsWindow =
      settings.HideLogsWindow ?? settings.hideLogsWindow ?? false;
    const disableHotkeys =
      settings.DisableHotkeys ?? settings.disableHotkeys ?? false;
    const rawFormatMode =
      settings.MatchFormatMode ?? settings.matchFormatMode ?? "all";
    const matchFormatMode = ["all", "ft", "bo"].includes(rawFormatMode)
      ? rawFormatMode
      : "all";
    const rawBracketWidgetLanguage =
      settings.BracketWidgetLanguage ?? settings.bracketWidgetLanguage ?? "";
    const normalizedBracketWidgetLanguage = String(
      rawBracketWidgetLanguage,
    ).toUpperCase();
    const bracketWidgetLanguage = ["EN", "RU"].includes(
      normalizedBracketWidgetLanguage,
    )
      ? normalizedBracketWidgetLanguage
      : "";
    const storedHotkeys = settings.Hotkeys ?? settings.hotkeys ?? {};
    const hotkeys = resolveHotkeys(storedHotkeys);

    integrationsSelections =
      settings.IntegrationsSelections ?? settings.integrationsSelections ?? {};

    store.setSettings((prev) => ({
      ...(prev ?? {}),
      Language: lang,
      Theme: theme,
      CheckUpdatesOnStartUp: checkUpdatesOnStartUp,
      IgnoredVersion: ignoredVersion,
      SidePanelCollapsed: sidePanelCollapsed,
      DebugMode: debugMode,
      UiScale: uiScale,
      FormatOffset: formatOffset,
      HideLogsWindow: hideLogsWindow,
      DisableHotkeys: disableHotkeys,
      MatchFormatMode: matchFormatMode,
      BracketWidgetLanguage: bracketWidgetLanguage,
      Hotkeys: hotkeys,
    }));

    store.setLang(lang);
    store.setTheme(theme);
    store.setSidePanelCollapsed(sidePanelCollapsed);
    
  }

  // 3. Tools
  const tools = await LoadToolsCfg();
  if (tools) {
    const activeSlot = clampSlotIndex(tools?.activeNotificationSystemSlot);
    const notificationSystem = normalizeNotificationSystemCfg(tools?.notificationSystem);
    const slots = normalizeSlots(
      tools?.notificationSystemSlots,
      notificationSystem,
      normalizeNotificationSystemCfg,
    );
    slots[activeSlot] = notificationSystem;

    store.setTools((prev) => ({
      ...(prev ?? {}),
      notificationSystem,
      notificationSystemSlots: slots,
      notificationSystemSlotNames: normalizeSlotNames(
        tools?.notificationSystemSlotNames,
      ),
      activeNotificationSystemSlot: activeSlot,
    }));
  }

  // 4. Widgets
  const widgets = await LoadWidgetsCfg();
  if (widgets) {
    const bracket = normalizeBracket(widgets.bracket);
    const scoreboard = normalizeScoreboard(widgets.scoreboard);
    const electronicQueue = normalizeElectronicQueue(widgets.electronicQueue);
    const activeBracketSlot = clampSlotIndex(widgets.activeBracketSlot);
    const activeScoreboardSlot = clampSlotIndex(widgets.activeScoreboardSlot);
    const bracketSlots = normalizeSlots(
      widgets.bracketSlots,
      bracket,
      normalizeBracket,
    );
    const scoreboardSlots = normalizeSlots(
      widgets.scoreboardSlots,
      scoreboard,
      normalizeScoreboard,
    );
    const bracketSlotNames = normalizeSlotNames(widgets.bracketSlotNames);
    const scoreboardSlotNames = normalizeSlotNames(widgets.scoreboardSlotNames);

    bracketSlots[activeBracketSlot] = bracket;
    scoreboardSlots[activeScoreboardSlot] = scoreboard;

    store.setWidgets((prev) => ({
      ...(prev ?? {}),
      bracket,
      scoreboard,
      electronicQueue,
      bracketSlots,
      scoreboardSlots,
      bracketSlotNames,
      scoreboardSlotNames,
      activeBracketSlot,
      activeScoreboardSlot,
    }));
  }

  // 5. Authorizations
  const auths = await LoadAuthorizations();
  if (auths) {
    store.setAuthorizations({
      startgg:   normalizePlatform(auths.startgg),
      challonge: normalizePlatform(auths.challonge),
      discord:   normalizePlatform(auths.discord),
      telegram:  normalizePlatform(auths.telegram),
    });

    store.setAuthorizations((prev) => {
      const markPending = (platform) => ({
        ...platform,
        slots: (platform?.slots || []).map((s) =>
          s && (s.clientID || s.token || s.created)
            ? { ...s, status: "pending" }
            : s
        ),
      });
      return {
        startgg:   markPending(prev.startgg),
        challonge: markPending(prev.challonge),
        discord:   markPending(prev.discord),
        telegram:  markPending(prev.telegram),
      };
    });
  }

  if (markLoaded) {
    store.setIsLoaded(true);
  }

  // 6. Восстановление статусов + гидратация selections
  try {
    const restored = await RestoreClientStatuses();
    if (restored) {
      store.setAuthorizations({
        startgg:   normalizePlatform(restored.startgg),
        challonge: normalizePlatform(restored.challonge),
        discord:   normalizePlatform(restored.discord),
        telegram:  normalizePlatform(restored.telegram),
      });
    }
  } catch (err) {
    console.warn("Failed to restore client statuses:", err);
  }

  const pruned = pruneSelections(
    integrationsSelections,
    useAppStore.getState().authorizations
  );

  const dbTourney = pruned?.dbPlayers?.tourney;
  const cleanedDbTourney = Array.isArray(dbTourney)
    ? dbTourney.filter((id) => !String(id).startsWith("challonge:"))
    : [];
  const removedChallongeFromDb =
    Array.isArray(dbTourney) && cleanedDbTourney.length !== dbTourney.length;

  const sanitizedSelections = removedChallongeFromDb
    ? {
        ...pruned,
        dbPlayers: {
          ...(pruned.dbPlayers || {}),
          tourney: cleanedDbTourney,
        },
      }
    : pruned;

  store.setSettings((prev) => ({
    ...prev,
    integrationsSelections: sanitizedSelections,
  }));

  if (removedChallongeFromDb && settings) {
    SaveSettingsApp({
      ...settings,
      integrationsSelections: sanitizedSelections,
    }).catch((err) =>
      console.warn("Failed to persist sanitized integrations selections:", err),
    );
  }

  store.setSelectionsHydrated(true);
}

function normalizeFormat(value, fallback) {
  if (value === null || value === undefined || value === "") return fallback;
  if (typeof value === "number") return `FT${value}`;
  return String(value).toUpperCase();
}

function normalizePlatform(platform) {
  const emptySlot = () => ({
    name: "",
    clientID: "",
    secretClient: "",
    token: "",
    guildID: "",
    chatID: "",
    debugUserID: "",
    debugChannelID: "",
    roles: { default: "en", ru: "", en: "" },
    status: "unknown",
    statusReason: "",
  });

  const slots = Array.from({ length: 5 }, (_, i) => {
    const s = platform?.slots?.[i];
    if (!s) return emptySlot();
    const normalized = {
      ...emptySlot(),
      ...s,
      roles: { ...emptySlot().roles, ...(s.roles || {}) },
      status: s.status || "unknown",
      statusReason: s.statusReason || "",
      created: !!s.created,
    };

    if (s.lastAuthAt) {
      normalized.lastAuthAt = s.lastAuthAt;
    } else {
      delete normalized.lastAuthAt;
    }

    return normalized;
  });

  return {
    activeSlot: platform?.activeSlot ?? -1,
    slots,
  };
}