import React from "react";
import { CheckCircle2, Clock, Clock3, Loader2, XCircle } from "lucide-react";
import { DeclineActorButton } from "./DeclineActorButton.jsx";

const STATE_META = {
  1: {
    icon: Clock3,
    labelKey: "SentSetStatePending",
    colorClass: "border-amber-500/40 bg-amber-500/10 text-amber-500",
  },
  2: {
    icon: Loader2,
    labelKey: "SentSetStateInProgress",
    colorClass: "border-sky-400/40 bg-sky-400/10 text-sky-400",
  },
  3: {
    icon: CheckCircle2,
    labelKey: "SentSetStateCompleted",
    colorClass: "border-green-500/40 bg-green-500/10 text-green-500",
  },
};

const formatSentSetDateTime = (value, lang) => {
  if (!value || String(value).startsWith("0001")) {
    return "";
  }

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }

  return date.toLocaleString(lang === "EN" ? "en-US" : "ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
};

export const SentSetStateChip = ({ value, locale, colorful = true }) => {
  const state = Number(value);
  const meta = STATE_META[state];
  if (!meta) return <span className="text-slate-500">—</span>;

  const Icon = meta.icon;
  const label = locale[meta.labelKey];

  return (
    <span
      title={label}
      className={`inline-flex max-w-full items-center gap-1.5 rounded-lg border px-2 py-1 text-[9px] font-black uppercase italic ${
        colorful
          ? meta.colorClass
          : "border-transparent bg-transparent text-slate-400"
      }`}
    >
      <Icon size={12} className="shrink-0" />
      <span className="min-w-0 truncate">{label}</span>
    </span>
  );
};

export const SentSetTimeChip = ({ value, lang }) => {
  const label = formatSentSetDateTime(value, lang);
  if (!label) {
    return <span className="text-slate-500">—</span>;
  }

  return (
    <span
      title={label}
      className="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-slate-500/30 bg-slate-500/10 px-2 py-1 text-[9px] font-black uppercase italic text-slate-400"
    >
      <Clock size={12} className="shrink-0" />
      <span className="min-w-0 truncate">{label}</span>
    </span>
  );
};

export const SentSetDeclineChip = ({
  value,
  label,
  lang,
  actor,
  locale,
  themeClasses,
}) => {
  const dateLabel = formatSentSetDateTime(value, lang);
  const title = [label, dateLabel].filter(Boolean).join(" ");

  return (
    <span
      title={title}
      className="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-red-500/40 bg-red-500/10 px-2 py-1 text-[9px] font-black uppercase italic text-red-500"
    >
      <XCircle size={12} className="shrink-0" />
      <span className="min-w-0 truncate">
        {label}
        {dateLabel ? ` ${dateLabel}` : ""}
      </span>
      <DeclineActorButton
        actor={actor}
        locale={locale}
        themeClasses={themeClasses}
      />
    </span>
  );
};
