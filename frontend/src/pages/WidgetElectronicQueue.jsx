import React, { useCallback, useEffect, useMemo, useState } from "react";
import {
  Bell,
  Check,
  Link2,
  Minus,
  Paintbrush,
  Pause,
  Pencil,
  Play,
  Plus,
  Radio,
  Search,
  Square,
  Trash2,
  Trophy,
  X,
} from "lucide-react";

import PanelTemplate from "../components/layout/PanelTemplate.jsx";
import { ActionButton } from "../components/ui/ActionButton.jsx";
import { CompactStepper } from "../components/ui/CompactStepper.jsx";
import { Field } from "../components/ui/Field.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import { TableBody } from "../components/ui/TableBody.jsx";
import { TableHeader } from "../components/ui/TableHeader.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import ElectronicQueueEntryModal from "../components/modals/ElectronicQueueEntryModal.jsx";
import ResultsExportModal from "../components/modals/ResultsExportModal.jsx";
import { ValidationModal } from "../components/ValidationModal.jsx";
import { useGetListElectronicQueueThemes } from "../hooks/WidgetElectronicQueuePanel/useGetListElectronicQueueThemes.jsx";
import { useStartToggle } from "../hooks/WidgetElectronicQueuePanel/useStartToggle.jsx";
import { useThemeClasses } from "../hooks/App/useThemeClasses";
import { useAppStore } from "../store/useAppStore";
import { getLaunchButtonStyle, getThemeClasses } from "../utils/themeClasses";
import { FORMAT_OPTIONS } from "../utils/formatMatches.js";
import { debounce } from "../utils/debounce.jsx";
import {
  AddElectronicQueueEntry,
  DeleteElectronicQueueEntry,
  EditElectronicQueueEntry,
  ExportElectronicQueueLobbyResults,
  ExportElectronicQueueResults,
  GetElectronicQueueEntries,
  OpenElectronicQueueResultsFolder,
} from "../../wailsjs/go/application/App.js";

const FORMAT_SELECT_OPTIONS = [
  { value: "", label: "—" },
  ...FORMAT_OPTIONS,
];

const ToolbarButton = ({ icon, label, onClick, className = "" }) => (
  <button
    type="button"
    onClick={onClick}
    className={`flex shrink-0 items-center justify-center gap-2 h-11 px-4 rounded-xl
      text-[10px] font-black uppercase italic tracking-wider whitespace-nowrap
      transition-colors ${className}`}
  >
    {icon}
    <span>{label}</span>
  </button>
);

const IconAction = ({ icon, label, onClick, disabled = false, className = "" }) => (
  <button
    type="button"
    onClick={onClick}
    disabled={disabled}
    aria-label={label}
    title={label}
    className={`flex h-8 w-8 items-center justify-center rounded-lg border
      transition-colors disabled:opacity-30 disabled:cursor-not-allowed ${className}`}
  >
    {icon}
  </button>
);

const formatParticipant = (tag, name, tagOnRight = false) => {
  const teamTag = String(tag ?? "").trim();
  const participantName = String(name ?? "").trim();
  if (teamTag && participantName) {
    return tagOnRight
      ? `${participantName} [${teamTag}]`
      : `[${teamTag}] ${participantName}`;
  }
  return teamTag || participantName || "";
};

const formatVersus = (tag1, name1, tag2, name2) => {
  const first = formatParticipant(tag1, name1, false);
  const second = formatParticipant(tag2, name2, true);
  if (first && second) return `${first} VS ${second}`;
  return first || second || "—";
};

const parseScore = (value) => {
  const parsed = Number(String(value ?? "").trim().replace(",", "."));
  return Number.isFinite(parsed) ? parsed : null;
};

const getWinnerSide = (entry) => {
  if (entry?.status !== "done") return 0;
  const first = parseScore(entry.result1);
  const second = parseScore(entry.result2);
  if (first === null || second === null) return 0;
  if (first > second) return 1;
  if (second > first) return 2;
  return 0;
};

const formatResult = (first, second, dqLabel = "DQ") => {
  const value = (raw) => {
    const text = String(raw ?? "").trim();
    if (/^(dq|тп)$/i.test(text)) return dqLabel;
    return text || "0";
  };

  return `${value(first)}:${value(second)}`;
};

const STATUS_SORT_ORDER = {
  late: 0,
  in_progress: 1,
  waiting: 2,
  done: 3,
};

const clampTableScale = (value) => {
  const parsed = Number(value);
  if (!Number.isFinite(parsed)) return 150;
  return Math.max(50, Math.min(250, Math.round(parsed)));
};

const truncateText = (value, maxLength) => {
  const text = String(value ?? "").trim();
  if (text.length <= maxLength) return text;
  return `${text.slice(0, maxLength)}...`;
};

const truncateTeamTag = (value) => String(value ?? "").trim();

const truncateParticipantName = (value) => {
  const text = String(value ?? "").trim();
  return text.length > 10 ? `${text.slice(0, 10)}...` : text;
};

const TrialFlagsView = ({ flags, onToggle }) => (
  <div className="flex items-center gap-1">
    {Array.from({ length: 5 }, (_, index) => {
      const state = Number(flags?.[index]) || 0;
      const colorClass =
        state === 1
          ? "border-green-500/30 bg-green-500/10 text-green-500 hover:bg-green-500/20"
          : state === -1
            ? "border-red-500/30 bg-red-500/10 text-red-500 hover:bg-red-500/20"
            : "border-slate-500/30 bg-slate-500/10 text-slate-400 hover:bg-slate-500/20";

      return (
        <button
          key={index}
          type="button"
          onClick={() => onToggle?.(index)}
          className={`flex h-5 w-5 items-center justify-center rounded border transition-colors ${colorClass}`}
        >
          {state === 1 ? (
            <Check size={12} />
          ) : state === -1 ? (
            <X size={12} />
          ) : (
            <Minus size={12} />
          )}
        </button>
      );
    })}
  </div>
);

const ParticipantLabel = ({
  tag,
  name,
  tagOnRight = false,
  highlighted = false,
  theme,
}) => {
  const teamTag = truncateTeamTag(tag);
  const participantName = truncateParticipantName(name);
  if (!teamTag && !participantName) return null;

  const tagClass = highlighted
    ? theme === "dark"
      ? "bg-green-500/20 border-green-400/40 text-green-300"
      : "bg-green-50 border-green-300 text-green-700"
    : theme === "dark"
      ? "bg-blue-500/15 border-blue-400/30 text-blue-300"
      : "bg-blue-50 border-blue-200 text-blue-700";
  const nameClass = highlighted
    ? theme === "dark"
      ? "text-green-400"
      : "text-green-700"
    : theme === "dark"
      ? "text-white"
      : "text-slate-900";

  const tagEl = teamTag ? (
    <span
      className={`inline-flex items-center whitespace-nowrap px-1.5 py-0.5 rounded border text-[9px] font-black uppercase italic tracking-wider ${tagClass}`}
    >
      {teamTag}
    </span>
  ) : null;

  const nameEl = participantName ? (
    <span
      className={`whitespace-nowrap text-[11px] font-black uppercase italic tracking-tight ${nameClass}`}
    >
      {participantName}
    </span>
  ) : null;

  return (
    <span className="inline-flex min-w-0 items-center gap-1.5 whitespace-nowrap">
      {tagOnRight ? (
        <>
          {nameEl}
          {tagEl}
        </>
      ) : (
        <>
          {tagEl}
          {nameEl}
        </>
      )}
    </span>
  );
};

const WidgetElectronicQueue = ({
  locale,
  updateConfig,
  isProcessing,
  setIsProcessingWEQ,
  isWidgetElectronicQueueRunning,
  setIsWidgetElectronicQueueRunning,
}) => {
  const theme = useAppStore((s) => s.theme);
  const lang = useAppStore((s) => s.lang);
  const widgetBaseUrl = useAppStore((s) => s.widgetBaseUrl);
  const setStatusWidgetElectronicQueue = useAppStore(
    (s) => s.setStatusWidgetElectronicQueue,
  );
  const widgets = useAppStore((s) => s.widgets);
  const themeClasses = useThemeClasses(getThemeClasses);

  const electronicQueue = widgets?.electronicQueue ?? {};
  const themeElectronicQueue = electronicQueue.theme || "default";
  const mode =
    electronicQueue.mode === "offline" ||
    electronicQueue.mode === "lobby" ||
    electronicQueue.mode === "trial"
      ? electronicQueue.mode
      : "online";
  const onlineScale =
    Number(electronicQueue.onlineScale) > 0
      ? Number(electronicQueue.onlineScale)
      : 150;
  const offlineScale =
    Number(electronicQueue.offlineScale) > 0
      ? Number(electronicQueue.offlineScale)
      : 130;
  const lobbyScale =
    Number(electronicQueue.lobbyScale) > 0
      ? Number(electronicQueue.lobbyScale)
      : 180;
  const tableScale =
    mode === "offline"
      ? offlineScale
      : mode === "lobby"
        ? lobbyScale
        : onlineScale;
  const trialPointValue =
    Number(electronicQueue.trialPointValue) > 0
      ? Number(electronicQueue.trialPointValue)
      : 1;
  const trialFailPenalty =
    Number(electronicQueue.trialFailPenalty) > 0
      ? Number(electronicQueue.trialFailPenalty)
      : 1;
  const lobbyPointValue =
    Number(electronicQueue.lobbyPointValue) > 0
      ? Number(electronicQueue.lobbyPointValue)
      : 1;
  const lobbyWinStreakBonus =
    Number(electronicQueue.lobbyWinStreakBonus) > 0
      ? Number(electronicQueue.lobbyWinStreakBonus)
      : 1;
  const [searchQuery, setSearchQuery] = useState("");
  const [entries, setEntries] = useState([]);
  const [loading, setLoading] = useState(false);
  const [entryModal, setEntryModal] = useState({ open: false, entry: null });
  const [entrySaving, setEntrySaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [deleteLoading, setDeleteLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const [errorOpen, setErrorOpen] = useState(false);

  const [paused, setPaused] = useState(false);
  const [trialRanked, setTrialRanked] = useState(false);
  const [trialSummarizing, setTrialSummarizing] = useState(false);
  const [resultsExport, setResultsExport] = useState({ open: false, path: "" });

  const themeOptions = useGetListElectronicQueueThemes();

  const showError = useCallback((message) => {
    setErrorMessage(String(message ?? ""));
    setErrorOpen(true);
  }, []);

  const loadEntries = useCallback(async () => {
    setLoading(true);
    try {
      const items = await GetElectronicQueueEntries();
      setEntries(Array.isArray(items) ? items : []);
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setLoading(false);
    }
  }, [showError]);

  useEffect(() => {
    loadEntries();
  }, [loadEntries]);

  useEffect(() => {
    if (!isWidgetElectronicQueueRunning) {
      setPaused(false);
    }
  }, [isWidgetElectronicQueueRunning]);

  useEffect(() => {
    if (mode !== "trial" && mode !== "lobby") {
      setTrialRanked(false);
    }
  }, [mode]);

  const handleToggle = useStartToggle(
    isWidgetElectronicQueueRunning,
    setIsWidgetElectronicQueueRunning,
    isProcessing,
    setIsProcessingWEQ,
    setStatusWidgetElectronicQueue,
    widgets,
  );

  const handleModeChange = useCallback(
    (value) => {
      setTrialRanked(false);
      updateConfig("widgets", { electronicQueue: { mode: value } });
    },
    [updateConfig],
  );

  const handleThemeChange = useCallback(
    (value) => {
      const next = Array.isArray(value) ? value[0] : value;
      updateConfig("widgets", {
        electronicQueue: { theme: next || "default" },
      });
    },
    [updateConfig],
  );

  const handleTableScaleChange = useCallback(
    (value) => {
      const next = clampTableScale(value);
      const scaleKey =
        mode === "offline"
          ? "offlineScale"
          : mode === "lobby"
            ? "lobbyScale"
            : "onlineScale";

      updateConfig("widgets", {
        electronicQueue: { [scaleKey]: next },
      });
    },
    [updateConfig, mode],
  );

  const handleTrialPointValueChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(1, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { trialPointValue: next },
      });
    },
    [updateConfig],
  );

  const handleTrialFailPenaltyChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(1, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { trialFailPenalty: next },
      });
    },
    [updateConfig],
  );

  const handleLobbyPointValueChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(1, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { lobbyPointValue: next },
      });
    },
    [updateConfig],
  );

  const handleLobbyWinStreakBonusChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(1, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { lobbyWinStreakBonus: next },
      });
    },
    [updateConfig],
  );

  const trialScore = useCallback(
    (entry) => {
      const flags = Array.isArray(entry?.trialFlags)
        ? entry.trialFlags
        : [];
      const checks = flags.filter((value) => Number(value) === 1).length;
      const fails = flags.filter((value) => Number(value) === -1).length;
      return checks * trialPointValue - fails * trialFailPenalty;
    },
    [trialPointValue, trialFailPenalty],
  );

  const trialResultsRows = useMemo(() => {
    return [...entries]
      .sort(
        (a, b) =>
          trialScore(b) - trialScore(a) ||
          Number(b.id) - Number(a.id),
      )
      .map((entry, index) => {
        const first = formatParticipant(
          entry.teamTag1,
          entry.participantName1,
          false,
        );
        const second = formatParticipant(
          entry.teamTag2,
          entry.participantName2,
          true,
        );
        const useFirst = Boolean(first) || !second;

        return {
          id: entry.id ?? `trial-${index}`,
          place: index + 1,
          score: trialScore(entry),
          tag: useFirst ? entry.teamTag1 : entry.teamTag2,
          name: useFirst ? entry.participantName1 : entry.participantName2,
        };
      });
  }, [entries, trialScore]);

  const lobbyResultsRows = useMemo(() => {
    const totals = new Map();
    const streaks = new Map();

    const keyFor = (tag, name) =>
      `${String(tag ?? "").trim().toLowerCase()}|${String(name ?? "").trim().toLowerCase()}`;

    const ensureParticipant = (tag, name) => {
      const cleanTag = String(tag ?? "").trim();
      const cleanName = String(name ?? "").trim();
      if (!cleanTag && !cleanName) return null;

      const key = keyFor(cleanTag, cleanName);
      if (!totals.has(key)) {
        totals.set(key, {
          key,
          tag: cleanTag,
          name: cleanName,
          score: 0,
        });
      }
      return totals.get(key);
    };

    const ordered = [...entries].sort(
      (a, b) => Number(a.id) - Number(b.id),
    );

    ordered.forEach((entry) => {
      const score1 = parseScore(entry.result1) ?? 0;
      const score2 = parseScore(entry.result2) ?? 0;

      const first = ensureParticipant(
        entry.teamTag1,
        entry.participantName1,
      );
      const second = ensureParticipant(
        entry.teamTag2,
        entry.participantName2,
      );

      if (first) first.score += score1 * lobbyPointValue;
      if (second) second.score += score2 * lobbyPointValue;

      if (score1 > score2) {
        if (first) {
          const streak = (streaks.get(first.key) || 0) + 1;
          streaks.set(first.key, streak);
          first.score += lobbyWinStreakBonus * Math.max(0, streak - 1);
        }
        if (second) streaks.set(second.key, 0);
      } else if (score2 > score1) {
        if (second) {
          const streak = (streaks.get(second.key) || 0) + 1;
          streaks.set(second.key, streak);
          second.score += lobbyWinStreakBonus * Math.max(0, streak - 1);
        }
        if (first) streaks.set(first.key, 0);
      }
    });

    return Array.from(totals.values())
      .sort(
        (a, b) =>
          b.score - a.score ||
          `${a.tag} ${a.name}`.localeCompare(`${b.tag} ${b.name}`),
      )
      .map((row, index) => ({
        ...row,
        place: index + 1,
      }));
  }, [entries, lobbyPointValue, lobbyWinStreakBonus]);

  const summaryRows = mode === "lobby" ? lobbyResultsRows : trialResultsRows;

  const handleSaveEntry = useCallback(
    async (entry) => {
      setEntrySaving(true);
      try {
        if (entry?.id) {
          await EditElectronicQueueEntry(entry);
        } else {
          await AddElectronicQueueEntry(entry);
        }
        setEntryModal({ open: false, entry: null });
        await loadEntries();
      } catch (err) {
        showError(err?.message ?? err);
      } finally {
        setEntrySaving(false);
      }
    },
    [loadEntries, showError],
  );

  const handleDeleteEntry = useCallback(async () => {
    if (!deleteTarget?.id) return;
    setDeleteLoading(true);
    try {
      await DeleteElectronicQueueEntry(deleteTarget.id);
      setDeleteTarget(null);
      await loadEntries();
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setDeleteLoading(false);
    }
  }, [deleteTarget, loadEntries, showError]);

  const handleAlert = useCallback(
    async (entry) => {
      if (!entry?.id || !widgetBaseUrl || !isWidgetElectronicQueueRunning) {
        return;
      }

      try {
        const res = await fetch(
          `${widgetBaseUrl}/widgets/electronic-queue/alert`,
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id: entry.id }),
          },
        );
        if (!res.ok) {
          throw new Error(await res.text());
        }
      } catch (err) {
        showError(err?.message ?? err);
      }
    },
    [widgetBaseUrl, isWidgetElectronicQueueRunning, showError],
  );

  const statusLabel = useCallback(
    (status) => {
      switch (status) {
        case "waiting":
          return locale.StatusWaiting;
        case "in_progress":
          return locale.StatusInProgress;
        case "done":
          return locale.StatusDone;
        case "late":
          return locale.StatusLate;
        default:
          return status || "—";
      }
    },
    [locale],
  );

  const statusRowClass = useCallback(
    (entry) => {
      if (theme === "dark") {
        switch (entry.status) {
          case "late":
            return "bg-red-500/10";
          case "done":
            return "bg-slate-500/10";
          case "in_progress":
            return "bg-blue-500/10";
          case "waiting":
            return "bg-amber-500/10";
          default:
            return "";
        }
      }

      switch (entry.status) {
        case "late":
          return "bg-red-50";
        case "done":
          return "bg-slate-100";
        case "in_progress":
          return "bg-blue-50";
        case "waiting":
          return "bg-amber-50";
        default:
          return "";
      }
    },
    [theme],
  );

  const statusOptions = useMemo(
    () => [
      { value: "waiting", label: locale.StatusWaiting },
      { value: "in_progress", label: locale.StatusInProgress },
      { value: "late", label: locale.StatusLate },
      { value: "done", label: locale.StatusDone },
    ],
    [locale],
  );

  const handleStatusChange = useCallback(
    async (entry, status) => {
      if (!entry?.id || entry.status === status) return;

      const previous = entry;
      const updated = { ...entry, status };
      setEntries((prev) =>
        prev.map((item) => (item.id === entry.id ? updated : item)),
      );

      try {
        await EditElectronicQueueEntry(updated);
      } catch (err) {
        setEntries((prev) =>
          prev.map((item) => (item.id === entry.id ? previous : item)),
        );
        showError(err?.message ?? err);
      }
    },
    [showError],
  );

  const handleTrialFlagToggle = useCallback(
    async (entry, index) => {
      if (!entry?.id) return;

      const previous = entry;
      const updated = {
        ...entry,
        trialFlags: Array.from({ length: 5 }, (_, flagIndex) => {
          if (flagIndex !== index) {
            return Number(entry.trialFlags?.[flagIndex]) || 0;
          }

          const current = Number(entry.trialFlags?.[index]) || 0;
          return current === 1 ? -1 : current === -1 ? 0 : 1;
        }),
      };

      setEntries((prev) =>
        prev.map((item) => (item.id === entry.id ? updated : item)),
      );

      try {
        await EditElectronicQueueEntry(updated);
      } catch (err) {
        setEntries((prev) =>
          prev.map((item) => (item.id === entry.id ? previous : item)),
        );
        showError(err?.message ?? err);
      }
    },
    [showError],
  );

  const handleBroadcastToggle = useCallback(
    async (entry) => {
      if (!entry?.id) return;

      const previous = entry;
      const updated = { ...entry, broadcast: !entry.broadcast };
      setEntries((prev) =>
        prev.map((item) => (item.id === entry.id ? updated : item)),
      );

      try {
        await EditElectronicQueueEntry(updated);
      } catch (err) {
        setEntries((prev) =>
          prev.map((item) => (item.id === entry.id ? previous : item)),
        );
        showError(err?.message ?? err);
      }
    },
    [showError],
  );

  const debouncedFormatSave = useMemo(
    () =>
      debounce(async (entry) => {
        try {
          await EditElectronicQueueEntry(entry);
        } catch (err) {
          showError(err?.message ?? err);
          loadEntries();
        }
      }, 500),
    [showError, loadEntries],
  );

  const handleFormatChange = useCallback(
    (entry, format) => {
      if (!entry?.id) return;

      const updated = { ...entry, format };
      setEntries((prev) =>
        prev.map((item) => (item.id === entry.id ? updated : item)),
      );
      debouncedFormatSave(updated);
    },
    [debouncedFormatSave],
  );

  const handleSummarizeTrial = useCallback(async () => {
    if (trialSummarizing) return;

    if (trialRanked) {
      setTrialRanked(false);
      return;
    }

    setTrialSummarizing(true);

    try {
      await new Promise((resolve) => setTimeout(resolve, 1000));
      setTrialRanked(true);

      const path =
        mode === "lobby"
          ? await ExportElectronicQueueLobbyResults(
              lobbyPointValue,
              lobbyWinStreakBonus,
              lang,
            )
          : await ExportElectronicQueueResults(
              trialPointValue,
              trialFailPenalty,
              lang,
            );
      setResultsExport({ open: true, path: path || "" });
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setTrialSummarizing(false);
    }
  }, [
    trialRanked,
    trialSummarizing,
    mode,
    trialPointValue,
    trialFailPenalty,
    lobbyPointValue,
    lobbyWinStreakBonus,
    lang,
    showError,
  ]);

  const handleOpenResultsFolder = useCallback(() => {
    OpenElectronicQueueResultsFolder().catch((err) => {
      showError(err?.message ?? err);
    });
  }, [showError]);

  const columnWeights = useMemo(() => {
    const weights = {
      tableId: Math.max(locale.TableID.length, 5),
      matchId: Math.max(locale.MatchID.length, 5),
      startAt: Math.max(locale.StartAt.length, 6),
      format: Math.max(locale.MatchFormat.length, 6),
      participants: Math.max(locale.Participants.length, 20),
      results: Math.max(locale.Results.length, 6),
      status: Math.max(locale.Status.length, 8),
      trial: 14,
      options: Math.max(locale.Options.length, 9),
    };

    entries.forEach((entry) => {
      weights.tableId = Math.max(
        weights.tableId,
        truncateText(entry.tableId || "—", 5).length,
      );
      weights.matchId = Math.max(
        weights.matchId,
        truncateText(entry.matchId || "—", 5).length,
      );
      weights.startAt = Math.max(
        weights.startAt,
        truncateText(entry.startAt || "—", 8).length,
      );
      weights.format = Math.max(
        weights.format,
        String(entry.format || "—").trim().length,
      );

      const firstParticipant = [
        truncateTeamTag(entry.teamTag1),
        truncateParticipantName(entry.participantName1),
      ]
        .filter(Boolean)
        .join(" ");
      const secondParticipant = [
        truncateTeamTag(entry.teamTag2),
        truncateParticipantName(entry.participantName2),
      ]
        .filter(Boolean)
        .join(" ");
      const participantsText =
        mode === "trial"
          ? firstParticipant || secondParticipant
          : firstParticipant && secondParticipant
            ? `${firstParticipant} VS ${secondParticipant}`
            : firstParticipant || secondParticipant;

      weights.participants = Math.max(
        weights.participants,
        participantsText.length + 4,
      );
      weights.results = Math.max(
        weights.results,
        truncateText(formatResult(entry.result1, entry.result2, locale.DQ), 7).length,
      );
      weights.status = Math.max(
        weights.status,
        statusLabel(entry.status).length,
      );
    });

    weights.results = Math.max(weights.results + 4, 10);
    weights.status = Math.max(weights.status + 8, 24);
    weights.options =
      mode === "trial" ? 7 : mode === "lobby" ? 13 : Math.max(weights.options + 8, 18);

    return weights;
  }, [entries, locale, statusLabel, mode]);

  const filteredEntries = useMemo(() => {
    const query = searchQuery.trim().toLowerCase();
    let list = query
      ? entries.filter((entry) => {
          const haystack = [
            entry.tableId,
            entry.matchId,
            entry.startAt,
            entry.format,
            statusLabel(entry.status),
            entry.status,
            entry.teamTag1,
            entry.participantName1,
            entry.teamTag2,
            entry.participantName2,
            entry.result1,
            entry.result2,
            formatVersus(
              entry.teamTag1,
              entry.participantName1,
              entry.teamTag2,
              entry.participantName2,
            ),
          ]
            .join(" ")
            .toLowerCase();
          return haystack.includes(query);
        })
      : [...entries];

    if (mode === "trial" && trialRanked) {
      list.sort(
        (a, b) =>
          trialScore(b) - trialScore(a) ||
          String(b.createdAt).localeCompare(String(a.createdAt)) ||
          Number(b.id) - Number(a.id),
      );
    } else {
      list.sort(
        (a, b) =>
          (STATUS_SORT_ORDER[a.status] ?? 4) -
            (STATUS_SORT_ORDER[b.status] ?? 4) ||
          Number(b.id) - Number(a.id),
      );
    }

    return list;
  }, [
    entries,
    searchQuery,
    statusLabel,
    mode,
    trialRanked,
    trialScore,
  ]);

  const columns = useMemo(() => {
    const allColumns = [
      {
        key: "tableId",
        size: columnWeights.tableId,
        header: locale.TableID,
        render: (entry) => (
          <span className="font-mono text-slate-400 font-bold">
            {truncateText(entry.tableId || "—", 5)}
          </span>
        ),
      },
      {
        key: "matchId",
        size: columnWeights.matchId,
        header: locale.MatchID,
        render: (entry) => (
          <span className="font-mono text-[11px] font-bold italic opacity-80">
            {truncateText(entry.matchId || "—", 5)}
          </span>
        ),
      },
      {
        key: "startAt",
        size: columnWeights.startAt,
        header: locale.StartAt,
        tdClassName: "font-mono text-[11px] italic opacity-80 whitespace-nowrap",
        render: (entry) => truncateText(entry.startAt || "—", 8),
      },
      {
        key: "format",
        size: columnWeights.format,
        header: locale.MatchFormat,
        render: (entry) => (
          <Field
            variant="combobox"
            value={entry.format || ""}
            onChange={(value) => handleFormatChange(entry, value)}
            items={FORMAT_SELECT_OPTIONS}
            themeClasses={themeClasses}
            height="1.9rem"
          />
        ),
      },
      {
        key: "trial",
        size: columnWeights.trial,
        header: locale.TrialMode,
        thStyle: { paddingLeft: 0 },
        render: (entry) => (
          <TrialFlagsView
            flags={entry.trialFlags}
            onToggle={(index) => handleTrialFlagToggle(entry, index)}
          />
        ),
      },
      {
        key: "participants",
        size: columnWeights.participants,
        header: mode === "trial" ? locale.Participant : locale.Participants,
        render: (entry) => {
          const first = formatParticipant(
            entry.teamTag1,
            entry.participantName1,
            false,
          );
          const second = formatParticipant(
            entry.teamTag2,
            entry.participantName2,
            true,
          );
          const winner = getWinnerSide(entry);

          if (!first && !second) {
            return <span className="text-[11px] opacity-50">—</span>;
          }

          if (mode === "trial") {
            const useFirst = Boolean(first) || !second;
            return (
              <div className="flex min-w-0 flex-nowrap items-center gap-1.5 whitespace-nowrap text-[11px] font-bold leading-snug">
                <ParticipantLabel
                  tag={useFirst ? entry.teamTag1 : entry.teamTag2}
                  name={
                    useFirst
                      ? entry.participantName1
                      : entry.participantName2
                  }
                  highlighted={
                    winner === (useFirst ? 1 : 2)
                  }
                  theme={theme}
                />
              </div>
            );
          }

          return (
            <div className="flex min-w-0 flex-nowrap items-center gap-1.5 whitespace-nowrap text-[11px] font-bold leading-snug">
              <ParticipantLabel
                tag={entry.teamTag1}
                name={entry.participantName1}
                highlighted={winner === 1}
                theme={theme}
              />
              {first && second && (
                <span className="text-[9px] font-black uppercase italic tracking-widest opacity-50">
                  VS
                </span>
              )}
              <ParticipantLabel
                tag={entry.teamTag2}
                name={entry.participantName2}
                tagOnRight
                highlighted={winner === 2}
                theme={theme}
              />
            </div>
          );
        },
      },
      {
        key: "results",
        size: columnWeights.results,
        header: locale.Results,
        thStyle: { paddingLeft: 0 },
        render: (entry) => {
          const winner = getWinnerSide(entry);
          const resultClass = winner
            ? theme === "dark"
              ? "bg-green-500/20 border-green-400/40 text-green-300"
              : "bg-green-50 border-green-300 text-green-700"
            : theme === "dark"
              ? "bg-blue-500/15 border-blue-400/30 text-blue-300"
              : "bg-blue-50 border-blue-200 text-blue-700";

          return (
            <span
              className={`inline-flex items-center whitespace-nowrap rounded border px-2 py-0.5 font-mono text-[10px] font-black italic tracking-wider ${resultClass}`}
            >
              {truncateText(formatResult(entry.result1, entry.result2, locale.DQ), 7)}
            </span>
          );
        },
      },
      {
        key: "status",
        size: columnWeights.status,
        header: locale.Status,
        thStyle: { paddingLeft: 0 },
        render: (entry) => {
          const items = statusOptions.some(
            (option) => option.value === entry.status,
          )
            ? statusOptions
            : [
                ...(entry.status
                  ? [{ value: entry.status, label: entry.status }]
                  : []),
                ...statusOptions,
              ];

          return (
            <Field
              variant="select"
              value={entry.status}
              onChange={(value) => handleStatusChange(entry, value)}
              items={items}
              themeClasses={themeClasses}
              height="1.9rem"
            />
          );
        },
      },
      {
        key: "options",
        size: columnWeights.options,
        header: locale.Options,
        thStyle: { paddingLeft: 0 },
        tdStyle:
          mode === "trial" || mode === "lobby"
            ? { paddingLeft: 0 }
            : undefined,
        render: (entry) => (
          <div
            className={`flex items-center ${
              mode === "trial" || mode === "lobby"
                ? "justify-start gap-0.5"
                : "justify-end gap-1"
            }`}
          >
            <IconAction
              icon={<Radio size={13} />}
              label={locale.BroadcastLabel}
              onClick={() => handleBroadcastToggle(entry)}
              className={
                entry.broadcast
                  ? "border-purple-400/40 bg-purple-600/25 text-purple-300"
                  : "border-purple-500/20 bg-purple-500/10 text-purple-400 hover:bg-purple-500/20"
              }
            />
            <IconAction
              icon={<Bell size={13} />}
              label={locale.Alert}
              disabled={!isWidgetElectronicQueueRunning}
              onClick={() => handleAlert(entry)}
              className="bg-amber-500/10 text-amber-500 border-amber-500/20 hover:bg-amber-500/20"
            />
            <IconAction
              icon={<Pencil size={13} />}
              label={locale.Edit}
              onClick={() => setEntryModal({ open: true, entry })}
              className="bg-blue-600/10 text-blue-500 border-blue-500/20 hover:bg-blue-600 hover:text-white"
            />
            <IconAction
              icon={<Trash2 size={13} />}
              label={locale.Delete}
              onClick={() => setDeleteTarget(entry)}
              className="bg-red-600/10 text-red-500 border-red-500/20 hover:bg-red-600 hover:text-white"
            />
          </div>
        ),
      },
    ];

    const visibleKeys = new Set(["format", "participants", "options"]);

    if (mode === "trial") {
      visibleKeys.add("trial");
    } else {
      visibleKeys.add("status");

      if (mode === "offline") {
        visibleKeys.add("tableId");
        visibleKeys.add("matchId");
        visibleKeys.add("startAt");
        visibleKeys.add("results");
      } else if (mode === "online") {
        visibleKeys.add("matchId");
        visibleKeys.add("results");
      } else if (mode === "lobby") {
        visibleKeys.add("results");
      }
    }

    const filtered = allColumns.filter((column) =>
      visibleKeys.has(column.key),
    );

    if (mode === "trial") {
      const order = ["participants", "format", "trial", "options"];
      filtered.sort(
        (a, b) => order.indexOf(a.key) - order.indexOf(b.key),
      );
    }

    return filtered;
  }, [
    locale,
    statusLabel,
    theme,
    themeClasses,
    statusOptions,
    handleStatusChange,
    handleFormatChange,
    handleTrialFlagToggle,
    handleBroadcastToggle,
    handleAlert,
    isWidgetElectronicQueueRunning,
    columnWeights,
    mode,
  ]);

  const trialResultColumns = useMemo(
    () => [
      {
        key: "place",
        size: 0.6,
        header: locale.PlaceLabel,
        thClassName: "text-center",
        tdClassName: "text-center font-black tabular-nums",
        render: (row) => row.place,
      },
      {
        key: "score",
        size: 1.4,
        header: locale.TotalPointsLabel,
        thClassName: "text-center",
        tdClassName: "text-center font-mono font-black tabular-nums",
        render: (row) => row.score,
      },
      {
        key: "participant",
        size: 3,
        header: locale.Participant,
        render: (row) => (
          <ParticipantLabel
            tag={row.tag}
            name={row.name}
            theme={theme}
          />
        ),
      },
    ],
    [locale, theme],
  );

  const emptyTableLocale = useMemo(
    () => ({
      Table: {
        NoData: locale.NoEntriesTitle,
        NoDataAccordingFilters: locale.NoEntriesDescription,
      },
    }),
    [locale],
  );

  const widgetCacheKey = useMemo(() => Date.now().toString(36), []);

  const embedUrl = useMemo(() => {
    if (!widgetBaseUrl) return "";
    const params = new URLSearchParams();
    params.set("theme", themeElectronicQueue);
    params.set("mode", mode);
    if (lang) params.set("lang", lang);
    params.set("v", widgetCacheKey);
    return `${widgetBaseUrl}/widgets/electronic-queue?${params.toString()}`;
  }, [widgetBaseUrl, themeElectronicQueue, mode, lang, widgetCacheKey]);

  const widgetState = useMemo(
    () => ({
      theme: themeElectronicQueue,
      mode,
      paused,
      scale: tableScale,
      lang,
      trialPointValue,
      trialFailPenalty,
      trialRanked,
      lobbyPointValue,
      lobbyWinStreakBonus,
    }),
    [
      themeElectronicQueue,
      mode,
      paused,
      tableScale,
      lang,
      trialPointValue,
      trialFailPenalty,
      trialRanked,
      lobbyPointValue,
      lobbyWinStreakBonus,
    ],
  );

  useEffect(() => {
    if (!isWidgetElectronicQueueRunning || !widgetBaseUrl) return;

    const syncTimer = setTimeout(() => {
      fetch(`${widgetBaseUrl}/widgets/electronic-queue/state`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(widgetState),
      }).catch((err) => {
        console.warn("[electronic-queue] state sync failed:", err);
      });
    }, 80);

    return () => clearTimeout(syncTimer);
  }, [isWidgetElectronicQueueRunning, widgetBaseUrl, widgetState]);

  const isStartDisabled = isProcessing || isWidgetElectronicQueueRunning;
  const isStopDisabled = isProcessing;
  const getButtonStyle = getLaunchButtonStyle(
    isWidgetElectronicQueueRunning,
    false,
  );
  const showSummary = (mode === "trial" || mode === "lobby") && trialRanked;

  const deleteMessage = useMemo(() => {
    const parts = String(locale.DeleteEntryMessage || "").split("%v");
    const name =
      deleteTarget?.matchId ||
      deleteTarget?.tableId ||
      `#${deleteTarget?.id ?? ""}`;
    return (
      <>
        {parts[0]}
        <span className="text-red-500 font-black italic">{name}</span>
        {parts[1] ?? ""}
      </>
    );
  }, [locale.DeleteEntryMessage, deleteTarget]);

  return (
    <PanelTemplate themeClasses={themeClasses}>
      <div className="w-full flex-1 min-h-0 flex flex-col gap-4">
        {/* Toolbar */}
        <div className="flex flex-col lg:flex-row lg:flex-nowrap items-center gap-2 w-full">
          <ToolbarButton
            icon={<Plus size={16} />}
            label={locale.AddField}
            onClick={() => setEntryModal({ open: true, entry: null })}
            className="bg-blue-700 hover:bg-blue-600 text-white"
          />

          <div className="relative w-full min-w-0 lg:flex-1">
            <Search
              size={16}
              className="absolute left-5 top-1/2 -translate-y-1/2 text-slate-500"
            />
            <input
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              type="text"
              placeholder={locale.SearchLabel}
              className={`w-full pl-12 pr-6 h-11 rounded-xl border text-[12px] font-bold outline-none focus:ring-2 focus:ring-blue-600/20 ${
                theme === "dark"
                  ? "bg-black/40 border-white/10 text-white"
                  : "bg-white border-slate-200"
              }`}
            />
          </div>

          <div
            className={`shrink-0 ${
              String(lang).toUpperCase() === "RU" ? "w-96" : "w-80"
            }`}
          >
            <ToggleSwitch
              compact
              dense
              label={
                <>
                  {locale.ModeLabel}
                  <HelpHint
                    hint={locale.ModeHint}
                    themeClasses={themeClasses}
                  />
                </>
              }
              value={mode}
              options={[
                { value: "online", label: locale.OnlineMode },
                { value: "offline", label: locale.OfflineMode },
                { value: "lobby", label: locale.LobbyMode },
                { value: "trial", label: locale.TrialMode },
              ]}
              color="amber"
              themeClasses={themeClasses}
              onChange={handleModeChange}
            />
          </div>
        </div>

        {/* Electronic queue table */}
        <div className="relative flex-1 min-h-0 flex flex-col">
          {showSummary ? (
            <>
              <div className="flex shrink-0 items-center justify-center py-2">
                <span className="text-sm font-black uppercase italic tracking-wider">
                  {locale.ResultsTableTitle}
                </span>
              </div>

              <div
                className={`${
                  theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                } border-b border-white/5 overflow-hidden shrink-0`}
              >
                <table className="w-full text-left text-[11px] table-fixed">
                  <TableHeader columns={trialResultColumns} theme={theme} />
                </table>
              </div>

              <div className="flex-1 min-h-0 overflow-auto custom-scrollbar pb-16">
                <table className="w-full text-left text-[11px] table-fixed border-collapse">
                  <TableBody
                    players={summaryRows}
                    columns={trialResultColumns}
                    locale={emptyTableLocale}
                    loading={loading}
                  />
                </table>
              </div>
            </>
          ) : (
            <>
              {/* Header table */}
              <div
                className={`${
                  theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                } border-b border-white/5 overflow-hidden shrink-0`}
              >
                <table className="w-full text-left text-[11px] table-fixed">
                  <TableHeader columns={columns} theme={theme} />
                </table>
              </div>

              {/* Body table */}
              <div className="flex-1 min-h-0 overflow-auto custom-scrollbar pb-16">
                <table className="w-full text-left text-[11px] table-fixed border-collapse">
                  <TableBody
                    players={filteredEntries}
                    columns={columns}
                    locale={emptyTableLocale}
                    loading={loading}
                    rowClassName={statusRowClass}
                  />
                </table>
              </div>
            </>
          )}

          {isWidgetElectronicQueueRunning && embedUrl && (
            <div className="absolute bottom-4 left-4 z-10 w-80">
              <Field
                solid
                variant="copy"
                icon={Link2}
                iconHint={locale.LinkOfWidgetHint}
                value={embedUrl}
                height="2rem"
                themeClasses={themeClasses}
              />
            </div>
          )}

        </div>

        <div className="flex shrink-0 items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <div className="w-40 shrink-0">
              <Field
                variant="select"
                icon={Paintbrush}
                label={
                  <>
                    {locale.ListOfThemes}
                    <HelpHint
                      hint={locale.ThemeHint}
                      themeClasses={themeClasses}
                    />
                  </>
                }
                value={themeElectronicQueue}
                onChange={handleThemeChange}
                items={themeOptions}
                themeClasses={themeClasses}
                height="2rem"
              />
            </div>

            <div className="w-40 shrink-0">
              <div className="space-y-1.5">
                <label
                  className={`block whitespace-nowrap px-1 text-xs font-black uppercase italic ${themeClasses.label}`}
                >
                  {locale.ScaleShortLabel}
                  <HelpHint
                    hint={locale.ScaleHint}
                    themeClasses={themeClasses}
                  />
                </label>
                <div
                  className={`flex items-center rounded-xl border px-3 ${themeClasses.field}`}
                  style={{ height: "2rem" }}
                >
                  <CompactStepper
                    bare
                    value={tableScale}
                    min={50}
                    max={250}
                    step={5}
                    onChange={handleTableScaleChange}
                    formatValue={(value) => `${Math.round(value)}%`}
                    resetValue={
                      mode === "offline" ? 130 : mode === "lobby" ? 180 : 150
                    }
                    resetLabel={locale.ScaleReset}
                    themeClasses={themeClasses}
                  />
                </div>
              </div>
            </div>

            {(mode === "trial" || mode === "lobby") && (
              <>
                {mode === "trial" && (
                  <>
                    <div className="w-44 shrink-0">
                      <Field
                        icon={Check}
                        isNumber
                        label={locale.TrialPointValueLabel}
                        value={String(trialPointValue)}
                        onChange={handleTrialPointValueChange}
                        themeClasses={themeClasses}
                        height="2rem"
                      />
                    </div>
                    <div className="w-48 shrink-0">
                      <Field
                        icon={X}
                        isNumber
                        label={locale.TrialFailPenaltyLabel}
                        value={String(trialFailPenalty)}
                        onChange={handleTrialFailPenaltyChange}
                        themeClasses={themeClasses}
                        height="2rem"
                      />
                    </div>
                  </>
                )}
                {mode === "lobby" && (
                  <>
                    <div className="w-44 shrink-0">
                      <Field
                        icon={Check}
                        isNumber
                        label={locale.LobbyPointValueLabel}
                        value={String(lobbyPointValue)}
                        onChange={handleLobbyPointValueChange}
                        themeClasses={themeClasses}
                        height="2rem"
                      />
                    </div>
                    <div className="w-48 shrink-0">
                      <Field
                        icon={Trophy}
                        isNumber
                        label={locale.LobbyWinStreakLabel}
                        value={String(lobbyWinStreakBonus)}
                        onChange={handleLobbyWinStreakBonusChange}
                        themeClasses={themeClasses}
                        height="2rem"
                      />
                    </div>
                  </>
                )}
                <div className="flex flex-col items-center gap-0.5 self-end shrink-0">
                  <HelpHint
                    hint={locale.TrialSummarizeHint}
                    themeClasses={themeClasses}
                    className=""
                  />
                  <button
                    type="button"
                    onClick={handleSummarizeTrial}
                    disabled={trialSummarizing}
                    className={`flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border px-3 text-[10px] font-black uppercase italic transition-colors disabled:opacity-50 ${
                      trialRanked
                        ? "border-green-500 bg-green-600 text-white"
                        : themeClasses.field
                    }`}
                  >
                    <Trophy size={14} />
                    {trialRanked
                      ? locale.TrialCancelSummary
                      : locale.TrialSummarize}
                  </button>
                </div>
              </>
            )}
          </div>

          <div className="flex items-center gap-2">
            {isWidgetElectronicQueueRunning && (
              <ActionButton
                compact
                iconOnly
                title={paused ? locale.Resume : locale.Pause}
                icon={paused ? Play : Pause}
                disabled={isProcessing}
                className={
                  paused
                    ? "bg-green-600 hover:bg-green-500"
                    : "bg-amber-600 hover:bg-amber-500"
                }
                  iconClassName="fill-white"
                onClick={() => setPaused((prev) => !prev)}
              />
            )}

            <ActionButton
              compact
              iconOnly={isWidgetElectronicQueueRunning}
              title={isWidgetElectronicQueueRunning ? locale.Stop : undefined}
              icon={isWidgetElectronicQueueRunning ? Square : Play}
              loading={isProcessing}
              disabled={
                isWidgetElectronicQueueRunning
                  ? isStopDisabled
                  : isStartDisabled
              }
              className={getButtonStyle}
              iconClassName="fill-white"
              onClick={handleToggle}
            >
              {isWidgetElectronicQueueRunning ? locale.Stop : locale.Start}
            </ActionButton>
          </div>
        </div>
      </div>

      <ElectronicQueueEntryModal
        isOpen={entryModal.open}
        onClose={() => setEntryModal({ open: false, entry: null })}
        onSave={handleSaveEntry}
        entry={entryModal.entry}
        loading={entrySaving}
        locale={locale}
        themeClasses={themeClasses}
        mode={mode}
      />

      <ResultsExportModal
        isOpen={resultsExport.open}
        onClose={() => setResultsExport({ open: false, path: "" })}
        onOpenFolder={handleOpenResultsFolder}
        filePath={resultsExport.path}
        locale={locale}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={!!deleteTarget}
        onClose={() => setDeleteTarget(null)}
        onConfirm={handleDeleteEntry}
        loading={deleteLoading}
        title={locale.DeleteEntryTitle}
        message={deleteMessage}
        confirmLabel={locale.DeleteEntryConfirm}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <ValidationModal
        isOpen={errorOpen}
        onClose={() => setErrorOpen(false)}
        message={errorMessage}
        locale={{
          ErrorFillParams: locale.ErrorTitle,
          OkButtonLabel: locale.OkButtonLabel,
        }}
        themeClasses={themeClasses}
      />
    </PanelTemplate>
  );
};

export default WidgetElectronicQueue;
