export const DEFAULT_FORMAT_OFFSET = 95;
export const MIN_FORMAT_OFFSET = 0;
export const MAX_FORMAT_OFFSET = 500;
export const FORMAT_OFFSET_STEP = 5;

export function normalizeFormatOffset(value) {
  const numeric = Math.round(Number(value));
  if (!Number.isFinite(numeric)) return DEFAULT_FORMAT_OFFSET;
  return Math.max(MIN_FORMAT_OFFSET, Math.min(MAX_FORMAT_OFFSET, numeric));
}
