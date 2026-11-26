const BO_VALUES = [1, 2, 3, 5, 7];
const EXTRA_FT_VALUES = [15, 20, 25, 50, 100];

const formats = [];

for (let i = 1; i <= 10; i++) {
  formats.push({ value: `FT${i}`, label: `FT${i}`, order: i, group: 0 });
  if (BO_VALUES.includes(i)) {
    formats.push({ value: `BO${i}`, label: `BO${i}`, order: i, group: 1 });
  }
}

EXTRA_FT_VALUES.forEach((value) => {
  formats.push({ value: `FT${value}`, label: `FT${value}`, order: value, group: 0 });
});

formats.sort((a, b) => a.order - b.order || a.group - b.group);

export const FORMAT_OPTIONS = formats.map(({ value, label }) => ({
  value,
  label,
}));

export const MATCH_FORMAT_MODES = ["all", "ft", "bo"];

export function filterFormatOptions(options, mode) {
  const normalized = MATCH_FORMAT_MODES.includes(mode) ? mode : "all";
  if (normalized === "all") return options;

  return options.filter((option) => {
    const value = String(option.value ?? "");
    if (!value) return true;
    if (!value.startsWith("FT") && !value.startsWith("BO")) return true;
    return normalized === "ft" ? value.startsWith("FT") : value.startsWith("BO");
  });
}
