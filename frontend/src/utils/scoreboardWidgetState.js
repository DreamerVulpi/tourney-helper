import { defaultScoreboardSide } from "./widgetDefaults.js";
import { normalizePreviewResolution } from "./widgetPreview.js";
import { DEFAULT_FORMAT_OFFSET, normalizeFormatOffset } from "./formatOffset.js";

const clampScale = (value) => {
  const numeric = parseFloat(value);
  if (!Number.isFinite(numeric) || numeric <= 0) return 1;
  return Math.max(0.5, Math.min(2, numeric));
};

const clampGap = (value, seamless = false) => {
  const numeric = parseFloat(value);
  if (!Number.isFinite(numeric)) return 480;
  return Math.max(seamless ? 60 : 100, Math.min(900, numeric));
};

const clampSideWidth = (value) => {
  const numeric = parseFloat(value);
  if (!Number.isFinite(numeric)) return 460;
  return Math.max(200, Math.min(1920, numeric));
};

export function buildScoreboardWidgetState(scoreboard, settings) {
  const board = scoreboard || {};

  return {
    theme: board.theme || "default",
    titleMatch: board.titleMatch ?? "CUSTOM NAME",
    fontFamily: board.fontFamily ?? "",
    fontWeight:
      typeof board.fontWeight === "number" && board.fontWeight > 0
        ? board.fontWeight
        : 700,
    fontItalic: Boolean(board.fontItalic),
    fontUppercase: board.fontUppercase !== false,
    mainFontSize: board.mainFontSize ?? 24,
    hideLogos: board.hideLogos ?? false,
    hideFlags: board.hideFlags ?? false,
    scale: clampScale(board.scale ?? 1),
    sideGap: clampGap(board.sideGap ?? 480, board.seamlessPlates === true),
    sideWidth: clampSideWidth(board.sideWidth ?? 460),
    plateMode: board.plateMode === "custom" ? "custom" : "builtin",
    format: board.format ?? "FT2",
    hidden: board.hidden === true,
    showAnimation: board.showAnimation || "default",
    hideAnimation: board.hideAnimation || "default",
    scoreAnimation: board.scoreAnimation || "slide",
    showAnimationDuration:
      typeof board.showAnimationDuration === "number" && board.showAnimationDuration > 0
        ? board.showAnimationDuration
        : 500,
    hideAnimationDuration:
      typeof board.hideAnimationDuration === "number" && board.hideAnimationDuration > 0
        ? board.hideAnimationDuration
        : 500,
    scoreAnimationDuration:
      typeof board.scoreAnimationDuration === "number" && board.scoreAnimationDuration > 0
        ? board.scoreAnimationDuration
        : 220,
    elementShadow: board.elementShadow !== false,
    textShadow: board.textShadow !== false,
    textStroke: board.textStroke === true,
    textStrokeColor: /^#[0-9a-fA-F]{6}$/.test(String(board.textStrokeColor || ""))
      ? String(board.textStrokeColor)
      : "#000000",
    textStrokeWidth: Math.max(
      1,
      Math.min(8, Number(board.textStrokeWidth) || 1),
    ),
    titleOffsetY: Number.isFinite(Number(board.titleOffsetY))
      ? Number(board.titleOffsetY)
      : 0,
    sideOffsetY: Number.isFinite(Number(board.sideOffsetY))
      ? Number(board.sideOffsetY)
      : 0,
    previewResolution: normalizePreviewResolution(board.previewResolution),
    formatOffset: normalizeFormatOffset(
      board.formatOffset ?? DEFAULT_FORMAT_OFFSET,
    ),
    syncWithQueue: board.syncWithQueue === true,
    swapSidesSeq: Number(board.swapSidesSeq) || 0,
    titlePlateImage: board.titlePlateImage ?? "",
    formatPlateImage: board.formatPlateImage ?? "",
    plateBackdropImage: board.plateBackdropImage ?? "",
    plateBackdropEnabled: board.plateBackdropEnabled !== false,
    seamlessPlates: board.seamlessPlates === true,
    P1: board.P1 ?? defaultScoreboardSide("P1"),
    P2: board.P2 ?? defaultScoreboardSide("P2"),
  };
}
