import React from "react";
import { Link2, Trophy } from "lucide-react";
import { siDiscord, siStartdotgg, siTelegram } from "simple-icons";

const normalizePlatform = (value) =>
  String(value ?? "")
    .trim()
    .toLowerCase()
    .replace(/[.\s_-]/g, "");

const normalizeLabel = (value) =>
  String(value ?? "").trim() || "—";

const PLATFORM_META = {
  startgg: {
    label: "Start.gg",
    icon: siStartdotgg,
    colorClass: "border-sky-400/40 bg-sky-400/10 text-sky-400",
  },
  challonge: {
    label: "Challonge",
    fallbackIcon: Trophy,
    colorClass: "border-amber-500/40 bg-amber-500/10 text-amber-500",
  },
  discord: {
    label: "Discord",
    icon: siDiscord,
    colorClass: "border-[#5561f5]/40 bg-[#5561f5]/10 text-[#5561f5]",
  },
  telegram: {
    label: "Telegram",
    icon: siTelegram,
    colorClass: "border-[#229ED9]/40 bg-[#229ED9]/10 text-[#229ED9]",
  },
};

const BrandIcon = ({ icon }) => (
  <svg
    role="img"
    viewBox="0 0 24 24"
    width={12}
    height={12}
    fill="currentColor"
    aria-hidden="true"
    className="shrink-0"
  >
    <path d={icon.path} />
  </svg>
);

const PlatformChip = ({ platform, kind = "tournament" }) => {
  const raw = normalizeLabel(platform);
  if (raw === "—") {
    return <span className="text-slate-500">—</span>;
  }

  const key = normalizePlatform(platform);
  const meta = PLATFORM_META[key];
  const label = meta?.label ?? raw;
  const FallbackIcon = meta?.fallbackIcon ?? (kind === "delivery" ? Link2 : Trophy);

  const colorClass =
    meta?.colorClass ??
    (kind === "delivery"
      ? "border-purple-500/30 bg-purple-600/10 text-purple-500"
      : "border-blue-500/30 bg-blue-600/10 text-blue-500");

  return (
    <span
      title={label}
      className={`inline-flex max-w-full items-center gap-1.5 rounded-lg border px-2 py-1 text-[9px] font-black uppercase italic ${colorClass}`}
    >
      {meta?.icon ? <BrandIcon icon={meta.icon} /> : <FallbackIcon size={12} className="shrink-0" />}
      <span className="min-w-0 truncate">{label}</span>
    </span>
  );
};

export default PlatformChip;
