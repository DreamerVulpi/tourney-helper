export const PREVIEW_RESOLUTIONS = [
  { value: "1920x1080", width: 1920, height: 1080, label: "16:9 · 1920 × 1080" },
  { value: "1280x720", width: 1280, height: 720, label: "16:9 · 1280 × 720" },
  { value: "2560x1440", width: 2560, height: 1440, label: "16:9 · 2560 × 1440" },
  { value: "3840x2160", width: 3840, height: 2160, label: "16:9 · 3840 × 2160" },
  { value: "1920x1200", width: 1920, height: 1200, label: "16:10 · 1920 × 1200" },
  { value: "2560x1080", width: 2560, height: 1080, label: "21:9 · 2560 × 1080" },
  { value: "3440x1440", width: 3440, height: 1440, label: "21:9 · 3440 × 1440" },
  { value: "1440x1080", width: 1440, height: 1080, label: "4:3 · 1440 × 1080" },
  { value: "1080x1080", width: 1080, height: 1080, label: "1:1 · 1080 × 1080" },
  { value: "1080x1920", width: 1080, height: 1920, label: "9:16 · 1080 × 1920" },
];

export const DEFAULT_PREVIEW_RESOLUTION = PREVIEW_RESOLUTIONS[0].value;

export function normalizePreviewResolution(value) {
  return PREVIEW_RESOLUTIONS.some((item) => item.value === value)
    ? value
    : DEFAULT_PREVIEW_RESOLUTION;
}
