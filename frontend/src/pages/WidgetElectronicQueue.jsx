import React, {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  Bell,
  Check,
  ChevronLeft,
  ChevronRight,
  Link2,
  Minus,
  Pause,
  Pencil,
  Play,
  Plus,
  Radio,
  RotateCcw,
  Search,
  Settings2,
  ShieldCog,
  Square,
  Trash2,
  Trophy,
  UserX,
  Volume2,
  VolumeX,
  X,
  FileUp,
  GripVertical,
} from "lucide-react";

import PanelTemplate from "../components/layout/PanelTemplate.jsx";
import { ActionButton } from "../components/ui/ActionButton.jsx";
import { Field } from "../components/ui/Field.jsx";
import { CopyButton } from "../components/ui/CopyButton.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import { HotkeyHint } from "../components/ui/HotkeyHint.jsx";
import { TableBody } from "../components/ui/TableBody.jsx";
import { TableHeader } from "../components/ui/TableHeader.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import ElectronicQueueEntryModal from "../components/modals/ElectronicQueueEntryModal.jsx";
import ElectronicQueueModeSettingsModal from "../components/modals/ElectronicQueueModeSettingsModal.jsx";
import ElectronicQueueImportModal from "../components/modals/ElectronicQueueImportModal.jsx";
import { SuccessModal } from "../components/modals/SuccessModal.jsx";
import TournamentBracketImportModal from "../components/modals/TournamentBracketImportModal.jsx";
import ElectronicQueueTrialDefinitionModal from "../components/modals/ElectronicQueueTrialDefinitionModal.jsx";
import ResultsExportModal from "../components/modals/ResultsExportModal.jsx";
import { ValidationModal } from "../components/ValidationModal.jsx";
import { useGetListElectronicQueueThemes } from "../hooks/WidgetElectronicQueuePanel/useGetListElectronicQueueThemes.jsx";
import { useStartToggle } from "../hooks/WidgetElectronicQueuePanel/useStartToggle.jsx";
import { useThemeClasses } from "../hooks/App/useThemeClasses";
import { useHotkeyAction } from "../hooks/App/useHotkeys.jsx";
import { comboFromEvent, normalizeHotkey, resolveHotkeys } from "../utils/hotkeys.js";
import { useAppStore } from "../store/useAppStore";
import { parseIntegrationValue } from "../utils/integrations.js";
import { getLaunchButtonStyle, getThemeClasses } from "../utils/themeClasses";
import {
  FORMAT_OPTIONS,
  filterFormatOptions,
} from "../utils/formatMatches.js";
import {
  AddElectronicQueueEntry,
  AddElectronicQueueLobbyPlayer,
  AddElectronicQueueTrialDefinition,
  DeleteElectronicQueueEntry,
  DeleteElectronicQueueLobbyPlayer,
  DeleteElectronicQueueTrialDefinition,
  EditElectronicQueueEntry,
  EditElectronicQueueTrialDefinition,
  ExportElectronicQueueImportTemplate,
  ExportElectronicQueueLobbyResults,
  ExportElectronicQueueMatchmakingResults,
  ExportElectronicQueueResults,
  FinishElectronicQueueLobbyMatch,
  LoadTournamentBracketMatchesForQueue,
  MergeElectronicQueueDuelsEntries,
  GetElectronicQueueEntries,
  GetElectronicQueueLobbyData,
  GetElectronicQueueTrialDefinitions,
  OpenElectronicQueueResultsFolder,
  OpenURL,
  ReorderElectronicQueueEntries,
  ReorderElectronicQueueLobbyPlayers,
  ResetElectronicQueueLobbyMatch,
  SetElectronicQueueLobbyPlayerAFK,
  StartElectronicQueueLobbyMatch,
  UpdateElectronicQueueLobbyCurrent,
  UpdateElectronicQueueLobbyPlayer,
} from "../../wailsjs/go/application/App.js";

const FORMAT_SELECT_OPTIONS = [
  { value: "", label: "—" },
  ...FORMAT_OPTIONS,
];

const ToolbarButton = ({ icon, label, onClick, className = "" }) => (
  <button
    type="button"
    onClick={onClick}
    className={`flex shrink-0 items-center justify-center gap-2 min-h-11 px-4 rounded-xl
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

const countEntryParticipants = (entry) => {
  const hasFirst = Boolean(
    String(entry?.teamTag1 ?? "").trim() ||
      String(entry?.participantName1 ?? "").trim(),
  );
  const hasSecond = Boolean(
    String(entry?.teamTag2 ?? "").trim() ||
      String(entry?.participantName2 ?? "").trim(),
  );
  return (hasFirst ? 1 : 0) + (hasSecond ? 1 : 0);
};

const resolveDuelDropZone = (event, target, source, allowMerge = false) => {
  const rect = event.currentTarget?.getBoundingClientRect?.();
  const ratio =
    rect && rect.height > 0
      ? (event.clientY - rect.top) / rect.height
      : 0.5;
  const inCenter = ratio >= 0.25 && ratio <= 0.75;
  const sourceCount = countEntryParticipants(source);
  const targetCount = countEntryParticipants(target);

  if (allowMerge && inCenter) {
    if (sourceCount === 1 && targetCount === 1) return "merge";
    if (sourceCount === 1 && targetCount === 2) return "invalid";
  }

  return ratio < 0.5 ? "before" : "after";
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

const normalizeLobbyCells = (values) =>
  Array.isArray(values)
    ? values.map((value) => (Number(value) === 1 ? 1 : 0))
    : [];

const normalizeLobbyBouts = (bouts) =>
  (Array.isArray(bouts) ? bouts : []).map((bout) => ({
    rounds1: normalizeLobbyCells(bout?.rounds1),
    rounds2: normalizeLobbyCells(bout?.rounds2),
    winner: [0, 1, 2].includes(Number(bout?.winner))
      ? Number(bout.winner)
      : 0,
  }));

const normalizeLobbyCurrent = (current) => ({
  format: String(current?.format ?? "").trim() || "FT2",
  player1: current?.player1 ?? null,
  player2: current?.player2 ?? null,
  rounds1: normalizeLobbyCells(current?.rounds1),
  rounds2: normalizeLobbyCells(current?.rounds2),
  bouts: normalizeLobbyBouts(current?.bouts),
  boutWins1: Math.max(0, Number(current?.boutWins1) || 0),
  boutWins2: Math.max(0, Number(current?.boutWins2) || 0),
  currentBout: Math.max(0, Number(current?.currentBout) || 0),
  result1: String(current?.result1 ?? "").trim() || "0",
  result2: String(current?.result2 ?? "").trim() || "0",
  status: current?.status || "waiting",
});

const normalizeLobbyData = (data) => ({
  players: Array.isArray(data?.players) ? data.players : [],
  current: normalizeLobbyCurrent(data?.current),
});

const emptyLobbyCurrent = normalizeLobbyCurrent(null);

const zeroLobbyCells = (length) => Array.from({ length }, () => 0);

const countLobbyBoutWins = (bouts) =>
  (Array.isArray(bouts) ? bouts : []).reduce(
    (totals, bout) => {
      if (Number(bout?.winner) === 1) totals.wins1 += 1;
      if (Number(bout?.winner) === 2) totals.wins2 += 1;
      return totals;
    },
    { wins1: 0, wins2: 0 },
  );

const padLobbyCells = (values, length) => {
  const source = normalizeLobbyCells(values);
  const result = zeroLobbyCells(length);
  for (let index = 0; index < length; index += 1) {
    result[index] = source[index] === 1 ? 1 : 0;
  }
  return result;
};

const allLobbyCellsFilled = (values, length) => {
  if (length <= 0) return false;
  for (let index = 0; index < length; index += 1) {
    if (Number(values?.[index]) !== 1) return false;
  }
  return true;
};

const getLobbyTargetWins = (format) => {
  const normalized = String(format ?? "").trim().toUpperCase();
  if (normalized.startsWith("FT")) {
    const value = Number.parseInt(normalized.slice(2), 10);
    if (Number.isFinite(value) && value > 0) return value;
  }
  if (normalized.startsWith("BO")) {
    const value = Number.parseInt(normalized.slice(2), 10);
    if (Number.isFinite(value) && value > 0) return Math.ceil(value / 2);
  }
  return 2;
};

const clampDuelScore = (value, max) => {
  const limit = Math.max(0, Math.round(Number(max) || 0));
  const numeric = Number(String(value ?? "").trim().replace(",", "."));
  if (!Number.isFinite(numeric)) return 0;
  return Math.max(0, Math.min(limit, Math.round(numeric)));
};

const nonNegativeNumber = (value, fallback) => {
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed >= 0 ? parsed : fallback;
};

const clampTableScale = (value) => {
  const parsed = Number(value);
  if (!Number.isFinite(parsed)) return 150;
  return Math.max(50, Math.min(250, Math.round(parsed)));
};

const MAX_PARTICIPANT_TAG_LENGTH = 10;
const MAX_PARTICIPANT_NAME_WITH_TAG_LENGTH = 13;
const MAX_PARTICIPANT_NAME_NO_TAG_LENGTH = 20;

const truncateWithEllipsis = (value, maxLength) => {
  const text = String(value ?? "").trim();
  if (text.length <= maxLength) return text;
  return `${text.slice(0, Math.max(0, maxLength - 3))}...`;
};

const truncateText = (value, maxLength) => {
  const text = String(value ?? "").trim();
  if (text.length <= maxLength) return text;
  return `${text.slice(0, maxLength)}...`;
};

const truncateTeamTag = (value) =>
  truncateWithEllipsis(value, MAX_PARTICIPANT_TAG_LENGTH);

const truncateParticipantName = (value, hasTag = false) =>
  truncateWithEllipsis(
    value,
    hasTag
      ? MAX_PARTICIPANT_NAME_WITH_TAG_LENGTH
      : MAX_PARTICIPANT_NAME_NO_TAG_LENGTH,
  );

const TrialFlagsView = ({ flags, onToggle, length = 5 }) => (
  <div className="flex shrink-0 items-center gap-1">
    {Array.from({ length }, (_, index) => {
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
          className={`flex h-5 w-5 shrink-0 items-center justify-center rounded border transition-colors ${colorClass}`}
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
  truncateName = true,
  wrap = false,
}) => {
  const fullTeamTag = String(tag ?? "").trim();
  const fullParticipantName = String(name ?? "").trim();
  const teamTag = truncateTeamTag(fullTeamTag);
  const participantName = truncateName
    ? truncateParticipantName(fullParticipantName, Boolean(fullTeamTag))
    : fullParticipantName;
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
      title={fullTeamTag}
      className={`inline-flex max-w-full items-center truncate whitespace-nowrap px-1.5 py-0.5 rounded border text-[9px] font-black uppercase italic tracking-wider ${tagClass}`}
    >
      {teamTag}
    </span>
  ) : null;

  const nameEl = participantName ? (
    <span
      title={fullParticipantName}
      className={`${
        wrap
          ? "whitespace-normal break-words"
          : "min-w-0 truncate whitespace-nowrap"
      } text-[11px] font-black uppercase italic tracking-tight ${nameClass}`}
    >
      {participantName}
    </span>
  ) : null;

  return (
    <span
      className={`inline-flex min-w-0 items-center gap-1.5 ${
        wrap ? "flex-wrap" : "whitespace-nowrap"
      }`}
    >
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

const LobbyCellsView = ({
  cells,
  length,
  onToggle,
  readOnly = false,
  draggable = false,
  onDragStart,
  onDragEnd,
}) => (
  <div
    className={`flex items-center gap-1 ${draggable ? "cursor-grab" : ""}`}
    draggable={draggable || undefined}
    onDragStart={draggable ? onDragStart : undefined}
    onDragEnd={draggable ? onDragEnd : undefined}
  >
    {Array.from({ length }, (_, index) => {
      const checked = Number(cells?.[index]) === 1;
      return (
        <button
          key={index}
          type="button"
          disabled={readOnly}
          onClick={readOnly ? undefined : () => onToggle?.(index)}
          className={`flex h-6 w-6 items-center justify-center rounded border transition-colors ${
            checked
              ? "border-green-500/40 bg-green-500/15 text-green-500"
              : "border-slate-500/30 bg-slate-500/10 text-slate-400"
          } ${readOnly ? "cursor-default" : "hover:brightness-125"}`}
        >
          {checked ? <Check size={13} /> : <Minus size={13} />}
        </button>
      );
    })}
  </div>
);

const DuelScoreStepper = ({
  value,
  max,
  disabled = false,
  onChange,
  title,
  theme,
}) => {
  const numeric = clampDuelScore(value, max);
  const [draft, setDraft] = useState(String(numeric));
  const [editing, setEditing] = useState(false);
  const activeValue = editing ? clampDuelScore(draft, max) : numeric;

  useEffect(() => {
    if (!editing) setDraft(String(numeric));
  }, [numeric, editing]);

  const commit = () => {
    onChange?.(clampDuelScore(draft, max));
    setEditing(false);
  };

  const applyDelta = (delta) => {
    const base = editing ? clampDuelScore(draft, max) : numeric;
    const next = clampDuelScore(base + delta, max);
    setDraft(String(next));
    onChange?.(next);
  };

  const stopDrag = (event) => {
    event.stopPropagation();
  };

  const buttonClass = `flex h-6 w-6 shrink-0 items-center justify-center rounded border transition-colors disabled:cursor-not-allowed disabled:opacity-20 ${
    theme === "dark"
      ? "border-slate-500/30 bg-slate-500/10 text-slate-400 hover:bg-slate-500/20"
      : "border-slate-300 bg-slate-100 text-slate-600 hover:bg-slate-200"
  }`;

  return (
    <div
      className="flex shrink-0 items-center gap-0.5"
      title={title}
      draggable={false}
      onDragStart={stopDrag}
      onDragStartCapture={stopDrag}
    >
      <button
        type="button"
        onMouseDown={(event) => event.preventDefault()}
        onClick={() => applyDelta(-1)}
        disabled={disabled || activeValue <= 0}
        className={buttonClass}
        aria-label="-"
      >
        <Minus size={11} />
      </button>
      <input
        type="text"
        inputMode="numeric"
        value={editing ? draft : String(numeric)}
        disabled={disabled}
        draggable={false}
        onFocus={(event) => {
          setEditing(true);
          setDraft(String(numeric));
          event.target.select();
        }}
        onChange={(event) => {
          const digits = event.target.value.replace(/[^0-9]/g, "");
          setDraft(digits);
        }}
        onBlur={commit}
        onKeyDown={(event) => {
          if (event.key === "Enter") {
            event.currentTarget.blur();
          }
        }}
        onDragStart={stopDrag}
        className={`h-6 w-8 min-w-0 rounded border text-center text-[11px] font-black italic tabular-nums outline-none focus:border-blue-500/50 disabled:cursor-not-allowed disabled:opacity-40 ${
          theme === "dark"
            ? "border-slate-500/30 bg-slate-500/5 text-slate-200"
            : "border-slate-300 bg-white text-slate-800"
        }`}
      />
      <button
        type="button"
        onMouseDown={(event) => event.preventDefault()}
        onClick={() => applyDelta(1)}
        disabled={disabled || activeValue >= Math.max(0, Math.round(Number(max) || 0))}
        className={buttonClass}
        aria-label="+"
      >
        <Plus size={11} />
      </button>
    </div>
  );
};

const DQ_SCORE_PATTERN = /^(dq|тп)$/i;

const QueueScoreControl = ({
  value,
  max,
  disabled = false,
  onChange,
  theme,
  dqLabel,
}) => {
  const text = String(value ?? "").trim();

  if (DQ_SCORE_PATTERN.test(text)) {
    return (
      <span
        title={text}
        className={`inline-flex h-6 shrink-0 items-center justify-center rounded border px-2 text-[10px] font-black uppercase italic ${
          theme === "dark"
            ? "border-red-500/40 bg-red-500/15 text-red-400"
            : "border-red-300 bg-red-50 text-red-600"
        }`}
      >
        {dqLabel}
      </span>
    );
  }

  if (parseScore(value) === null) {
    return (
      <span
        title={text}
        className={`inline-flex h-6 max-w-[4rem] shrink-0 items-center justify-center truncate rounded border px-2 text-[10px] font-black italic ${
          theme === "dark"
            ? "border-slate-500/30 bg-slate-500/10 text-slate-400"
            : "border-slate-300 bg-slate-100 text-slate-600"
        }`}
      >
        {truncateText(text || "—", 8)}
      </span>
    );
  }

  return (
    <DuelScoreStepper
      value={value}
      max={max}
      disabled={disabled}
      onChange={onChange}
      theme={theme}
    />
  );
};

const LobbyBoutEditor = ({
  current,
  cellsLength,
  onToggle,
  onDq,
  theme,
  locale,
  matchComplete = false,
}) => {
  const completed = current.bouts || [];
  const isComplete = matchComplete;
  const activeIndex = completed.length;
  const lastIndex = Math.max(0, completed.length - 1);
  const maxIndex = isComplete ? lastIndex : activeIndex;
  const [selected, setSelected] = useState(maxIndex);

  useEffect(() => {
    setSelected(maxIndex);
  }, [
    current.player1?.id,
    current.player2?.id,
    completed.length,
  ]);

  const selectedIndex = Math.min(Math.max(selected, 0), maxIndex);
  const hasBothPlayers = !!current.player1?.id && !!current.player2?.id;
  const isActive = !isComplete && selectedIndex === activeIndex;
  const canEdit = hasBothPlayers;
  const bout = isActive
    ? {
        rounds1: padLobbyCells(current.rounds1, cellsLength),
        rounds2: padLobbyCells(current.rounds2, cellsLength),
        winner: 0,
      }
    : completed[selectedIndex] || {
        rounds1: [],
        rounds2: [],
        winner: 0,
      };
  const displayLength = cellsLength;

  return (
    <div className="flex min-w-0 flex-col items-center gap-1">
      <span className="flex items-center gap-1 whitespace-nowrap text-[9px] font-black uppercase italic tracking-wider opacity-70">
        {locale.LobbyRoundTitle} #{selectedIndex + 1}
        <HotkeyHint
          actionId="lobbyFillCells"
          title={locale.LobbyFillCellsHintTitle}
          text={locale.LobbyFillCellsHint}
          buttonLabel={locale.LobbyFillCellsHintTitle}
        />
      </span>

      <div className="flex min-w-0 items-center gap-1.5 whitespace-nowrap">
        <button
          type="button"
          disabled={selectedIndex <= 0}
          onClick={() => setSelected((prev) => Math.max(0, prev - 1))}
          className="flex h-6 w-6 items-center justify-center rounded border border-white/10 text-slate-400 hover:bg-white/5 disabled:opacity-20"
        >
          <ChevronLeft size={15} />
        </button>
        {current.player1 && (
          <>
            <LobbyCellsView
              cells={bout.rounds1}
              length={displayLength}
              onToggle={(index) => onToggle?.(1, index, selectedIndex, isActive)}
              readOnly={!canEdit}
            />
            <button
              type="button"
              disabled={!canEdit}
              onClick={() => onDq?.(1, selectedIndex, isActive)}
              title={locale.DQ}
              className="flex h-6 min-w-[1.7rem] items-center justify-center rounded border border-red-500/30 bg-red-500/10 px-1 text-[8px] font-black uppercase italic text-red-500 hover:bg-red-500/20 disabled:opacity-20"
            >
              {locale.DQ}
            </button>
            <ParticipantLabel
              tag={current.player1.tag}
              name={current.player1.name}
              highlighted={!isActive && bout.winner === 1}
              theme={theme}
            />
          </>
        )}
        {current.player1 && current.player2 && (
          <span className="text-[9px] font-black uppercase italic tracking-widest opacity-50">
            VS
          </span>
        )}
        {current.player2 && (
          <>
            <ParticipantLabel
              tag={current.player2.tag}
              name={current.player2.name}
              tagOnRight
              highlighted={!isActive && bout.winner === 2}
              theme={theme}
            />
            <button
              type="button"
              disabled={!canEdit}
              onClick={() => onDq?.(2, selectedIndex, isActive)}
              title={locale.DQ}
              className="flex h-6 min-w-[1.7rem] items-center justify-center rounded border border-red-500/30 bg-red-500/10 px-1 text-[8px] font-black uppercase italic text-red-500 hover:bg-red-500/20 disabled:opacity-20"
            >
              {locale.DQ}
            </button>
            <LobbyCellsView
              cells={bout.rounds2}
              length={displayLength}
              onToggle={(index) => onToggle?.(2, index, selectedIndex, isActive)}
              readOnly={!canEdit}
            />
          </>
        )}
        <button
          type="button"
          disabled={selectedIndex >= maxIndex}
          onClick={() =>
            setSelected((prev) => Math.min(maxIndex, prev + 1))
          }
          className="flex h-6 w-6 items-center justify-center rounded border border-white/10 text-slate-400 hover:bg-white/5 disabled:opacity-20"
        >
          <ChevronRight size={15} />
        </button>
      </div>
    </div>
  );
};

const SettingsPanelLinkField = ({ url, label, locale, theme, themeClasses }) => {
  if (!url) return null;
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <span className={`px-1 text-xs font-black uppercase italic ${themeClasses.label}`}>
        {label}
      </span>
      <div
        role="link"
        tabIndex={0}
        onClick={() => OpenURL(url)}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            OpenURL(url);
          }
        }}
        style={{ height: "2rem" }}
        className={`relative flex cursor-pointer items-center rounded-xl border px-3 font-mono text-xs font-bold transition-colors ${
          theme === "dark"
            ? "bg-amber-500/10 border-amber-500/30 text-amber-400 hover:bg-amber-500/15"
            : "bg-amber-50 border-amber-200 text-amber-700 hover:bg-amber-100"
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
          <span className="min-w-0 flex-1 select-text truncate text-center font-mono text-xs font-bold leading-none">
            {url}
          </span>
          <span
            className="shrink-0"
            onClick={(event) => event.stopPropagation()}
          >
            <CopyButton text={url} themeClasses={themeClasses} />
          </span>
        </div>
      </div>
    </div>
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
  const settings = useAppStore((s) => s.settings);
  const tournamentRef =
    settings?.integrationsSelections?.widgetElectronicQueue?.tourney?.[0] ?? "";
  const tournamentSelection = parseIntegrationValue(tournamentRef);
  const tournamentPlatformId = tournamentSelection.platformId;
  const tournamentSlotIndex = tournamentSelection.slotIndex;
  const tournamentPlatformSelected =
    Boolean(tournamentPlatformId) &&
    Number.isFinite(tournamentSlotIndex) &&
    tournamentSlotIndex >= 0;
  const storedHotkeys = useAppStore(
    (s) => s.settings?.Hotkeys ?? s.settings?.hotkeys,
  );
  const hotkeysDisabled = useAppStore(
    (s) => s.settings?.DisableHotkeys ?? s.settings?.disableHotkeys ?? false,
  );
  const activeTab = useAppStore((s) => s.activeTab);
  const isHotkeyPageActive = activeTab === "widgetElectronicQueue";
  const themeClasses = useThemeClasses(getThemeClasses);
  const matchFormatMode =
    settings?.MatchFormatMode ?? settings?.matchFormatMode ?? "all";
  const formatSelectOptions = useMemo(
    () => filterFormatOptions(FORMAT_SELECT_OPTIONS, matchFormatMode),
    [matchFormatMode],
  );

  const electronicQueue = widgets?.electronicQueue ?? {};
  const themeElectronicQueue = electronicQueue.theme || "default";
  const mode =
    electronicQueue.mode === "offline" ||
    electronicQueue.mode === "lobby" ||
    electronicQueue.mode === "matchmaking" ||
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
      : mode === "lobby" || mode === "matchmaking"
        ? lobbyScale
        : onlineScale;
  const trialPointValue = nonNegativeNumber(
    electronicQueue.trialPointValue,
    1,
  );
  const trialFailPenalty = nonNegativeNumber(
    electronicQueue.trialFailPenalty,
    1,
  );
  const trialWinStreakBonus = nonNegativeNumber(
    electronicQueue.trialWinStreakBonus,
    1,
  );
  const lobbyPointValue = nonNegativeNumber(
    electronicQueue.lobbyPointValue,
    1,
  );
  const lobbyWinStreakBonus = nonNegativeNumber(
    electronicQueue.lobbyWinStreakBonus,
    1,
  );
  const lobbyRoundPointValue = nonNegativeNumber(
    electronicQueue.lobbyRoundPointValue,
    1,
  );
  const lobbyWinStreakLimit =
    Number(electronicQueue.lobbyWinStreakLimit) > 0
      ? Number(electronicQueue.lobbyWinStreakLimit)
      : 3;
  const lobbyRoundCells =
    Number(electronicQueue.lobbyRoundCells) >= 1 &&
    Number(electronicQueue.lobbyRoundCells) <= 5
      ? Number(electronicQueue.lobbyRoundCells)
      : 5;
  const muted = Boolean(electronicQueue.muted);
  const [searchQuery, setSearchQuery] = useState("");
  const [entries, setEntries] = useState([]);
  const [loading, setLoading] = useState(false);
  const [entryModal, setEntryModal] = useState({ open: false, entry: null });
  const [entrySaving, setEntrySaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [deleteLoading, setDeleteLoading] = useState(false);
  const [clearTarget, setClearTarget] = useState(null);
  const [clearLoading, setClearLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const [errorOpen, setErrorOpen] = useState(false);
  const [templateSuccessOpen, setTemplateSuccessOpen] = useState(false);
  const [templateSuccessMessage, setTemplateSuccessMessage] = useState("");

  const [paused, setPaused] = useState(false);
  const pauseWriteRef = useRef(false);
  const [trialRanked, setTrialRanked] = useState(false);
  const [trialSummarizing, setTrialSummarizing] = useState(false);
  const [resultsExport, setResultsExport] = useState({ open: false, path: "" });
  const [modeSettingsOpen, setModeSettingsOpen] = useState(false);
  const [queueImportOpen, setQueueImportOpen] = useState(false);
  const [platformImportOpen, setPlatformImportOpen] = useState(false);
  const [lobbyData, setLobbyData] = useState(() => normalizeLobbyData(null));
  const [lobbyLoading, setLobbyLoading] = useState(false);
  const [lobbyBusy, setLobbyBusy] = useState(false);
  const [lobbyDeleteTarget, setLobbyDeleteTarget] = useState(null);
  const [lobbyDeleteLoading, setLobbyDeleteLoading] = useState(false);
  const [lobbyDragId, setLobbyDragId] = useState(null);
  const [lobbyDragOverId, setLobbyDragOverId] = useState(null);
  const [duelDragId, setDuelDragId] = useState(null);
  const [duelDragOverId, setDuelDragOverId] = useState(null);
  const [duelDropHint, setDuelDropHint] = useState(null);
  const [trialDefinitions, setTrialDefinitions] = useState([]);
  const [trialDefinitionsLoading, setTrialDefinitionsLoading] = useState(false);
  const [trialDefinitionModal, setTrialDefinitionModal] = useState({
    open: false,
    definition: null,
  });
  const [trialDefinitionSaving, setTrialDefinitionSaving] = useState(false);
  const [linkIndex, setLinkIndex] = useState(0);
  const lobbyCurrentRef = useRef(emptyLobbyCurrent);
  const lobbyFillHeldRef = useRef(false);
  const duelEntriesRef = useRef([]);
  const duelSaveChainsRef = useRef(new Map());
  const pendingDuelWritesRef = useRef(0);
  const duelReloadPendingRef = useRef(false);

  const themeOptions = useGetListElectronicQueueThemes();

  const showError = useCallback((message) => {
    setErrorMessage(String(message ?? ""));
    setErrorOpen(true);
  }, []);

  const loadEntries = useCallback(async () => {
    setLoading(true);
    try {
      const items = await GetElectronicQueueEntries(mode);
      if (mode === "lobby" && pendingDuelWritesRef.current > 0) {
        return;
      }
      setEntries(Array.isArray(items) ? items : []);
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setLoading(false);
    }
  }, [mode, showError]);

  useEffect(() => {
    loadEntries();
  }, [loadEntries]);

  useEffect(() => {
    duelEntriesRef.current = entries;
  }, [entries]);

  useEffect(() => {
    if (mode !== "lobby") return;
    const timer = setInterval(() => {
      if (pendingDuelWritesRef.current > 0) return;
      loadEntries();
    }, 2000);
    return () => clearInterval(timer);
  }, [mode, loadEntries]);

  const persistDuelEntry = useCallback(
    (entry) => {
      if (!entry?.id) return;

      pendingDuelWritesRef.current += 1;
      const previous =
        duelSaveChainsRef.current.get(entry.id) || Promise.resolve();
      const task = previous.catch(() => {}).then(async () => {
        try {
          await EditElectronicQueueEntry(mode, entry);
        } catch (err) {
          duelReloadPendingRef.current = true;
          showError(err?.message ?? err);
        }
      });

      duelSaveChainsRef.current.set(entry.id, task);
      task.finally(() => {
        pendingDuelWritesRef.current = Math.max(
          0,
          pendingDuelWritesRef.current - 1,
        );
        if (duelSaveChainsRef.current.get(entry.id) === task) {
          duelSaveChainsRef.current.delete(entry.id);
        }
        if (
          pendingDuelWritesRef.current === 0 &&
          duelReloadPendingRef.current
        ) {
          duelReloadPendingRef.current = false;
          loadEntries();
        }
      });
    },
    [loadEntries, mode, showError],
  );

  const loadLobbyData = useCallback(async () => {
    setLobbyLoading(true);
    try {
      const data = await GetElectronicQueueLobbyData();
      setLobbyData(normalizeLobbyData(data));
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setLobbyLoading(false);
    }
  }, [showError]);

  const loadTrialDefinitions = useCallback(async () => {
    setTrialDefinitionsLoading(true);
    try {
      const items = await GetElectronicQueueTrialDefinitions();
      setTrialDefinitions(Array.isArray(items) ? items : []);
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setTrialDefinitionsLoading(false);
    }
  }, [showError]);

  useEffect(() => {
    if (mode === "matchmaking") {
      loadLobbyData();
    }
    if (mode === "trial") {
      loadTrialDefinitions();
    }
  }, [mode, loadLobbyData, loadTrialDefinitions]);

  useEffect(() => {
    if (mode !== "matchmaking") return;
    const timer = setInterval(() => {
      loadLobbyData();
    }, 2000);
    return () => clearInterval(timer);
  }, [mode, loadLobbyData]);

  useEffect(() => {
    lobbyCurrentRef.current = lobbyData.current;
  }, [lobbyData.current]);

  useEffect(() => {
    if (!isWidgetElectronicQueueRunning) {
      setPaused(false);
    }
  }, [isWidgetElectronicQueueRunning]);

  useEffect(() => {
    if (
      mode !== "trial" &&
      mode !== "lobby" &&
      mode !== "matchmaking"
    ) {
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
          : mode === "lobby" || mode === "matchmaking"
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
        ? Math.max(0, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { trialPointValue: next },
      });
    },
    [updateConfig],
  );

  const handleTrialWinStreakBonusChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(0, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { trialWinStreakBonus: next },
      });
    },
    [updateConfig],
  );

  const handleLobbyPointValueChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(0, Math.min(100, parsed))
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
        ? Math.max(0, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { lobbyWinStreakBonus: next },
      });
    },
    [updateConfig],
  );

  const handleLobbyRoundPointValueChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(0, Math.min(100, parsed))
        : 1;

      updateConfig("widgets", {
        electronicQueue: { lobbyRoundPointValue: next },
      });
    },
    [updateConfig],
  );

  const handleLobbyWinStreakLimitChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(1, Math.min(100, parsed))
        : 3;

      updateConfig("widgets", {
        electronicQueue: { lobbyWinStreakLimit: next },
      });
    },
    [updateConfig],
  );

  const handleLobbyRoundCellsChange = useCallback(
    (value) => {
      const parsed = parseInt(value, 10);
      const next = Number.isFinite(parsed)
        ? Math.max(1, Math.min(5, parsed))
        : 5;

      updateConfig("widgets", {
        electronicQueue: { lobbyRoundCells: next },
      });
    },
    [updateConfig],
  );

  const trialPointValues = useMemo(
    () =>
      trialDefinitions.map((definition) =>
        Math.max(0, Number(definition.points) || 0),
      ),
    [trialDefinitions],
  );

  const trialSlotCount = useMemo(
    () => Math.min(5, trialDefinitions.length),
    [trialDefinitions],
  );

  const trialScore = useCallback(
    (entry) => {
      const flags = Array.isArray(entry?.trialFlags)
        ? entry.trialFlags
        : [];
      return flags.reduce((total, value, index) => {
        if (Number(value) !== 1) return total;
        return total + (trialPointValues[index] || 0);
      }, 0);
    },
    [trialPointValues],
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
  }, [entries, lobbyPointValue]);

  const matchmakingResultsRows = useMemo(
    () =>
      [...(lobbyData.players || [])]
        .sort(
          (a, b) =>
            (Number(b.points) || 0) - (Number(a.points) || 0) ||
            `${a.tag} ${a.name}`.localeCompare(`${b.tag} ${b.name}`),
        )
        .map((player, index) => ({
          id: player.id ?? `lobby-${index}`,
          place: index + 1,
          score: Number(player.points) || 0,
          tag: player.tag,
          name: player.name,
        })),
    [lobbyData.players],
  );

  const summaryRows =
    mode === "lobby"
      ? lobbyResultsRows
      : mode === "matchmaking"
        ? matchmakingResultsRows
        : trialResultsRows;

  const handleSaveEntry = useCallback(
    async (entry) => {
      setEntrySaving(true);
      try {
        const previousEntry = entryModal.entry;
        const resultsChanged =
          Boolean(previousEntry?.id) &&
          (String(entry?.result1 ?? "") !==
            String(previousEntry?.result1 ?? "") ||
            String(entry?.result2 ?? "") !==
              String(previousEntry?.result2 ?? ""));
        const nextEntry = resultsChanged
          ? { ...entry, status: "in_progress" }
          : entry;

        if (mode === "matchmaking") {
          const player = {
            id: entry?.id ?? 0,
            tag: entry?.teamTag1 ?? "",
            name: entry?.participantName1 ?? "",
            status: entry?.status ?? "waiting",
          };

          if (entry?.id) {
            await UpdateElectronicQueueLobbyPlayer({
              player,
              awardWinStreakBonus: Boolean(entry?.awardWinStreakBonus),
              winStreakBonus: lobbyWinStreakBonus,
              bonusRounds: Math.max(
                0,
                Math.round(Number(entry?.bonusRounds) || 0),
              ),
              roundPointValue: lobbyRoundPointValue,
            });
          } else {
            await AddElectronicQueueLobbyPlayer(player);
          }
          setEntryModal({ open: false, entry: null });
          await loadLobbyData();
          return;
        }

        if (nextEntry?.id) {
          await EditElectronicQueueEntry(mode, nextEntry);
        } else {
          await AddElectronicQueueEntry(mode, nextEntry);
        }
        setEntryModal({ open: false, entry: null });
        await loadEntries();
      } catch (err) {
        showError(err?.message ?? err);
      } finally {
        setEntrySaving(false);
      }
    },
    [
      entryModal.entry,
      loadEntries,
      loadLobbyData,
      lobbyRoundPointValue,
      lobbyWinStreakBonus,
      mode,
      showError,
    ],
  );

  const handleImportParticipants = useCallback(
    async (participants) => {
      const names = (Array.isArray(participants) ? participants : [])
        .map((name) => String(name ?? "").trim())
        .filter(Boolean);

      if (names.length === 0) return;

      if (mode === "matchmaking") {
        const existing = (lobbyData.players || []).length;
        if (existing + names.length > 26) {
          throw new Error(locale.LobbyQueueFullError);
        }

        for (const name of names) {
          await AddElectronicQueueLobbyPlayer({
            id: 0,
            tag: "",
            name,
            status: "waiting",
          });
        }

        await loadLobbyData();
        return;
      }

      if (mode === "trial") {
        for (const name of names) {
          await AddElectronicQueueEntry("trial", {
            tableId: "",
            matchId: "",
            startAt: "",
            format: "FT2",
            teamTag1: "",
            participantName1: name,
            teamTag2: "",
            participantName2: "",
            status: "waiting",
            result1: "0",
            result2: "0",
            trialFlags: Array(5).fill(0),
          });
        }

        await loadEntries();
      }
    },
    [
      mode,
      lobbyData.players,
      loadLobbyData,
      loadEntries,
      locale.LobbyQueueFullError,
    ],
  );

  const handleClearList = useCallback(async () => {
    if (!clearTarget || clearLoading) return;

    setClearLoading(true);
    try {
      if (clearTarget === "lobbyQueue") {
        const waiting = (lobbyData.players || []).filter(
          (player) => player.status !== "in_progress",
        );
        for (const player of waiting) {
          await DeleteElectronicQueueLobbyPlayer(player.id);
        }
        await loadLobbyData();
      } else if (clearTarget === "trialParticipants") {
        const list = [...entries];
        for (const entry of list) {
          await DeleteElectronicQueueEntry("trial", entry.id);
        }
        setTrialRanked(false);
        await loadEntries();
      } else if (clearTarget === "trialDefinitions") {
        const list = [...trialDefinitions];
        for (const definition of list) {
          await DeleteElectronicQueueTrialDefinition(definition.id);
        }
        await loadTrialDefinitions();
      } else if (clearTarget === "modeQueue") {
        const list = [...entries];
        for (const entry of list) {
          await DeleteElectronicQueueEntry(mode, entry.id);
        }
        setTrialRanked(false);
        await loadEntries();
      }

      setClearTarget(null);
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setClearLoading(false);
    }
  }, [
    clearTarget,
    clearLoading,
    mode,
    lobbyData.players,
    entries,
    trialDefinitions,
    loadLobbyData,
    loadEntries,
    loadTrialDefinitions,
    showError,
  ]);

  const handleDeleteEntry = useCallback(async () => {
    if (!deleteTarget?.id) return;
    setDeleteLoading(true);
    try {
      await DeleteElectronicQueueEntry(mode, deleteTarget.id);
      setDeleteTarget(null);
      await loadEntries();
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setDeleteLoading(false);
    }
  }, [deleteTarget, loadEntries, mode, showError]);

  const updateLobbyCurrent = useCallback(
    async (patchOrUpdater) => {
      const current = lobbyCurrentRef.current;
      const next = normalizeLobbyCurrent(
        typeof patchOrUpdater === "function"
          ? patchOrUpdater(current)
          : { ...current, ...patchOrUpdater },
      );

      lobbyCurrentRef.current = next;
      setLobbyData((prev) => ({ ...prev, current: next }));

      try {
        await UpdateElectronicQueueLobbyCurrent(next);
      } catch (err) {
        showError(err?.message ?? err);
        loadLobbyData();
      }
    },
    [loadLobbyData, showError],
  );

  const handleLobbyCellToggle = useCallback(
    (side, index, boutIndex, isActive) => {
      const length = lobbyRoundCells;
      updateLobbyCurrent((current) => {
        if (!current.player1?.id || !current.player2?.id) {
          return current;
        }

        const key = side === 2 ? "rounds2" : "rounds1";
        const fill = lobbyFillHeldRef.current;
        const applyToggle = (rounds) => {
          if (fill) {
            if (side === 1) {
              for (let i = index; i < length; i += 1) {
                rounds[i] = 1;
              }
            } else {
              for (let i = 0; i <= index && i < length; i += 1) {
                rounds[i] = 1;
              }
            }
            return;
          }
          rounds[index] = rounds[index] === 1 ? 0 : 1;
        };

        if (!isActive) {
          const bouts = [...(current.bouts || [])];
          const bout = bouts[boutIndex];
          if (!bout) return current;

          const rounds = padLobbyCells(bout[key], length);
          applyToggle(rounds);
          const nextBout = { ...bout, [key]: rounds };
          const full1 = allLobbyCellsFilled(nextBout.rounds1, length);
          const full2 = allLobbyCellsFilled(nextBout.rounds2, length);
          nextBout.winner =
            full1 && full2 ? 0 : full1 ? 1 : full2 ? 2 : 0;
          bouts[boutIndex] = nextBout;

          const wins = countLobbyBoutWins(bouts);
          return {
            ...current,
            bouts,
            boutWins1: wins.wins1,
            boutWins2: wins.wins2,
            status: "in_progress",
          };
        }

        const rounds = padLobbyCells(current[key], length);
        applyToggle(rounds);

        let next = { ...current, [key]: rounds };
        const full1 = allLobbyCellsFilled(next.rounds1, length);
        const full2 = allLobbyCellsFilled(next.rounds2, length);
        if (!full1 && !full2) {
          return next;
        }

        const winner = full1 && full2 ? 0 : full1 ? 1 : 2;
        const bouts = [
          ...(next.bouts || []),
          {
            rounds1: padLobbyCells(next.rounds1, length),
            rounds2: padLobbyCells(next.rounds2, length),
            winner,
          },
        ];
        const boutWins1 = next.boutWins1 + (winner === 1 ? 1 : 0);
        const boutWins2 = next.boutWins2 + (winner === 2 ? 1 : 0);
        next = {
          ...next,
          bouts,
          boutWins1,
          boutWins2,
          currentBout: bouts.length,
          rounds1: zeroLobbyCells(length),
          rounds2: zeroLobbyCells(length),
          status: "in_progress",
        };
        return next;
      });
    },
    [lobbyRoundCells, updateLobbyCurrent],
  );

  const handleLobbyDq = useCallback(
    (side, boutIndex, isActive) => {
      const length = lobbyRoundCells;
      updateLobbyCurrent((current) => {
        if (!current.player1?.id || !current.player2?.id) {
          return current;
        }

        const winner = side === 1 ? 2 : 1;

        if (!isActive) {
          const bouts = [...(current.bouts || [])];
          const bout = bouts[boutIndex];
          if (!bout) return current;

          bouts[boutIndex] = {
            ...bout,
            rounds1:
              side === 1 ? zeroLobbyCells(length) : Array(length).fill(1),
            rounds2:
              side === 2 ? zeroLobbyCells(length) : Array(length).fill(1),
            winner,
          };
          const wins = countLobbyBoutWins(bouts);
          return {
            ...current,
            bouts,
            boutWins1: wins.wins1,
            boutWins2: wins.wins2,
            status: "in_progress",
          };
        }

        const target = getLobbyTargetWins(current.format);
        if (
          (Number(current.boutWins1) || 0) >= target ||
          (Number(current.boutWins2) || 0) >= target
        ) {
          return current;
        }

        const bouts = [
          ...(current.bouts || []),
          {
            rounds1:
              side === 1 ? zeroLobbyCells(length) : Array(length).fill(1),
            rounds2:
              side === 2 ? zeroLobbyCells(length) : Array(length).fill(1),
            winner,
          },
        ];
        const boutWins1 =
          (Number(current.boutWins1) || 0) + (winner === 1 ? 1 : 0);
        const boutWins2 =
          (Number(current.boutWins2) || 0) + (winner === 2 ? 1 : 0);

        return {
          ...current,
          bouts,
          boutWins1,
          boutWins2,
          currentBout: bouts.length,
          rounds1: zeroLobbyCells(length),
          rounds2: zeroLobbyCells(length),
          status: "in_progress",
        };
      });
    },
    [lobbyRoundCells, updateLobbyCurrent],
  );

  const handleLobbyCurrentFormatChange = useCallback(
    (value) => updateLobbyCurrent({ format: value }),
    [updateLobbyCurrent],
  );

  const handleLobbyCurrentStatusChange = useCallback(
    (value) => updateLobbyCurrent({ status: value }),
    [updateLobbyCurrent],
  );

  const handleLobbyPlayerAfkToggle = useCallback(
    async (player) => {
      if (!player?.id) return;

      const afk = !player.afk;
      setLobbyData((prev) => {
        const nextPosition =
          Math.max(
            0,
            ...prev.players.map((item) => Number(item.position) || 0),
          ) + 1;
        return {
          ...prev,
          players: prev.players.map((item) =>
            item.id === player.id
              ? { ...item, afk, position: nextPosition }
              : item,
          ),
        };
      });

      try {
        await SetElectronicQueueLobbyPlayerAFK(player.id, afk);
        await loadLobbyData();
      } catch (err) {
        showError(err?.message ?? err);
        loadLobbyData();
      }
    },
    [loadLobbyData, showError],
  );

  const handleLobbyReset = useCallback(async () => {
    if (lobbyBusy) return;
    setLobbyBusy(true);
    try {
      const data = await ResetElectronicQueueLobbyMatch();
      setLobbyData(normalizeLobbyData(data));
    } catch (err) {
      showError(err?.message ?? err);
      loadLobbyData();
    } finally {
      setLobbyBusy(false);
    }
  }, [lobbyBusy, loadLobbyData, showError]);

  const handleLobbyDragStart = useCallback((event, player) => {
    if (!player?.id) return;
    setLobbyDragId(player.id);
    setLobbyDragOverId(player.id);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = "move";
      event.dataTransfer.setData("text/plain", String(player.id));
    }
  }, []);

  const handleLobbyDragOver = useCallback((event, player) => {
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "move";
    }
    if (player?.id) setLobbyDragOverId(player.id);
  }, []);

  const handleLobbyDragEnd = useCallback(() => {
    setLobbyDragId(null);
    setLobbyDragOverId(null);
  }, []);

  const lobbyQueueAll = useMemo(
    () =>
      (lobbyData.players || [])
        .filter((player) => player.status !== "in_progress")
        .sort(
          (a, b) =>
            Number(Boolean(a.afk)) - Number(Boolean(b.afk)) ||
            (Number(a.position) || 0) - (Number(b.position) || 0),
        ),
    [lobbyData.players],
  );

  const handleLobbyDrop = useCallback(
    async (event, target) => {
      event.preventDefault();
      const sourceId = lobbyDragId;
      setLobbyDragId(null);
      setLobbyDragOverId(null);
      if (!sourceId || !target?.id || sourceId === target.id) {
        return;
      }

      const ordered = [...lobbyQueueAll];
      const from = ordered.findIndex((player) => player.id === sourceId);
      const to = ordered.findIndex((player) => player.id === target.id);
      if (from < 0 || to < 0) return;

      const [moved] = ordered.splice(from, 1);
      ordered.splice(to, 0, moved);
      const normalizedOrder = [
        ...ordered.filter((player) => !player.afk),
        ...ordered.filter((player) => player.afk),
      ];

      setLobbyData((prev) => ({
        ...prev,
        players: prev.players.map((player) => {
          const index = normalizedOrder.findIndex(
            (item) => item.id === player.id,
          );
          return index >= 0 ? { ...player, position: index + 1 } : player;
        }),
      }));

      try {
        await ReorderElectronicQueueLobbyPlayers(
          normalizedOrder.map((player) => player.id),
        );
        await loadLobbyData();
      } catch (err) {
        showError(err?.message ?? err);
        loadLobbyData();
      }
    },
    [lobbyDragId, lobbyQueueAll, loadLobbyData, showError],
  );

  const handleDuelDragStart = useCallback((event, entry) => {
    if (!entry?.id) return;
    setDuelDragId(entry.id);
    setDuelDragOverId(entry.id);
    setDuelDropHint(null);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = "move";
      event.dataTransfer.setData("text/plain", String(entry.id));
    }
  }, []);

  const handleDuelCellsDragStart = useCallback(
    (event, entry) => {
      event.stopPropagation();
      handleDuelDragStart(event, entry);
    },
    [handleDuelDragStart],
  );

  const handleDuelDragOver = useCallback(
    (event, entry) => {
      event.preventDefault();
      const source = entries.find((item) => item.id === duelDragId);
      const zone = resolveDuelDropZone(
        event,
        entry,
        source,
        mode === "lobby",
      );
      if (event.dataTransfer) {
        event.dataTransfer.dropEffect = zone === "invalid" ? "none" : "move";
      }
      if (entry?.id) {
        setDuelDragOverId(entry.id);
        setDuelDropHint({ id: entry.id, zone });
      }
    },
    [duelDragId, entries, mode],
  );

  const handleDuelDragEnd = useCallback(() => {
    setDuelDragId(null);
    setDuelDragOverId(null);
    setDuelDropHint(null);
  }, []);

  const handleDuelDrop = useCallback(
    async (event, target) => {
      event.preventDefault();
      const sourceId = duelDragId;
      const source = entries.find((item) => item.id === sourceId);
      const zone = resolveDuelDropZone(
        event,
        target,
        source,
        mode === "lobby",
      );
      setDuelDragId(null);
      setDuelDragOverId(null);
      setDuelDropHint(null);

      if (!sourceId || !target?.id || sourceId === target.id || !source) {
        return;
      }

      if (zone === "invalid") {
        return;
      }

      if (zone === "merge") {
        try {
          await MergeElectronicQueueDuelsEntries(source.id, target.id);
          await loadEntries();
        } catch (err) {
          showError(err?.message ?? err);
          loadEntries();
        }
        return;
      }

      const ordered = [...entries].sort(
        (a, b) =>
          (Number(a.position) || 0) - (Number(b.position) || 0) ||
          Number(a.id) - Number(b.id),
      );
      const from = ordered.findIndex((entry) => entry.id === sourceId);
      if (from < 0) return;

      const [moved] = ordered.splice(from, 1);
      const targetIndex = ordered.findIndex((entry) => entry.id === target.id);
      if (targetIndex < 0) return;

      const insertIndex = zone === "after" ? targetIndex + 1 : targetIndex;
      ordered.splice(insertIndex, 0, moved);

      try {
        await ReorderElectronicQueueEntries(
          mode,
          ordered.map((entry) => entry.id),
        );
        await loadEntries();
      } catch (err) {
        showError(err?.message ?? err);
        loadEntries();
      }
    },
    [duelDragId, entries, loadEntries, mode, showError],
  );

  const handleLobbyStart = useCallback(async () => {
    if (lobbyBusy) return;
    setLobbyBusy(true);
    try {
      const data = await StartElectronicQueueLobbyMatch();
      setLobbyData(normalizeLobbyData(data));
    } catch (err) {
      showError(locale.NotEnoughPlayersError || err?.message || err);
      loadLobbyData();
    } finally {
      setLobbyBusy(false);
    }
  }, [lobbyBusy, loadLobbyData, locale.NotEnoughPlayersError, showError]);

  const handleLobbyFinish = useCallback(async () => {
    if (lobbyBusy) return;

    const current = lobbyCurrentRef.current;
    if (!current.player1?.id || !current.player2?.id) {
      showError(locale.NotEnoughPlayersError);
      return;
    }

    const target = getLobbyTargetWins(current.format);
    const wins1 = Number(current.boutWins1) || 0;
    const wins2 = Number(current.boutWins2) || 0;
    if (wins1 < target && wins2 < target) {
      showError(locale.MatchNotFinishedError);
      return;
    }
    if (wins1 === wins2) {
      showError(locale.MatchTieError);
      return;
    }

    setLobbyBusy(true);
    try {
      await UpdateElectronicQueueLobbyCurrent(current);
      const data = await FinishElectronicQueueLobbyMatch({
        format: current.format,
        roundPointValue: lobbyRoundPointValue,
        winStreakBonus: lobbyWinStreakBonus,
        winStreakLimit: lobbyWinStreakLimit,
      });
      setLobbyData(normalizeLobbyData(data));
    } catch (err) {
      showError(err?.message ?? err);
      loadLobbyData();
    } finally {
      setLobbyBusy(false);
    }
  }, [
    lobbyBusy,
    lobbyRoundPointValue,
    lobbyWinStreakBonus,
    lobbyWinStreakLimit,
    loadLobbyData,
    locale.MatchNotFinishedError,
    locale.MatchTieError,
    locale.NotEnoughPlayersError,
    showError,
  ]);

  const handleImportQueue = useCallback(
    async (items) => {
      const list = Array.isArray(items) ? items : [];
      for (const entry of list) {
        await AddElectronicQueueEntry(mode, entry);
      }
      await loadEntries();
    },
    [loadEntries, mode],
  );

  const handleOpenPlatformImport = useCallback(() => {
    if (!tournamentPlatformSelected) return;
    setQueueImportOpen(false);
    setPlatformImportOpen(true);
  }, [tournamentPlatformSelected]);

  const handleExportQueueTemplate = useCallback(async () => {
    const path = await ExportElectronicQueueImportTemplate();
    if (!path) return;
    setTemplateSuccessMessage(
      `${locale.ImportQueueTemplateSuccessMsg}
${path}`,
    );
    setTemplateSuccessOpen(true);
  }, [locale.ImportQueueTemplateSuccessMsg]);

  const handlePlatformImportSubmit = useCallback(
    async (rawURL) => {
      const items = await LoadTournamentBracketMatchesForQueue(
        tournamentPlatformId,
        tournamentSlotIndex,
        rawURL,
      );
      if (!Array.isArray(items) || items.length === 0) {
        return { warning: locale.ImportBracketNoMatches };
      }
      for (const entry of items) {
        await AddElectronicQueueEntry(mode, entry);
      }
      await loadEntries();
      return { ok: true };
    },
    [
      loadEntries,
      locale.ImportBracketNoMatches,
      mode,
      tournamentPlatformId,
      tournamentSlotIndex,
    ],
  );

  const handlePlatformImportError = useCallback(
    (message) => {
      const text = String(message ?? "");
      if (
        text.toLowerCase().includes("only owned tournaments") &&
        locale.ImportBracketChallongeOwnedOnly
      ) {
        showError(locale.ImportBracketChallongeOwnedOnly);
        return;
      }
      showError(
        String(locale.ImportBracketError ?? "%v").replace("%v", text),
      );
    },
    [
      locale.ImportBracketChallongeOwnedOnly,
      locale.ImportBracketError,
      showError,
    ],
  );

  const handleDeleteLobbyPlayer = useCallback(async () => {
    if (!lobbyDeleteTarget?.id) return;
    setLobbyDeleteLoading(true);
    try {
      await DeleteElectronicQueueLobbyPlayer(lobbyDeleteTarget.id);
      setLobbyDeleteTarget(null);
      await loadLobbyData();
    } catch (err) {
      showError(err?.message ?? err);
    } finally {
      setLobbyDeleteLoading(false);
    }
  }, [lobbyDeleteTarget, loadLobbyData, showError]);

  const handleSaveTrialDefinition = useCallback(
    async (definition) => {
      setTrialDefinitionSaving(true);
      try {
        if (definition?.id) {
          await EditElectronicQueueTrialDefinition(definition);
        } else {
          await AddElectronicQueueTrialDefinition(definition);
        }
        setTrialDefinitionModal({ open: false, definition: null });
        await loadTrialDefinitions();
      } catch (err) {
        showError(err?.message ?? err);
      } finally {
        setTrialDefinitionSaving(false);
      }
    },
    [loadTrialDefinitions, showError],
  );

  const handleDeleteTrialDefinition = useCallback(
    async (definition) => {
      if (!definition?.id) return;
      try {
        await DeleteElectronicQueueTrialDefinition(definition.id);
        await loadTrialDefinitions();
      } catch (err) {
        showError(err?.message ?? err);
      }
    },
    [loadTrialDefinitions, showError],
  );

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
      const updated = {
        ...entry,
        status,
        ...(status === "done" ? { broadcast: false } : {}),
      };
      setEntries((prev) =>
        prev.map((item) => (item.id === entry.id ? updated : item)),
      );

      try {
        await EditElectronicQueueEntry(mode, updated);
      } catch (err) {
        setEntries((prev) =>
          prev.map((item) => (item.id === entry.id ? previous : item)),
        );
        showError(err?.message ?? err);
      }
    },
    [mode, showError],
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
        await EditElectronicQueueEntry(mode, updated);
      } catch (err) {
        setEntries((prev) =>
          prev.map((item) => (item.id === entry.id ? previous : item)),
        );
        showError(err?.message ?? err);
      }
    },
    [mode, showError],
  );

  const handleBroadcastToggle = useCallback(
    async (entry) => {
      if (!entry?.id) return;
      if (entry.status === "done" && !entry.broadcast) return;

      const previous = entry;
      const updated = {
        ...entry,
        broadcast: entry.status === "done" ? false : !entry.broadcast,
      };
      setEntries((prev) =>
        prev.map((item) => (item.id === entry.id ? updated : item)),
      );

      try {
        await EditElectronicQueueEntry(mode, updated);
      } catch (err) {
        setEntries((prev) =>
          prev.map((item) => (item.id === entry.id ? previous : item)),
        );
        showError(err?.message ?? err);
      }
    },
    [mode, showError],
  );

  const handleFormatChange = useCallback(
    (entry, format) => {
      if (!entry?.id) return;

      const base =
        duelEntriesRef.current.find((item) => item.id === entry.id) ?? entry;
      if (String(base.format ?? "") === String(format ?? "")) return;

      const oldTarget = getLobbyTargetWins(base.format);
      const newTarget = getLobbyTargetWins(format);
      const reset = newTarget < oldTarget;
      const updated = {
        ...base,
        format,
        ...(reset
          ? { result1: "0", result2: "0", status: "waiting" }
          : {}),
      };
      const next = (duelEntriesRef.current.length
        ? duelEntriesRef.current
        : entries
      ).map((item) => (item.id === updated.id ? updated : item));
      duelEntriesRef.current = next;
      setEntries(next);
      persistDuelEntry(updated);
    },
    [entries, persistDuelEntry],
  );

  const handleDuelScoreChange = useCallback(
    (entry, side, nextValue) => {
      if (!entry?.id) return;

      const base =
        duelEntriesRef.current.find((item) => item.id === entry.id) ?? entry;
      if (countEntryParticipants(base) !== 2) return;

      const target = getLobbyTargetWins(base.format);
      const key = side === 2 ? "result2" : "result1";
      const current = clampDuelScore(base[key], target);
      const clamped = clampDuelScore(nextValue, target);
      if (current === clamped) return;

      const updated = {
        ...base,
        [key]: String(clamped),
        status: "in_progress",
      };
      const next = (duelEntriesRef.current.length
        ? duelEntriesRef.current
        : entries
      ).map((item) => (item.id === updated.id ? updated : item));
      duelEntriesRef.current = next;
      setEntries(next);
      persistDuelEntry(updated);
    },
    [entries, persistDuelEntry],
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
        mode === "matchmaking"
          ? await ExportElectronicQueueMatchmakingResults(lang)
          : mode === "lobby"
            ? await ExportElectronicQueueLobbyResults(
                lobbyPointValue,
                0,
                lang,
              )
            : await ExportElectronicQueueResults(lang);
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
    lobbyPointValue,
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

      const firstTag = truncateTeamTag(entry.teamTag1);
      const secondTag = truncateTeamTag(entry.teamTag2);
      const firstParticipant = [
        firstTag,
        truncateParticipantName(entry.participantName1, Boolean(firstTag)),
      ]
        .filter(Boolean)
        .join(" ");
      const secondParticipant = [
        secondTag,
        truncateParticipantName(entry.participantName2, Boolean(secondTag)),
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

    if (mode === "lobby") {
      weights.format = 10;
      weights.participants = Math.max(
        weights.participants + 12,
        36,
      );
      weights.status = 12;
      weights.options = 9;
    } else if (mode === "online") {
      weights.participants = Math.max(weights.participants + 14, 34);
      weights.status = 24;
      weights.options = 9;
    } else if (mode === "offline") {
      weights.participants = Math.max(weights.participants + 14, 34);
      weights.status = 20;
      weights.options = 9;
    } else {
      if (mode === "trial") {
        weights.participants = Math.max(
          12,
          Math.round(weights.participants * (2 / 3)),
        );
        weights.trial = 6;
      }
      weights.options = 7;
    }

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
    } else if (
      mode === "lobby" ||
      mode === "online" ||
      mode === "offline"
    ) {
      list.sort(
        (a, b) =>
          (Number(a.position) || 0) - (Number(b.position) || 0) ||
          Number(a.id) - Number(b.id),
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
        key: "queueIndex",
        size: mode === "lobby" ? 1.25 : 1.0,
        header: locale.QueueIndexLabel,
        thClassName: "text-center",
        tdClassName: "text-center font-mono font-black tabular-nums",
        render: (entry) => entry.position || "—",
      },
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
        thStyle: { paddingLeft: "0.5rem" },
        tdStyle: { paddingLeft: "0.5rem" },
        render: (entry) => (
          <Field
            variant="combobox"
            value={entry.format || ""}
            onChange={(value) => handleFormatChange(entry, value)}
            items={formatSelectOptions}
            themeClasses={themeClasses}
            height="1.9rem"
          />
        ),
      },
      {
        key: "trial",
        size: columnWeights.trial,
        header: locale.TrialMode,
        thStyle: { paddingLeft: 0, paddingRight: 0 },
        tdStyle: { paddingRight: 0 },
        render: (entry) =>
          trialSlotCount > 0 ? (
            <TrialFlagsView
              flags={entry.trialFlags}
              length={trialSlotCount}
              onToggle={(index) => handleTrialFlagToggle(entry, index)}
            />
          ) : (
            <span className="text-[11px] opacity-50">—</span>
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

          if (mode === "lobby") {
            const targetWins = getLobbyTargetWins(entry.format);
            const wins1 = clampDuelScore(entry.result1, targetWins);
            const wins2 = clampDuelScore(entry.result2, targetWins);
            const resultsDisabled =
              countEntryParticipants(entry) !== 2;

            return (
              <div className="flex min-w-0 flex-nowrap items-center justify-center gap-1.5 whitespace-nowrap text-[11px] font-bold leading-snug">
                <span
                  className="cursor-grab text-slate-500"
                  title={locale.Options}
                >
                  <GripVertical size={13} />
                </span>
                <DuelScoreStepper
                  value={wins1}
                  max={targetWins}
                  disabled={resultsDisabled}
                  onChange={(value) => handleDuelScoreChange(entry, 1, value)}
                  theme={theme}
                />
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
                <DuelScoreStepper
                  value={wins2}
                  max={targetWins}
                  disabled={resultsDisabled}
                  onChange={(value) => handleDuelScoreChange(entry, 2, value)}
                  theme={theme}
                />
              </div>
            );
          }

          if (mode === "online" || mode === "offline") {
            const targetWins = getLobbyTargetWins(entry.format);
            const resultsDisabled =
              countEntryParticipants(entry) !== 2;

            return (
              <div className="flex min-w-0 flex-nowrap items-center justify-center gap-1.5 whitespace-nowrap text-[11px] font-bold leading-snug">
                <span
                  className="cursor-grab text-slate-500"
                  title={locale.Options}
                >
                  <GripVertical size={13} />
                </span>
                <QueueScoreControl
                  value={entry.result1}
                  max={targetWins}
                  disabled={resultsDisabled}
                  onChange={(value) => handleDuelScoreChange(entry, 1, value)}
                  theme={theme}
                  dqLabel={locale.DQ}
                />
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
                <QueueScoreControl
                  value={entry.result2}
                  max={targetWins}
                  disabled={resultsDisabled}
                  onChange={(value) => handleDuelScoreChange(entry, 2, value)}
                  theme={theme}
                  dqLabel={locale.DQ}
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
        thStyle: {
          paddingLeft: 0,
          ...(mode === "online" || mode === "offline" || mode === "lobby"
            ? { width: "9rem" }
            : {}),
        },
        tdStyle: {
          ...(mode === "trial" || mode === "lobby"
            ? { paddingLeft: 0 }
            : {}),
          ...(mode === "online" || mode === "offline" || mode === "lobby"
            ? { width: "9rem" }
            : {}),
        },
        render: (entry) => (
          <div className="flex items-center justify-start gap-0.5">
            <IconAction
              icon={<Radio size={13} />}
              label={locale.BroadcastLabel}
              disabled={entry.status === "done" && !entry.broadcast}
              onClick={() => handleBroadcastToggle(entry)}
              className={
                entry.broadcast
                  ? "border-purple-500 bg-purple-600 text-white hover:bg-purple-500"
                  : theme === "dark"
                    ? "border-purple-500/30 bg-purple-500/10 text-purple-300 hover:bg-purple-500/20"
                    : "border-purple-300 bg-purple-50 text-purple-700 hover:bg-purple-100"
              }
            />
            <IconAction
              icon={<Bell size={13} />}
              label={locale.Alert}
              disabled={!isWidgetElectronicQueueRunning}
              onClick={() => handleAlert(entry)}
              className="bg-fuchsia-500/10 text-fuchsia-400 border-fuchsia-500/20 hover:bg-fuchsia-500/20"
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
      visibleKeys.delete("format");
      visibleKeys.add("trial");
    } else {
      visibleKeys.add("status");

      if (mode === "offline") {
        visibleKeys.add("tableId");
        visibleKeys.add("matchId");
        visibleKeys.add("startAt");
      } else if (mode === "online") {
        visibleKeys.add("matchId");
      } else if (mode === "lobby") {
        visibleKeys.add("queueIndex");
      }
    }

    const filtered = allColumns.filter((column) =>
      visibleKeys.has(column.key),
    );

    if (mode === "trial") {
      const order = ["participants", "trial", "options"];
      filtered.sort(
        (a, b) => order.indexOf(a.key) - order.indexOf(b.key),
      );
    } else if (mode === "lobby") {
      const order = [
        "queueIndex",
        "format",
        "participants",
        "status",
        "options",
      ];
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
    handleDuelScoreChange,
    handleTrialFlagToggle,
    handleBroadcastToggle,
    handleAlert,
    isWidgetElectronicQueueRunning,
    columnWeights,
    mode,
    trialSlotCount,
  ]);

  const lobbyCurrentStatusOptions = useMemo(
    () => [
      { value: "waiting", label: locale.StatusWaiting },
      { value: "in_progress", label: locale.StatusInProgress },
      { value: "late", label: locale.StatusLate },
    ],
    [locale],
  );

  const lobbyCurrentColumns = useMemo(
    () => [
      {
        key: "format",
        size: 1.3,
        header: locale.MatchFormat,
        render: (current) => (
          <Field
            variant="combobox"
            value={current.format || ""}
            onChange={handleLobbyCurrentFormatChange}
            items={formatSelectOptions}
            themeClasses={themeClasses}
            height="1.9rem"
          />
        ),
      },
      {
        key: "participants",
        size: 7,
        header: locale.Participants,
        render: (current) => {
          if (!current.player1 && !current.player2) {
            return <span className="text-[11px] opacity-50">—</span>;
          }

          return (
            <LobbyBoutEditor
              current={current}
              cellsLength={lobbyRoundCells}
              onToggle={handleLobbyCellToggle}
              onDq={handleLobbyDq}
              theme={theme}
              locale={locale}
              matchComplete={
                (Number(current.boutWins1) || 0) >=
                  getLobbyTargetWins(current.format) ||
                (Number(current.boutWins2) || 0) >=
                  getLobbyTargetWins(current.format)
              }
            />
          );
        },
      },
      {
        key: "results",
        size: 1.1,
        header: locale.Results,
        thStyle: { paddingLeft: 0 },
        render: (current) => (
          <span
            className={`inline-flex items-center whitespace-nowrap rounded border px-2 py-0.5 font-mono text-[10px] font-black italic tracking-wider ${
              theme === "dark"
                ? "bg-blue-500/15 border-blue-400/30 text-blue-300"
                : "bg-blue-50 border-blue-200 text-blue-700"
            }`}
          >
            {current.boutWins1 ?? 0}:{current.boutWins2 ?? 0}
          </span>
        ),
      },
      {
        key: "status",
        size: 1.8,
        header: locale.Status,
        thStyle: { paddingLeft: 0 },
        render: (current) => (
          <Field
            variant="select"
            value={current.status}
            onChange={handleLobbyCurrentStatusChange}
            items={lobbyCurrentStatusOptions}
            themeClasses={themeClasses}
            height="1.9rem"
          />
        ),
      },
    ],
    [
      locale,
      theme,
      themeClasses,
      handleLobbyCurrentFormatChange,
      handleLobbyCurrentStatusChange,
      handleLobbyCellToggle,
      handleLobbyDq,
      lobbyCurrentStatusOptions,
      lobbyRoundCells,
    ],
  );

  const lobbyQueueColumns = useMemo(
    () => [
      {
        key: "queueIndex",
        size: 0.6,
        header: locale.QueueIndexLabel,
        thClassName: "text-center",
        tdClassName: "text-center font-mono font-black tabular-nums",
        render: (player) => player.queueIndex ?? "—",
      },
      {
        key: "participant",
        size: 6,
        header: locale.Participant,
        render: (player) => (
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            <span className="cursor-grab text-slate-500" title={locale.Options}>
              <GripVertical size={13} />
            </span>
            <ParticipantLabel
              tag={player.tag}
              name={player.name}
              theme={theme}
              truncateName={false}
              wrap
            />
            {player.afk && (
              <span className="inline-flex items-center rounded border border-amber-500/40 bg-amber-500/15 px-1 py-0.5 text-[8px] font-black uppercase italic tracking-wider text-amber-500">
                {locale.AFKLabel}
              </span>
            )}
            <div className="flex items-center gap-1">
              <button
                type="button"
                title={locale.Edit}
                onClick={() =>
                  setEntryModal({
                    open: true,
                    entry: {
                      id: player.id,
                      teamTag1: player.tag,
                      participantName1: player.name,
                      status: player.status,
                    },
                  })
                }
                className="flex h-6 w-6 items-center justify-center rounded border border-blue-500/20 bg-blue-600/10 text-blue-500 hover:bg-blue-600 hover:text-white"
              >
                <Pencil size={12} />
              </button>
              <button
                type="button"
                title={locale.AFKLabel}
                onClick={() => handleLobbyPlayerAfkToggle(player)}
                className={`flex h-6 w-6 items-center justify-center rounded border transition-colors ${
                  player.afk
                    ? "border-amber-500/50 bg-amber-500/25 text-amber-400"
                    : "border-amber-500/20 bg-amber-500/10 text-amber-500 hover:bg-amber-500/20"
                }`}
              >
                <UserX size={12} />
              </button>
              <button
                type="button"
                title={locale.Delete}
                onClick={() => setLobbyDeleteTarget(player)}
                className="flex h-6 w-6 items-center justify-center rounded border border-red-500/20 bg-red-600/10 text-red-500 hover:bg-red-600 hover:text-white"
              >
                <Trash2 size={12} />
              </button>
            </div>
          </div>
        ),
      },
      {
        key: "points",
        size: 1.6,
        header: locale.QueuePointsLabel,
        thClassName: "text-center",
        tdClassName: "text-center font-mono font-black tabular-nums",
        render: (player) => player.points ?? 0,
      },
    ],
    [
      locale,
      theme,
      handleLobbyPlayerAfkToggle,
    ],
  );

  const trialDefinitionColumns = useMemo(
    () => [
      {
        key: "name",
        size: 2,
        header: locale.TrialDefinitionNameLabel,
        render: (definition) => (
          <span className="font-black text-[11px] uppercase italic">
            {definition.name || "—"}
          </span>
        ),
      },
      {
        key: "description",
        size: 4,
        header: locale.TrialDefinitionDescriptionLabel,
        render: (definition) => (
          <div className="whitespace-normal break-words text-[10px] font-bold leading-snug opacity-80">
            {definition.description || "—"}
          </div>
        ),
      },
      {
        key: "points",
        size: 1.1,
        header: locale.TrialDefinitionPointsLabel,
        thClassName: "text-center pr-1",
        tdClassName: "text-center font-mono font-black tabular-nums",
        render: (definition) => definition.points ?? 0,
      },
      {
        key: "options",
        size: 1.4,
        header: locale.Options,
        thStyle: { paddingLeft: "0.5rem" },
        tdStyle: { paddingLeft: "0.5rem" },
        render: (definition) => (
          <div className="flex items-center justify-end gap-1">
            <IconAction
              icon={<Pencil size={13} />}
              label={locale.Edit}
              onClick={() =>
                setTrialDefinitionModal({
                  open: true,
                  definition,
                })
              }
              className="bg-blue-600/10 text-blue-500 border-blue-500/20 hover:bg-blue-600 hover:text-white"
            />
            <IconAction
              icon={<Trash2 size={13} />}
              label={locale.Delete}
              onClick={() => handleDeleteTrialDefinition(definition)}
              className="bg-red-600/10 text-red-500 border-red-500/20 hover:bg-red-600 hover:text-white"
            />
          </div>
        ),
      },
    ],
    [handleDeleteTrialDefinition, locale],
  );

  const trialResultColumns = useMemo(() => {
    const place = {
      key: "place",
      size: 0.6,
      header: locale.PlaceLabel,
      thClassName: "text-center",
      tdClassName: "text-center font-black tabular-nums",
      render: (row) => row.place,
    };
    const score = {
      key: "score",
      size: 1.4,
      header: locale.TotalPointsLabel,
      thClassName: "text-center",
      tdClassName: "text-center font-mono font-black tabular-nums",
      render: (row) => row.score,
    };
    const participant = {
      key: "participant",
      size: 3,
      header: locale.Participant,
      thClassName: "text-center",
      tdClassName: "text-center",
      render: (row) => (
        <ParticipantLabel
          tag={row.tag}
          name={row.name}
          theme={theme}
        />
      ),
    };

    return [place, participant, score];
  }, [locale, mode, theme]);

  const emptyTableLocale = useMemo(
    () => ({
      Table: {
        NoData: locale.NoEntriesTitle,
        NoDataAccordingFilters: locale.NoEntriesDescription,
      },
    }),
    [locale],
  );

  const buildWidgetUrl = useCallback(
    (view) => {
      if (!widgetBaseUrl) return "";
      const params = new URLSearchParams();
      params.set("mode", mode);
      if (view) params.set("view", view);
      return `${widgetBaseUrl}/q?${params.toString()}`;
    },
    [widgetBaseUrl, mode],
  );

  const embedUrl = useMemo(() => buildWidgetUrl(), [buildWidgetUrl]);
  const trialParticipantsUrl = useMemo(
    () => (mode === "trial" ? buildWidgetUrl("trial-participants") : ""),
    [buildWidgetUrl, mode],
  );
  const trialDefinitionsUrl = useMemo(
    () => (mode === "trial" ? buildWidgetUrl("trial-definitions") : ""),
    [buildWidgetUrl, mode],
  );
  const settingsPanelUrl = useMemo(
    () => (widgetBaseUrl ? `${widgetBaseUrl}/p/q` : ""),
    [widgetBaseUrl],
  );
  const linkEntries = useMemo(() => {
    const entries = [];
    if (mode === "trial") {
      if (trialParticipantsUrl) {
        entries.push({
          id: "trial-participants",
          label: locale.TrialParticipantsTitle,
          value: trialParticipantsUrl,
          panel: false,
        });
      }
      if (trialDefinitionsUrl) {
        entries.push({
          id: "trial-definitions",
          label: locale.TrialDefinitionsTitle,
          value: trialDefinitionsUrl,
          panel: false,
        });
      }
    } else if (embedUrl) {
      entries.push({
        id: "widget",
        label: locale.LinkOfWidgetHint?.Question || "Widget link",
        value: embedUrl,
        panel: false,
      });
    }
    if (settingsPanelUrl) {
      entries.push({
        id: "settings-panel",
        label: locale.SettingsPanelLinkHint?.Question || "Settings panel",
        value: settingsPanelUrl,
        panel: true,
      });
    }
    return entries;
  }, [
    mode,
    embedUrl,
    trialParticipantsUrl,
    trialDefinitionsUrl,
    settingsPanelUrl,
    locale,
  ]);
  const activeLink = linkEntries.length
    ? linkEntries[linkIndex % linkEntries.length]
    : null;
  const stepLink = useCallback(
    (delta) => {
      if (linkEntries.length < 2) return;
      setLinkIndex(
        (prev) => (prev + delta + linkEntries.length) % linkEntries.length,
      );
    },
    [linkEntries.length],
  );

  useEffect(() => {
    setLinkIndex(0);
  }, [mode]);

  useEffect(() => {
    setLinkIndex((prev) => (prev >= linkEntries.length ? 0 : prev));
  }, [linkEntries.length]);

  const widgetState = useMemo(
    () => ({
      theme: themeElectronicQueue,
      mode,
      scale: tableScale,
      onlineScale,
      offlineScale,
      lobbyScale,
      lang,
      trialPointValue,
      trialFailPenalty,
      trialWinStreakBonus,
      trialRanked,
      lobbyPointValue,
      lobbyWinStreakBonus,
      lobbyRoundPointValue,
      lobbyWinStreakLimit,
      lobbyRoundCells,
      muted,
    }),
    [
      themeElectronicQueue,
      mode,
      tableScale,
      onlineScale,
      offlineScale,
      lobbyScale,
      lang,
      trialPointValue,
      trialFailPenalty,
      trialWinStreakBonus,
      trialRanked,
      lobbyPointValue,
      lobbyWinStreakBonus,
      lobbyRoundPointValue,
      lobbyWinStreakLimit,
      lobbyRoundCells,
      muted,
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

  const togglePause = useCallback(async () => {
    if (!isWidgetElectronicQueueRunning || !widgetBaseUrl || pauseWriteRef.current) {
      return;
    }
    const next = !paused;
    pauseWriteRef.current = true;
    setPaused(next);
    try {
      const res = await fetch(`${widgetBaseUrl}/widgets/electronic-queue/pause`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ paused: next }),
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
    } catch (err) {
      console.warn("[electronic-queue] pause sync failed:", err);
    } finally {
      pauseWriteRef.current = false;
    }
  }, [isWidgetElectronicQueueRunning, widgetBaseUrl, paused]);

  useEffect(() => {
    if (!isWidgetElectronicQueueRunning || !widgetBaseUrl) return;
    let cancelled = false;
    const syncPaused = async () => {
      if (pauseWriteRef.current) return;
      try {
        const res = await fetch(`${widgetBaseUrl}/widgets/electronic-queue/state`, {
          cache: "no-store",
        });
        if (!res.ok) return;
        const data = await res.json();
        if (!cancelled && !pauseWriteRef.current) {
          setPaused(Boolean(data.paused));
        }
      } catch (err) {
        console.warn("[electronic-queue] pause state poll failed:", err);
      }
    };
    syncPaused();
    const id = setInterval(syncPaused, 1000);
    return () => {
      cancelled = true;
      clearInterval(id);
    };
  }, [isWidgetElectronicQueueRunning, widgetBaseUrl]);

  const isStartDisabled = isProcessing || isWidgetElectronicQueueRunning;
  const isStopDisabled = isProcessing;
  const getButtonStyle = getLaunchButtonStyle(
    isWidgetElectronicQueueRunning,
    false,
  );

  useHotkeyAction("pageStart", () => {
    if (isStartDisabled) return;
    handleToggle();
  }, isHotkeyPageActive);

  useHotkeyAction("pageStop", () => {
    if (!isWidgetElectronicQueueRunning || isStopDisabled) return;
    handleToggle();
  }, isHotkeyPageActive);

  useHotkeyAction("widgetNextTheme", () => {
    if (themeOptions.length === 0) return;
    const currentIndex = themeOptions.findIndex(
      (option) => option.value === themeElectronicQueue,
    );
    const next = themeOptions[(currentIndex + 1) % themeOptions.length];
    if (next) handleThemeChange(next.value);
  }, isHotkeyPageActive);

  useHotkeyAction("pagePause", () => {
    if (!isWidgetElectronicQueueRunning) return;
    togglePause();
  }, isHotkeyPageActive);

  useHotkeyAction("nextMode", () => {
    const modes = ["online", "offline", "lobby", "matchmaking", "trial"];
    const currentIndex = modes.indexOf(mode);
    handleModeChange(modes[(currentIndex + 1) % modes.length]);
  }, isHotkeyPageActive);

  useHotkeyAction("scaleUp", () => {
    handleTableScaleChange(clampTableScale(tableScale + 5));
  }, isHotkeyPageActive);

  useHotkeyAction("scaleDown", () => {
    handleTableScaleChange(clampTableScale(tableScale - 5));
  }, isHotkeyPageActive);

  useHotkeyAction("queueToggleSound", () => {
    updateConfig("widgets", {
      electronicQueue: { muted: !muted },
    });
  });

  useHotkeyAction("queueSummarize", () => {
    if (
      trialSummarizing ||
      (mode !== "trial" && mode !== "lobby" && mode !== "matchmaking")
    ) {
      return;
    }
    handleSummarizeTrial();
  });

  useEffect(() => {
    lobbyFillHeldRef.current = false;
    if (hotkeysDisabled || !isHotkeyPageActive || mode !== "matchmaking") return;

    const binding = normalizeHotkey(
      resolveHotkeys(storedHotkeys).lobbyFillCells,
    );
    if (!binding) return;

    const tokens = binding.split("+").filter(Boolean);
    const modifierOnly =
      tokens.length === 1 &&
      ["Ctrl", "Alt", "Shift", "Meta"].includes(tokens[0]);
    const modifierName = (event) => {
      if (event.key === "Control") return "Ctrl";
      if (event.key === "Shift") return "Shift";
      if (event.key === "Alt") return "Alt";
      if (event.key === "Meta") return "Meta";
      return "";
    };
    const matchesModifierOnly = (event) =>
      modifierOnly && modifierName(event) === tokens[0];
    const isTypingTarget = (target) =>
      target instanceof HTMLElement &&
      (target.isContentEditable ||
        target.tagName === "INPUT" ||
        target.tagName === "TEXTAREA" ||
        target.tagName === "SELECT");

    const handleKeyDown = (event) => {
      if (isTypingTarget(event.target)) return;
      if (
        modifierOnly
          ? matchesModifierOnly(event)
          : comboFromEvent(event) === binding
      ) {
        lobbyFillHeldRef.current = true;
      }
    };
    const handleKeyUp = (event) => {
      if (modifierOnly && !matchesModifierOnly(event)) return;
      lobbyFillHeldRef.current = false;
    };
    const clear = () => {
      lobbyFillHeldRef.current = false;
    };

    window.addEventListener("keydown", handleKeyDown, true);
    window.addEventListener("keyup", handleKeyUp, true);
    window.addEventListener("blur", clear);
    return () => {
      window.removeEventListener("keydown", handleKeyDown, true);
      window.removeEventListener("keyup", handleKeyUp, true);
      window.removeEventListener("blur", clear);
      lobbyFillHeldRef.current = false;
    };
  }, [hotkeysDisabled, isHotkeyPageActive, mode, storedHotkeys]);

  const showSummary =
    (mode === "trial" || mode === "lobby" || mode === "matchmaking") &&
    trialRanked;

  const lobbyCurrent = lobbyData.current;
  const lobbyQueueGroups = useMemo(() => {
    const query = searchQuery.trim().toLowerCase();
    const matches = (player) =>
      !query ||
      [player.tag, player.name, player.status, player.afk ? "afk" : ""]
        .join(" ")
        .toLowerCase()
        .includes(query);

    const indexed = lobbyQueueAll.map((player, index) => ({
      ...player,
      queueIndex: index + 1,
    }));
    const groups =
      indexed.length <= 13
        ? [indexed]
        : [indexed.slice(0, 13), indexed.slice(13, 26)];

    return groups.map((group) => group.filter(matches));
  }, [lobbyQueueAll, searchQuery]);
  const lobbyHasCurrent = !!(
    lobbyCurrent.player1?.id || lobbyCurrent.player2?.id
  );
  const lobbyCurrentComplete = !!(
    lobbyCurrent.player1?.id && lobbyCurrent.player2?.id
  );
  const lobbyTargetWins = getLobbyTargetWins(lobbyCurrent.format);
  const lobbyMatchComplete =
    (Number(lobbyCurrent.boutWins1) || 0) >= lobbyTargetWins ||
    (Number(lobbyCurrent.boutWins2) || 0) >= lobbyTargetWins;

  const lobbyDeleteMessage = useMemo(() => {
    const name =
      [lobbyDeleteTarget?.tag, lobbyDeleteTarget?.name]
        .filter(Boolean)
        .join(" ") || `#${lobbyDeleteTarget?.id ?? ""}`;
    return (
      <>
        {locale.DeleteLobbyPlayerMessage?.split("%v")[0] ?? ""}
        <span className="text-red-500 font-black italic">{name}</span>
        {locale.DeleteLobbyPlayerMessage?.split("%v")[1] ?? ""}
      </>
    );
  }, [locale.DeleteLobbyPlayerMessage, lobbyDeleteTarget]);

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

  const clearModal = useMemo(() => {
    if (clearTarget === "lobbyQueue") {
      return {
        title: locale.ClearLobbyQueueTitle,
        message: locale.ClearLobbyQueueMessage,
      };
    }
    if (clearTarget === "trialParticipants") {
      return {
        title: locale.ClearTrialParticipantsTitle,
        message: locale.ClearTrialParticipantsMessage,
      };
    }
    if (clearTarget === "trialDefinitions") {
      return {
        title: locale.ClearTrialDefinitionsTitle,
        message: locale.ClearTrialDefinitionsMessage,
      };
    }
    if (clearTarget === "modeQueue") {
      return {
        title: locale.ClearModeQueueTitle,
        message: locale.ClearModeQueueMessage,
      };
    }
    return null;
  }, [clearTarget, locale]);

  return (
    <PanelTemplate themeClasses={themeClasses}>
      <div className="w-full flex-1 min-h-0 flex flex-col gap-4">
        {/* Toolbar */}
        <div className="flex flex-col lg:flex-row lg:flex-nowrap items-stretch gap-2 w-full">
          <ToolbarButton
            icon={<Plus size={16} />}
            label={mode === "matchmaking" ? locale.AddPlayer : locale.AddField}
            onClick={() => {
              if (
                mode === "matchmaking" &&
                (lobbyData.players || []).length >= 26
              ) {
                showError(locale.LobbyQueueFullError);
                return;
              }
              setEntryModal({ open: true, entry: null });
            }}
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
              className={`w-full pl-12 pr-6 h-full min-h-11 rounded-xl border text-[12px] font-bold outline-none focus:ring-2 focus:ring-blue-600/20 ${
                theme === "dark"
                  ? "bg-black/40 border-white/10 text-white"
                  : "bg-white border-slate-200"
              }`}
            />
          </div>

          <div
            className={`shrink-0 ${
              String(lang).toUpperCase() === "RU" ? "w-[32rem]" : "w-[28rem]"
            }`}
          >
            <ToggleSwitch
              compact
              dense
              label={
                <>
                  {locale.ModeLabel}
                  <HotkeyHint
                    actionId="nextMode"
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
                { value: "matchmaking", label: locale.MatchmakingMode },
                { value: "trial", label: locale.TrialMode },
              ]}
              color="amber"
              themeClasses={themeClasses}
              onChange={handleModeChange}
            />
          </div>
        </div>

        {/* Electronic queue table */}
        <div className="relative flex-1 min-h-0 flex flex-col overflow-hidden">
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
                } border-b border-white/5 overflow-hidden shrink-0 pr-[6px]`}
              >
                <table className="w-full text-left text-[11px] table-fixed">
                  <TableHeader columns={trialResultColumns} theme={theme} />
                </table>
              </div>

              <div
                className={`flex-1 min-h-0 ${
                  summaryRows.length > 0
                    ? "overflow-y-auto overflow-x-hidden custom-scrollbar [scrollbar-gutter:stable] pb-16"
                    : "overflow-hidden"
                }`}
              >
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
          ) : mode === "matchmaking" ? (
            <div className="flex flex-1 min-h-0 flex-col gap-3">
              <div className="flex shrink-0 flex-col">
                <div className="flex items-center justify-between gap-2 py-1">
                  <span className="text-sm font-black uppercase italic tracking-wider">
                    {locale.CurrentMatchTitle}
                  </span>
                  <div className="flex items-center gap-2">
                    {lobbyHasCurrent && (
                      <button
                        type="button"
                        onClick={handleLobbyReset}
                        disabled={lobbyBusy}
                        className="flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border border-red-500/30 bg-red-600/10 px-3 text-[10px] font-black uppercase italic text-red-500 transition-colors hover:bg-red-600 hover:text-white disabled:opacity-50"
                      >
                        <RotateCcw size={14} />
                        {locale.ResetMatch}
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={
                        lobbyCurrentComplete
                          ? handleLobbyFinish
                          : handleLobbyStart
                      }
                      disabled={
                        lobbyBusy ||
                        (lobbyCurrentComplete && !lobbyMatchComplete)
                      }
                      className={`flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border px-3 text-[10px] font-black uppercase italic transition-colors disabled:opacity-50 ${
                        lobbyMatchComplete
                          ? "border-green-500 bg-green-600 text-white"
                          : lobbyCurrentComplete
                            ? themeClasses.field
                            : "border-blue-500 bg-blue-600 text-white"
                      }`}
                    >
                      {lobbyCurrentComplete ? (
                        <Check size={14} />
                      ) : (
                        <Play size={14} className="fill-white" />
                      )}
                      {lobbyCurrentComplete
                        ? locale.FinishMatch
                        : locale.StartMatch}
                    </button>
                  </div>
                </div>

                <div
                  className={`${
                    theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                  } border-b border-white/5 overflow-hidden shrink-0`}
                >
                  <table className="w-full text-left text-[11px] table-fixed">
                    <TableHeader columns={lobbyCurrentColumns} theme={theme} />
                  </table>
                </div>

                <div className="shrink-0">
                  <table className="w-full text-left text-[11px] table-fixed border-collapse">
                    <TableBody
                      players={lobbyHasCurrent ? [lobbyCurrent] : []}
                      columns={lobbyCurrentColumns}
                      locale={emptyTableLocale}
                      loading={lobbyLoading}
                      compactEmpty
                    />
                  </table>
                </div>
              </div>

              <div className="flex flex-1 min-h-0 flex-col">
                <div className="flex shrink-0 items-center justify-between gap-2 py-1">
                  <span className="text-sm font-black uppercase italic tracking-wider">
                    {locale.WaitingQueueTitle}
                  </span>
                  <button
                    type="button"
                    onClick={() => setClearTarget("lobbyQueue")}
                    disabled={lobbyQueueAll.length === 0}
                    className="flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border border-red-500/30 bg-red-600/10 px-3 text-[10px] font-black uppercase italic text-red-500 transition-colors hover:bg-red-600 hover:text-white disabled:opacity-40"
                  >
                    <Trash2 size={14} />
                    {locale.ClearQueue}
                  </button>
                </div>

                <div className="flex flex-1 min-h-0 gap-2">
                  {lobbyQueueGroups.map((group, groupIndex) => (
                    <div
                      key={groupIndex}
                      className="flex flex-1 min-w-0 min-h-0 flex-col"
                    >
                      <div
                        className={`${
                          theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                        } border-b border-white/5 overflow-hidden shrink-0 pr-[6px]`}
                      >
                        <table className="w-full text-left text-[11px] table-fixed">
                          <TableHeader
                            columns={lobbyQueueColumns}
                            theme={theme}
                          />
                        </table>
                      </div>

                      <div
                        className={`flex-1 min-h-0 ${
                          group.length > 0
                            ? "overflow-y-auto overflow-x-hidden custom-scrollbar [scrollbar-gutter:stable]"
                            : "overflow-hidden"
                        }`}
                      >
                        <table className="w-full text-left text-[11px] table-fixed border-collapse">
                          <TableBody
                            players={group}
                            columns={lobbyQueueColumns}
                            locale={emptyTableLocale}
                            loading={lobbyLoading}
                            dense
                            compactEmpty
                            rowProps={(player) => ({
                              draggable: true,
                              onDragStart: (event) =>
                                handleLobbyDragStart(event, player),
                              onDragOver: (event) =>
                                handleLobbyDragOver(event, player),
                              onDragLeave: () =>
                                setLobbyDragOverId((prev) =>
                                  prev === player.id ? null : prev,
                                ),
                              onDrop: (event) =>
                                handleLobbyDrop(event, player),
                              onDragEnd: handleLobbyDragEnd,
                            })}
                            rowClassName={(player) =>
                              `${
                                lobbyDragId === player.id ? "opacity-40" : ""
                              } ${
                                lobbyDragOverId === player.id
                                  ? "bg-blue-500/10"
                                  : ""
                              }`
                            }
                          />
                        </table>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          ) : mode === "trial" ? (
            <div className="flex flex-1 min-h-0 gap-3">
              <div className="flex flex-1 min-w-0 min-h-0 flex-col">
                <div className="flex shrink-0 items-center justify-between gap-2 py-1">
                  <span className="text-sm font-black uppercase italic tracking-wider">
                    {locale.TrialParticipantsTitle}
                  </span>
                  <button
                    type="button"
                    onClick={() => setClearTarget("trialParticipants")}
                    disabled={entries.length === 0}
                    className="flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border border-red-500/30 bg-red-600/10 px-3 text-[10px] font-black uppercase italic text-red-500 transition-colors hover:bg-red-600 hover:text-white disabled:opacity-40"
                  >
                    <Trash2 size={14} />
                    {locale.ClearList}
                  </button>
                </div>
                <div
                  className={`${
                    theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                  } border-b border-white/5 overflow-hidden shrink-0 pr-[6px]`}
                >
                  <table className="w-full text-left text-[11px] table-fixed">
                    <TableHeader columns={columns} theme={theme} />
                  </table>
                </div>
                <div
                  className={`flex-1 min-h-0 ${
                    filteredEntries.length > 0
                      ? "overflow-y-auto overflow-x-hidden custom-scrollbar [scrollbar-gutter:stable]"
                      : "overflow-hidden"
                  }`}
                >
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
              </div>

              <div className="flex flex-1 min-w-0 min-h-0 flex-col">
                <div className="flex shrink-0 items-center justify-between gap-2 py-1">
                  <span className="text-sm font-black uppercase italic tracking-wider">
                    {locale.TrialDefinitionsTitle}
                  </span>
                  <div className="flex items-center gap-2">
                    {trialDefinitions.length < 5 && (
                      <button
                        type="button"
                        onClick={() =>
                          setTrialDefinitionModal({
                            open: true,
                            definition: null,
                          })
                        }
                        className={`flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border px-3 text-[10px] font-black uppercase italic transition-colors ${themeClasses.field}`}
                      >
                        <Plus size={14} />
                        {locale.TrialDefinitionAdd}
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => setClearTarget("trialDefinitions")}
                      disabled={trialDefinitions.length === 0}
                      className="flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border border-red-500/30 bg-red-600/10 px-3 text-[10px] font-black uppercase italic text-red-500 transition-colors hover:bg-red-600 hover:text-white disabled:opacity-40"
                    >
                      <Trash2 size={14} />
                      {locale.ClearList}
                    </button>
                  </div>
                </div>
                <div
                  className={`${
                    theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                  } border-b border-white/5 overflow-hidden shrink-0 pr-[6px]`}
                >
                  <table className="w-full text-left text-[11px] table-fixed">
                    <TableHeader
                      columns={trialDefinitionColumns}
                      theme={theme}
                    />
                  </table>
                </div>
                <div
                  className={`flex-1 min-h-0 ${
                    trialDefinitions.length > 0
                      ? "overflow-y-auto overflow-x-hidden custom-scrollbar [scrollbar-gutter:stable]"
                      : "overflow-hidden"
                  }`}
                >
                  <table className="w-full text-left text-[11px] table-fixed border-collapse">
                    <TableBody
                      players={trialDefinitions}
                      columns={trialDefinitionColumns}
                      locale={emptyTableLocale}
                      loading={trialDefinitionsLoading}
                    />
                  </table>
                </div>
              </div>
            </div>
          ) : (
            <>
              <div className="flex shrink-0 items-center justify-between gap-2 py-1">
                <span className="text-sm font-black uppercase italic tracking-wider">
                  {mode === "online"
                    ? locale.OnlineQueueTitle
                    : mode === "offline"
                      ? locale.OfflineQueueTitle
                      : locale.DuelsQueueTitle}
                </span>
                <div className="flex items-center gap-2">
                  {(mode === "online" || mode === "offline") && (
                    <button
                      type="button"
                      onClick={() => setQueueImportOpen(true)}
                      className="flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border border-blue-500/30 bg-blue-600/10 px-3 text-[10px] font-black uppercase italic text-blue-500 transition-colors hover:bg-blue-600 hover:text-white"
                    >
                      <FileUp size={14} />
                      {locale.AddQueueButton}
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => setClearTarget("modeQueue")}
                    disabled={entries.length === 0}
                    className="flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border border-red-500/30 bg-red-600/10 px-3 text-[10px] font-black uppercase italic text-red-500 transition-colors hover:bg-red-600 hover:text-white disabled:opacity-40"
                  >
                    <Trash2 size={14} />
                    {locale.ClearQueue}
                  </button>
                </div>
              </div>

              {/* Header table */}
              <div
                className={`${
                  theme === "dark" ? "bg-[#111]" : "bg-slate-100"
                } border-b border-white/5 overflow-hidden shrink-0 pr-[6px]`}
              >
                <table className="w-full text-left text-[11px] table-fixed">
                  <TableHeader columns={columns} theme={theme} />
                </table>
              </div>

              {/* Body table */}
              <div
                className={`flex-1 min-h-0 ${
                  filteredEntries.length > 0
                    ? "overflow-y-auto overflow-x-hidden custom-scrollbar [scrollbar-gutter:stable] pb-16"
                    : "overflow-hidden"
                }`}
              >
                <table className="w-full text-left text-[11px] table-fixed border-collapse">
                  <TableBody
                    players={filteredEntries}
                    columns={columns}
                    locale={emptyTableLocale}
                    loading={loading}
                    rowProps={
                      mode === "lobby" ||
                      mode === "online" ||
                      mode === "offline"
                        ? (entry) => ({
                            draggable: true,
                            onDragStart: (event) =>
                              handleDuelDragStart(event, entry),
                            onDragOver: (event) =>
                              handleDuelDragOver(event, entry),
                            onDragLeave: () => {
                              setDuelDragOverId((prev) =>
                                prev === entry.id ? null : prev,
                              );
                              setDuelDropHint((prev) =>
                                prev?.id === entry.id ? null : prev,
                              );
                            },
                            onDrop: (event) =>
                              handleDuelDrop(event, entry),
                            onDragEnd: handleDuelDragEnd,
                          })
                        : undefined
                    }
                    rowClassName={(entry) => {
                      const hint =
                        duelDropHint?.id === entry.id
                          ? duelDropHint.zone
                          : "";
                      return `${statusRowClass(entry)} ${
                        duelDragId === entry.id ? "opacity-40" : ""
                      } ${
                        hint === "before"
                          ? "shadow-[inset_0_3px_0_0_#3b82f6]"
                          : hint === "after"
                            ? "shadow-[inset_0_-3px_0_0_#3b82f6]"
                            : hint === "merge"
                              ? "bg-green-500/15 ring-1 ring-inset ring-green-500/40"
                              : hint === "invalid"
                                ? "bg-red-500/10"
                                : duelDragOverId === entry.id
                                  ? "bg-blue-500/10"
                                  : ""
                      }`;
                    }}
                    emptyPaddingClass={
                      mode === "offline" && filteredEntries.length === 0
                        ? "p-6"
                        : "p-12"
                    }
                  />
                </table>
              </div>
            </>
          )}

        </div>

        <div className="relative z-20 flex shrink-0 items-end justify-between gap-2">
          <div className="flex items-end gap-2">
            <button
              type="button"
              onClick={() =>
                updateConfig("widgets", {
                  electronicQueue: { muted: !muted },
                })
              }
              title={muted ? locale.SoundOff : locale.SoundOn}
              aria-label={muted ? locale.SoundOff : locale.SoundOn}
              className={`flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border px-3 text-[10px] font-black uppercase italic transition-colors ${themeClasses.field}`}
            >
              {muted ? <VolumeX size={14} /> : <Volume2 size={14} />}
              {muted ? locale.SoundOff : locale.SoundOn}
            </button>
            <button
              type="button"
              onClick={() => setModeSettingsOpen(true)}
              className={`flex h-8 items-center gap-2 whitespace-nowrap rounded-lg border px-3 text-[10px] font-black uppercase italic transition-colors ${themeClasses.field}`}
            >
              <Settings2 size={14} />
              {locale.ModeSettingsButton}
            </button>
            {(mode === "trial" ||
              mode === "lobby" ||
              mode === "matchmaking") && (
              <button
                type="button"
                onClick={handleSummarizeTrial}
                disabled={trialSummarizing}
                title={locale.TrialSummarizeHint?.Answer}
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
            )}
            {isWidgetElectronicQueueRunning && activeLink && (
              <div className="flex w-96 min-w-0 shrink-0 items-end gap-1">
                <button
                  type="button"
                  onClick={() => stepLink(-1)}
                  disabled={linkEntries.length < 2}
                  className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border transition-colors disabled:opacity-20 ${themeClasses.field}`}
                >
                  <ChevronLeft size={16} />
                </button>
                <div className="min-w-0 flex-1">
                  {activeLink.panel ? (
                    <SettingsPanelLinkField
                      url={activeLink.value}
                      label={activeLink.label}
                      locale={locale}
                      theme={theme}
                      themeClasses={themeClasses}
                    />
                  ) : (
                    <Field
                      solid
                      variant="copy"
                      icon={Link2}
                      label={activeLink.label}
                      iconHint={locale.LinkOfWidgetHint}
                      value={activeLink.value}
                      height="2rem"
                      themeClasses={themeClasses}
                    />
                  )}
                </div>
                <button
                  type="button"
                  onClick={() => stepLink(1)}
                  disabled={linkEntries.length < 2}
                  className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border transition-colors disabled:opacity-20 ${themeClasses.field}`}
                >
                  <ChevronRight size={16} />
                </button>
              </div>
            )}
          </div>

          <div className="flex items-end gap-2">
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
                onClick={togglePause}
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
        trialDefinitions={trialDefinitions}
        formatOptions={formatSelectOptions}
        onImportParticipants={handleImportParticipants}
      />

      <ElectronicQueueImportModal
        isOpen={queueImportOpen}
        onClose={() => setQueueImportOpen(false)}
        onImport={handleImportQueue}
        onPlatformImport={handleOpenPlatformImport}
        onExportTemplate={handleExportQueueTemplate}
        platformId={tournamentPlatformId}
        platformSelected={tournamentPlatformSelected}
        locale={locale}
        themeClasses={themeClasses}
      />

      <TournamentBracketImportModal
        isOpen={platformImportOpen}
        onClose={() => setPlatformImportOpen(false)}
        onSubmit={handlePlatformImportSubmit}
        onError={handlePlatformImportError}
        platformId={tournamentPlatformId}
        locale={locale}
        themeClasses={themeClasses}
      />

      <ElectronicQueueModeSettingsModal
        isOpen={modeSettingsOpen}
        onClose={() => setModeSettingsOpen(false)}
        mode={mode}
        locale={locale}
        themeClasses={themeClasses}
        values={{
          lobbyPointValue,
          lobbyWinStreakBonus,
          lobbyWinStreakLimit,
          lobbyRoundPointValue,
          lobbyRoundCells,
        }}
        handlers={{
          lobbyPointValue: handleLobbyPointValueChange,
          lobbyWinStreakBonus: handleLobbyWinStreakBonusChange,
          lobbyWinStreakLimit: handleLobbyWinStreakLimitChange,
          lobbyRoundPointValue: handleLobbyRoundPointValueChange,
          lobbyRoundCells: handleLobbyRoundCellsChange,
        }}
        widgetTheme={themeElectronicQueue}
        themeOptions={themeOptions}
        onThemeChange={handleThemeChange}
        scale={tableScale}
        onScaleChange={handleTableScaleChange}
        scaleResetValue={
          mode === "offline"
            ? 130
            : mode === "lobby" || mode === "matchmaking"
              ? 180
              : 150
        }
      />

      <ElectronicQueueTrialDefinitionModal
        isOpen={trialDefinitionModal.open}
        onClose={() =>
          setTrialDefinitionModal({ open: false, definition: null })
        }
        onSave={handleSaveTrialDefinition}
        definition={trialDefinitionModal.definition}
        loading={trialDefinitionSaving}
        locale={locale}
        themeClasses={themeClasses}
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

      <ConfirmModal
        isOpen={!!lobbyDeleteTarget}
        onClose={() => setLobbyDeleteTarget(null)}
        onConfirm={handleDeleteLobbyPlayer}
        loading={lobbyDeleteLoading}
        title={locale.DeleteLobbyPlayerTitle}
        message={lobbyDeleteMessage}
        confirmLabel={locale.DeleteEntryConfirm}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={!!clearTarget}
        onClose={() => setClearTarget(null)}
        onConfirm={handleClearList}
        loading={clearLoading}
        title={clearModal?.title}
        message={clearModal?.message ?? ""}
        confirmLabel={locale.ClearConfirm}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <SuccessModal
        isOpen={templateSuccessOpen}
        onClose={() => setTemplateSuccessOpen(false)}
        title={locale.ImportQueueTemplateSuccessTitle}
        message={templateSuccessMessage}
        locale={locale}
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
