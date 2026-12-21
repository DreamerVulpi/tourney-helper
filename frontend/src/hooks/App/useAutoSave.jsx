import { useMemo } from "react";
import { debounce } from "../../utils/debounce";
import { normalizePreviewResolution } from "../../utils/widgetPreview.js";
import { normalizeFlagCode } from "../../utils/flagCodes.js";

import {
  SaveToolsCfg,
  SaveSettingsApp,
  SaveWidgetsCfg,
  SaveAuthorizations,
} from "../../../wailsjs/go/application/App.js";

const serializeSide = (side, fallbackName) => ({
  teamTag:    side?.teamTag    ?? "",
  name:       side?.name       ?? fallbackName,
  resetIcon:     side?.resetIcon     ?? "",
  resetIconData: side?.resetIconData ?? "",
  resetIconScale: side?.resetIconScale ?? 1,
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

const serializeBracket = (b) => ({
  urlToTournament: b?.urlToTournament || "",
  bracketId:       b?.bracketId       || "",
  theme:           b?.theme           || "Default",
  clearBackground: true,
  hideStages:      b?.hideStages      ?? false,
  bracketMode:     b?.bracketMode     || "all",
  scale:           b?.scale           ?? 1.0,
  autoRefresh:     b?.autoRefresh     ?? false,
  showMatchIdentifier: b?.showMatchIdentifier ?? false,
});

const serializeElectronicQueue = (e) => ({
  theme: e?.theme || "default",
  mode: e?.mode || "online",
  onlineScale: e?.onlineScale ?? 150,
  offlineScale: e?.offlineScale ?? 130,
  lobbyScale: e?.lobbyScale ?? 180,
  trialPointValue: e?.trialPointValue ?? 1,
  trialFailPenalty: e?.trialFailPenalty ?? 1,
  trialWinStreakBonus: e?.trialWinStreakBonus ?? 1,
  lobbyPointValue: e?.lobbyPointValue ?? 1,
  lobbyWinStreakBonus: e?.lobbyWinStreakBonus ?? 1,
  lobbyRoundPointValue: e?.lobbyRoundPointValue ?? 1,
  lobbyWinStreakLimit: e?.lobbyWinStreakLimit ?? 3,
  lobbyRoundCells: e?.lobbyRoundCells ?? 5,
  muted: Boolean(e?.muted),
});

const serializeScoreboard = (s) => ({
  theme:           s?.theme           || "default",
  titleMatch:      s?.titleMatch      ?? "",
  fontFamily:      s?.fontFamily      ?? "",
  fontWeight:      s?.fontWeight      ?? 700,
  fontItalic:      Boolean(s?.fontItalic),
  fontUppercase:   s?.fontUppercase !== false,
  mainFontSize:    s?.mainFontSize    ?? 24,
  hideLogos:       s?.hideLogos       ?? false,
  hideFlags:       s?.hideFlags       ?? false,
  scale:           s?.scale           ?? 1.0,
  sideGap:         s?.sideGap         ?? 480,
  sideWidth:       s?.sideWidth       ?? 460,
  plateMode:       s?.plateMode       || "builtin",
  format:          s?.format          ?? "FT2",
  hidden:          Boolean(s?.hidden),
  showAnimation:   s?.showAnimation   || "default",
  hideAnimation:   s?.hideAnimation   || "default",
  scoreAnimation:  s?.scoreAnimation  || "slide",
  showAnimationDuration: s?.showAnimationDuration ?? 500,
  hideAnimationDuration: s?.hideAnimationDuration ?? 500,
  scoreAnimationDuration: s?.scoreAnimationDuration ?? 220,
  elementShadow: s?.elementShadow !== false,
  textShadow: s?.textShadow !== false,
  textStroke: Boolean(s?.textStroke),
  textStrokeColor: /^#[0-9a-fA-F]{6}$/.test(String(s?.textStrokeColor || ""))
    ? String(s.textStrokeColor)
    : "#000000",
  textStrokeWidth: Math.max(1, Math.min(8, Number(s?.textStrokeWidth) || 1)),
  titleOffsetY: Number(s?.titleOffsetY) || 0,
  sideOffsetY: Number(s?.sideOffsetY) || 0,
  formatOffset:    s?.formatOffset    ?? 0,
  syncWithQueue:   Boolean(s?.syncWithQueue),
  swapSidesSeq:    Number(s?.swapSidesSeq) || 0,
  previewMode:     s?.previewMode === "fixed" ? "fixed" : "auto",
  previewResolution: normalizePreviewResolution(s?.previewResolution),
  titlePlateImage: s?.titlePlateImage ?? "",
  formatPlateImage: s?.formatPlateImage ?? "",
  plateBackdropImage: s?.plateBackdropImage ?? "",
  plateBackdropEnabled: s?.plateBackdropEnabled !== false,
  seamlessPlates: s?.seamlessPlates === true,
  P1: serializeSide(s?.P1, "Player 1"),
  P2: serializeSide(s?.P2, "Player 2"),
});

export function useAutoSave() {

  // ============================================================
  // Settings (settings.toml)
  // ============================================================
  const debouncedSaveSettings = useMemo(
    () =>
      debounce(async (cfg) => {
        try {
          await SaveSettingsApp(cfg);
          console.log("Settings saved on backend");
        } catch (err) {
          console.error("Could not save settings:", err);
        }
      }, 1000),
    [],
  );

  // ============================================================
  // Widgets (widgets.toml)
  // ============================================================
  const debouncedSaveWidgets = useMemo(
    () =>
      debounce(async (cfg) => {
        try {
          const dataToSend = {
            bracket: serializeBracket(cfg.bracket),
            scoreboard: serializeScoreboard(cfg.scoreboard),
            electronicQueue: serializeElectronicQueue(cfg.electronicQueue),
            bracketSlots: Array.isArray(cfg.bracketSlots)
              ? cfg.bracketSlots.map(serializeBracket)
              : [],
            scoreboardSlots: Array.isArray(cfg.scoreboardSlots)
              ? cfg.scoreboardSlots.map(serializeScoreboard)
              : [],
            bracketSlotNames: Array.isArray(cfg.bracketSlotNames)
              ? cfg.bracketSlotNames
              : [],
            scoreboardSlotNames: Array.isArray(cfg.scoreboardSlotNames)
              ? cfg.scoreboardSlotNames
              : [],
            activeBracketSlot: cfg.activeBracketSlot ?? 0,
            activeScoreboardSlot: cfg.activeScoreboardSlot ?? 0,
          };
          await SaveWidgetsCfg(dataToSend);
          console.log("Widgets config saved on backend");
        } catch (err) {
          console.error("Could not save widgets config:", err);
        }
      }, 1000),
    [],
  );

  // ============================================================
  // Authorizations (authorizations.toml)
  // ============================================================
  const debouncedSaveAuthorizations = useMemo(
    () =>
      debounce(async (cfg) => {
        try {
          await SaveAuthorizations(cfg);
          console.log("Authorizations saved on backend");
        } catch (err) {
          console.error("Could not save authorizations:", err);
        }
      }, 1000),
    [],
  );

  // ============================================================
  // Tools (tools.toml)
  // ============================================================
  const debouncedSaveTools = useMemo(
    () => debounce((cfg) => SaveToolsCfg(cfg), 1000), [],
  );

  return {
    debouncedSaveSettings,
    debouncedSaveWidgets,
    debouncedSaveAuthorizations,
    debouncedSaveTools,
  };
}