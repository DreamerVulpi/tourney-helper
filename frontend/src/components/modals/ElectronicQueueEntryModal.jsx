import React, { useEffect, useRef, useState } from "react";
import { ArrowLeftRight, Check, Clock, FileText, Key, Minus, Monitor, Plus, Save, User, UserSearch, Users, X } from "lucide-react";

import { Modal } from "./Modal.jsx";
import ElectronicQueueParticipantPickerModal from "./ElectronicQueueParticipantPickerModal.jsx";
import { Field } from "../ui/Field.jsx";
import { CompactStepper } from "../ui/CompactStepper.jsx";
import { HelpHint } from "../ui/HelpHint.jsx";
import { FORMAT_OPTIONS } from "../../utils/formatMatches.js";

const FORMAT_SELECT_OPTIONS = [
  { value: "", label: "—" },
  ...FORMAT_OPTIONS,
];

const pad2 = (value) => String(value).padStart(2, "0");

const parse24 = (value) => {
  const match = String(value ?? "").trim().match(/^(\d{1,2}):(\d{1,2})$/);
  if (!match) return null;
  const hour = Number(match[1]);
  const minute = Number(match[2]);
  if (hour < 0 || hour > 23 || minute < 0 || minute > 59) return null;
  return { hour, minute };
};

const parse12 = (value, meridiem) => {
  const match = String(value ?? "")
    .trim()
    .match(/^(\d{1,2})(?::(\d{1,2}))?\s*(AM|PM)?$/i);
  if (!match) return null;
  const hour = Number(match[1]);
  const minute = Number(match[2] ?? 0);
  const period = String(match[3] || meridiem || "PM").toUpperCase();
  if (hour < 1 || hour > 12 || minute < 0 || minute > 59) return null;
  return {
    hour: (hour % 12) + (period === "PM" ? 12 : 0),
    minute,
  };
};

const to12Hour = (hour, minute) => {
  const period = hour >= 12 ? "PM" : "AM";
  const hour12 = hour % 12 || 12;
  return {
    time: `${hour12}:${pad2(minute)}`,
    meridiem: period,
  };
};

const normalizeStatus = (value) => {
  const status = String(value ?? "").trim();
  if (
    status === "in_progress" ||
    status === "done" ||
    status === "waiting" ||
    status === "late"
  ) {
    return status;
  }
  return "waiting";
};

const splitStartAt = (value) => {
  const raw = String(value ?? "").trim();
  const match = raw.match(/(AM|PM)/i);
  const meridiem = match ? match[1].toUpperCase() : "PM";
  const time = raw.replace(/(AM|PM)/gi, "").trim();
  return {
    format: match ? "12h" : "24h",
    time,
    meridiem,
  };
};

const emptyEntry = {
  tableId: "",
  matchId: "",
  startAt: "",
  format: "FT2",
  teamTag1: "",
  participantName1: "",
  teamTag2: "",
  participantName2: "",
  status: "waiting",
  awardWinStreakBonus: false,
  bonusRounds: 0,
  result1: "0",
  result2: "0",
  broadcast: false,
  trialFlags: Array(5).fill(0),
};

const ResultStepper = ({ label, value, onChange, dqLabel, themeClasses, disabled = false }) => {
  const numeric = Number.isFinite(Number(value)) ? Number(value) : 0;
  const isDQ = /^(dq|тп)$/i.test(String(value ?? "").trim());

  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-center gap-1">
        <button
          type="button"
          disabled={disabled}
          onClick={() => onChange(isDQ ? "" : "DQ")}
          className={`rounded border px-1.5 py-0.5 text-[9px] font-black uppercase italic transition-colors disabled:cursor-not-allowed disabled:opacity-40 ${
            isDQ
              ? "border-blue-500 bg-blue-600 text-white"
              : "border-white/10 text-slate-400 hover:bg-white/5"
          }`}
        >
          {dqLabel}
        </button>
      </div>

      <label
        className={`text-xs font-black uppercase italic px-1 ${themeClasses.label}`}
      >
        {label}
      </label>
      <div
        className={`flex items-center justify-between gap-1 h-[2.1rem] rounded-xl border px-1 ${themeClasses.field}`}
      >
        <button
          type="button"
          disabled={disabled}
          onClick={() => onChange(String(Math.max(0, numeric - 1)))}
          className="w-6 h-6 flex items-center justify-center bg-red-600/10 text-red-500 rounded-md border border-red-500/20 hover:bg-red-500/20 transition-colors disabled:cursor-not-allowed disabled:opacity-40"
        >
          <Minus size={12} />
        </button>
        <input
          type="text"
          value={value ?? ""}
          disabled={disabled}
          onFocus={(event) => event.target.select()}
          onChange={(event) => onChange(event.target.value)}
          className="w-8 min-w-0 bg-transparent text-center text-sm font-black italic tabular-nums outline-none border-b border-transparent focus:border-blue-500/30 disabled:cursor-not-allowed disabled:opacity-40"
        />
        <button
          type="button"
          disabled={disabled}
          onClick={() => onChange(String(numeric + 1))}
          className="w-6 h-6 flex items-center justify-center bg-green-600/10 text-green-500 rounded-md border border-green-600/20 hover:bg-green-600/20 transition-colors disabled:cursor-not-allowed disabled:opacity-40"
        >
          <Plus size={12} />
        </button>
      </div>
    </div>
  );
};

const ParticipantOrDivider = ({ label }) => (
  <div className="flex items-center gap-3 text-[10px] font-black uppercase opacity-40">
    <div className="flex-1 h-px bg-current/20" />
    {label}
    <div className="flex-1 h-px bg-current/20" />
  </div>
);

const ElectronicQueueEntryModal = ({
  isOpen,
  onClose,
  onSave,
  entry,
  loading = false,
  locale,
  themeClasses,
  mode,
  trialDefinitions = [],
  formatOptions = FORMAT_SELECT_OPTIONS,
  onImportParticipants,
}) => {
  const isEdit = !!entry?.id;
  const isTrial = mode === "trial";
  const isMatchmaking = mode === "matchmaking";
  const isOnline = mode === "online";
  const isOffline = mode === "offline";
  const isDuels = mode === "lobby";
  const trialSlotCount = Math.min(
    5,
    Array.isArray(trialDefinitions) ? trialDefinitions.length : 0,
  );
  const [form, setForm] = useState(emptyEntry);
  const [timeFormat, setTimeFormat] = useState("24h");
  const [timeValue, setTimeValue] = useState("");
  const [meridiem, setMeridiem] = useState("PM");
  const [error, setError] = useState(null);
  const [pickerTarget, setPickerTarget] = useState(null);
  const fileInputRef = useRef(null);

  useEffect(() => {
    if (!isOpen) return;
    const time = splitStartAt(entry?.startAt);
    setForm({
      tableId: entry?.tableId ?? "",
      matchId: entry?.matchId ?? "",
      startAt: entry?.startAt ?? "",
      format: entry?.id
        ? String(entry?.format ?? "").trim()
        : String(entry?.format ?? "").trim() || "FT2",
      teamTag1: entry?.teamTag1 ?? entry?.tag ?? "",
      participantName1: entry?.participantName1 ?? entry?.name ?? "",
      teamTag2: entry?.teamTag2 ?? "",
      participantName2: entry?.participantName2 ?? "",
      status: normalizeStatus(entry?.status),
      awardWinStreakBonus: Boolean(entry?.awardWinStreakBonus),
      bonusRounds: 0,
      result1: String(entry?.result1 ?? "").trim() || "0",
      result2: String(entry?.result2 ?? "").trim() || "0",
      broadcast: Boolean(entry?.broadcast),
      trialFlags: Array.from({ length: 5 }, (_, index) => {
        const value = Number(entry?.trialFlags?.[index]) || 0;
        return value === 1 || value === -1 ? value : 0;
      }),
    });
    setTimeFormat(time.format);
    setTimeValue(time.time);
    setMeridiem(time.meridiem);
    setError(null);
    setPickerTarget(null);
  }, [isOpen, entry]);

  if (!isOpen) return null;

  const update = (patch) => {
    setForm((prev) => ({ ...prev, ...patch }));
    if (error) setError(null);
  };

  const toggleTrialFlag = (index) => {
    setForm((prev) => ({
      ...prev,
      trialFlags: prev.trialFlags.map((value, flagIndex) => {
        if (flagIndex !== index) return value;
        if (value === 1) return -1;
        if (value === -1) return 0;
        return 1;
      }),
    }));
    if (error) setError(null);
  };

  const handleParticipantPicked = (player) => {
    const name = String(
      player?.gameNickname ||
        player?.nickname ||
        player?.messengerLogin ||
        "",
    ).trim();

    if (!name || !pickerTarget) return;

    const teamTag = String(player?.teamTag || "").trim();
    update(
      pickerTarget === 2
        ? { participantName2: name, teamTag2: teamTag }
        : { participantName1: name, teamTag1: teamTag },
    );
    setPickerTarget(null);
  };



  const handleTextFile = async (event) => {
    const file = event.target.files?.[0];
    event.target.value = "";

    if (!file) return;

    try {
      const text = (await file.text()).replace(/^\uFEFF/, "");
      const participants = text
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter(Boolean);

      if (participants.length === 0) {
        setError(locale.PickParticipantFileEmpty);
        return;
      }

      await onImportParticipants?.(participants);
      onClose();
    } catch (err) {
      setError(String(err?.message ?? err) || locale.PickParticipantFileError);
    }
  };

  const handleTimeFormatChange = (next) => {
    if (next === timeFormat) return;

    if (next === "12h") {
      const parsed = parse24(timeValue);
      if (parsed) {
        const converted = to12Hour(parsed.hour, parsed.minute);
        setTimeValue(converted.time);
        setMeridiem(converted.meridiem);
      }
    } else {
      const parsed = parse12(timeValue, meridiem);
      if (parsed) {
        setTimeValue(`${pad2(parsed.hour)}:${pad2(parsed.minute)}`);
      }
    }

    setTimeFormat(next);
  };

  const handlePeriodChange = (period) => {
    if (timeFormat !== "12h") {
      const parsed = parse24(timeValue);
      if (parsed) {
        const converted = to12Hour(parsed.hour, parsed.minute);
        setTimeValue(converted.time);
      }
      setTimeFormat("12h");
    }
    setMeridiem(period);
  };

  const incompleteMatchResultsDisabled =
    (isDuels || isOnline || isOffline) &&
    !(
      (String(form.teamTag1 ?? "").trim() ||
        String(form.participantName1 ?? "").trim()) &&
      (String(form.teamTag2 ?? "").trim() ||
        String(form.participantName2 ?? "").trim())
    );

  const handleSwapSides = () => {
    setForm((prev) => ({
      ...prev,
      teamTag1: prev.teamTag2,
      participantName1: prev.participantName2,
      result1: prev.result2,
      teamTag2: prev.teamTag1,
      participantName2: prev.participantName1,
      result2: prev.result1,
    }));
    if (error) setError(null);
  };

  const handleSave = () => {
    const hasParticipant = (tag, name) =>
      Boolean(
        String(tag ?? "").trim() || String(name ?? "").trim(),
      );

    if (isTrial || isMatchmaking) {
      const participantFilled =
        String(form.participantName1 ?? "").trim() ||
        String(form.teamTag1 ?? "").trim();
      if (!participantFilled) {
        setError(locale.ValidationParticipantsRequired);
        return;
      }
    } else if (isDuels || isOnline || isOffline) {
      const participantFilled =
        hasParticipant(form.teamTag1, form.participantName1) ||
        hasParticipant(form.teamTag2, form.participantName2);
      if (!participantFilled) {
        setError(
          locale.ValidationParticipantRequired ??
            locale.ValidationParticipantsRequired,
        );
        return;
      }
    } else {
      const namesFilled =
        String(form.participantName1 ?? "").trim() &&
        String(form.participantName2 ?? "").trim();
      const tagsFilled =
        String(form.teamTag1 ?? "").trim() &&
        String(form.teamTag2 ?? "").trim();

      if (!namesFilled && !tagsFilled) {
        setError(locale.ValidationParticipantsRequired);
        return;
      }
    }
    setError(null);

    const trimmedTime = timeValue.replace(/(AM|PM)/gi, "").trim();
    let startAt = "";

    if (trimmedTime) {
      startAt =
        timeFormat === "12h"
          ? `${trimmedTime} ${meridiem}`
          : trimmedTime;
    }

    const payload = { ...form };
    if (isOnline) {
      payload.tableId = "";
    }
    if (isDuels) {
      payload.tableId = "";
      payload.matchId = "";
    }
    if ((isDuels || isOnline || isOffline) && !entry?.id) {
      payload.status = "waiting";
    }

    onSave({
      ...(entry?.id ? { id: entry.id } : {}),
      ...payload,
      startAt,
    });
  };

  const segmentClass = (active) =>
    `px-2.5 py-1 rounded-md text-[10px] font-black uppercase italic transition-all ${
      active
        ? "bg-blue-600 text-white shadow-[0_0_10px_rgba(37,99,235,0.3)]"
        : "text-slate-400 hover:text-slate-200"
    }`;

  const footer = (
    <button
      type="button"
      onClick={handleSave}
      disabled={loading}
      className="flex w-full items-center justify-center gap-2 h-12 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-[11px] font-black uppercase italic tracking-wider disabled:opacity-50"
    >
      <Save size={16} />
      {locale.SaveButton}
    </button>
  );

  return (
    <>
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={
        isMatchmaking
          ? isEdit
            ? locale.EditLobbyPlayerTitle
            : locale.AddLobbyPlayerTitle
          : isEdit
            ? locale.EditEntryTitle
            : locale.AddEntryTitle
      }
      icon={isEdit ? Save : Plus}
      iconColor="blue"
      themeClasses={themeClasses}
      footer={footer}
      width={
        isMatchmaking
          ? "max-w-lg"
          : isTrial
            ? "max-w-xl"
            : "max-w-5xl"
      }
    >
      <div className="p-6 space-y-3 max-h-[68vh] overflow-y-auto custom-scrollbar">
        <input
          ref={fileInputRef}
          type="file"
          accept=".txt,text/plain"
          className="hidden"
          onChange={handleTextFile}
        />

        {isMatchmaking && (
          <div className="space-y-2">
            <div className="flex flex-wrap items-end justify-center gap-3">
              <div className="w-28 shrink-0">
                <Field
                  icon={Users}
                  label={
                    <>
                      {locale.TeamTagPlaceholder}
                      <HelpHint
                        hint={locale.TeamTagHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.teamTag1}
                  onChange={(value) => update({ teamTag1: value })}
                  placeholder={locale.TeamTagPlaceholder}
                  themeClasses={themeClasses}
                />
              </div>
              <div className="flex-1 min-w-0">
                <Field
                  icon={User}
                  label={
                    <>
                      {locale.Participant}
                      <HelpHint
                        hint={locale.ParticipantNameHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.participantName1}
                  onChange={(value) => update({ participantName1: value })}
                  placeholder={locale.ParticipantPlaceholder}
                  themeClasses={themeClasses}
                />
              </div>
            </div>

            <ParticipantOrDivider label={locale.PickParticipantOrLabel} />

            <Field
              variant="button"
              icon={UserSearch}
              labelButton={locale.PickParticipantButton}
              height="2.4rem"
              themeClasses={themeClasses}
              onClick={() => setPickerTarget(1)}
            />

            {!isEdit && (
              <>
                <ParticipantOrDivider
                  label={locale.PickParticipantOrLabel}
                />
                <Field
                  variant="button"
                  icon={FileText}
                  labelButton={locale.PickParticipantFromFile}
                  height="2.4rem"
                  themeClasses={themeClasses}
                  onClick={() => fileInputRef.current?.click()}
                />
              </>
            )}

            {isEdit && (
              <>
                <div className="flex items-center justify-center gap-2 pt-1">
                  <button
                    type="button"
                    role="checkbox"
                    aria-checked={Boolean(form.awardWinStreakBonus)}
                    onClick={() =>
                      update({
                        awardWinStreakBonus: !form.awardWinStreakBonus,
                      })
                    }
                    className={`flex items-center gap-2 rounded-xl border px-3 py-2 text-[10px] font-black uppercase italic transition-colors ${themeClasses.field}`}
                  >
                    <span
                      className={`flex h-5 w-5 shrink-0 items-center justify-center rounded border transition-colors ${
                        form.awardWinStreakBonus
                          ? "border-green-500/50 bg-green-500/20 text-green-500"
                          : "border-slate-500/40 bg-slate-500/10 text-transparent"
                      }`}
                    >
                      <Check size={13} />
                    </span>
                    <span>{locale.LobbyAwardWinStreakBonusLabel}</span>
                  </button>
                  <HelpHint
                    hint={locale.LobbyAwardWinStreakBonusHint}
                    themeClasses={themeClasses}
                  />
                </div>

                <div className="flex flex-wrap items-center justify-center gap-2">
                  <span
                    className={`text-[10px] font-black uppercase italic ${themeClasses.label}`}
                  >
                    {locale.LobbyBonusRoundsLabel}
                  </span>
                  <CompactStepper
                    value={form.bonusRounds}
                    min={0}
                    max={100}
                    onChange={(value) => update({ bonusRounds: value })}
                    resetValue={0}
                    resetLabel={locale.ScaleReset}
                    editable
                    themeClasses={themeClasses}
                  />
                  <HelpHint
                    hint={locale.LobbyBonusRoundsHint}
                    themeClasses={themeClasses}
                  />
                </div>
              </>
            )}
          </div>
        )}

        {isTrial && (
          <div className="space-y-3">
            <div className="space-y-2">
              <div className="flex flex-wrap items-end justify-center gap-3">
                <div className="w-28 shrink-0">
                  <Field
                    icon={Users}
                    label={
                      <>
                        {locale.TeamTagPlaceholder}
                        <HelpHint
                          hint={locale.TeamTagHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    value={form.teamTag1}
                    onChange={(value) => update({ teamTag1: value })}
                    placeholder={locale.TeamTagPlaceholder}
                    themeClasses={themeClasses}
                  />
                </div>
                <div className="w-64 shrink-0">
                  <Field
                    icon={User}
                    label={
                      <>
                        {locale.Participant}
                        <HelpHint
                          hint={locale.ParticipantNameHint}
                          themeClasses={themeClasses}
                        />
                      </>
                    }
                    value={form.participantName1}
                    onChange={(value) => update({ participantName1: value })}
                    placeholder={locale.ParticipantPlaceholder}
                    themeClasses={themeClasses}
                  />
                </div>
              </div>

              <ParticipantOrDivider label={locale.PickParticipantOrLabel} />

              <Field
                variant="button"
                icon={UserSearch}
                labelButton={locale.PickParticipantButton}
                height="2.4rem"
                themeClasses={themeClasses}
                onClick={() => setPickerTarget(1)}
              />

              {!isEdit && (
                <>
                  <ParticipantOrDivider
                    label={locale.PickParticipantOrLabel}
                  />
                  <Field
                    variant="button"
                    icon={FileText}
                    labelButton={locale.PickParticipantFromFile}
                    height="2.4rem"
                    themeClasses={themeClasses}
                    onClick={() => fileInputRef.current?.click()}
                  />
                </>
              )}
            </div>

            <div className="flex flex-wrap items-end justify-center gap-3">
              <div className="flex flex-col items-center gap-1.5">
                <label
                  className={`block text-center text-xs font-black uppercase italic px-1 ${themeClasses.label}`}
                >
                  {locale.TrialFlagsLabel}
                </label>
                <div className="flex items-center justify-center gap-2">
                  {Array.from({ length: trialSlotCount }, (_, index) => {
                    const state = form.trialFlags[index];
                    const value = Number(state) || 0;
                    const colorClass =
                      value === 1
                        ? "border-green-500/30 bg-green-500/10 text-green-500 hover:bg-green-500/20"
                        : value === -1
                          ? "border-red-500/30 bg-red-500/10 text-red-500 hover:bg-red-500/20"
                          : "border-slate-500/30 bg-slate-500/10 text-slate-400 hover:bg-slate-500/20";

                    return (
                      <button
                        key={index}
                        type="button"
                        onClick={() => toggleTrialFlag(index)}
                        className={`flex h-9 w-9 items-center justify-center rounded-xl border transition-colors ${colorClass}`}
                      >
                        {value === 1 ? (
                          <Check size={16} />
                        ) : value === -1 ? (
                          <X size={16} />
                        ) : (
                          <Minus size={16} />
                        )}
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>
          </div>
        )}

        <div className={isTrial || isMatchmaking ? "hidden" : "space-y-3"}>
          <div className="flex items-start justify-center gap-3 flex-wrap">
            {mode === "offline" && (
              <div className="w-44 flex-shrink-0">
                <Field
                  label={
                    <>
                      {locale.TableIDLabel}
                      <HelpHint
                        hint={locale.TableIDHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.tableId}
                  onChange={(value) => update({ tableId: value })}
                  placeholder={locale.TableIDPlaceholder}
                  themeClasses={themeClasses}
                  icon={Monitor}
                />
              </div>
            )}
            {!isDuels && !isTrial && !isMatchmaking && (
              <div className="w-44 flex-shrink-0">
                <Field
                  label={
                    <>
                      {locale.MatchIDLabel}
                      <HelpHint
                        hint={locale.MatchIDHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.matchId}
                  onChange={(value) => update({ matchId: value })}
                  placeholder={locale.MatchIDPlaceholder}
                  themeClasses={themeClasses}
                  icon={Key}
                />
              </div>
            )}
          <div className="w-80 flex-shrink-0 space-y-1.5">
            <label
              className={`text-xs font-black uppercase italic px-1 ${themeClasses.label}`}
            >
              {locale.TimeAndFormatLabel}
            </label>

            <div className="flex items-center gap-2">
              <div className="flex-1 min-w-0">
                <Field
                  value={timeValue}
                  onChange={setTimeValue}
                  placeholder={
                    timeFormat === "12h"
                      ? locale.StartAt12Placeholder
                      : locale.StartAt24Placeholder
                  }
                  themeClasses={themeClasses}
                  icon={Clock}
                />
              </div>

              <div className="flex items-center gap-1 bg-black/20 rounded-lg p-0.5 shrink-0">
                <button
                  type="button"
                  onClick={() => handleTimeFormatChange("24h")}
                  className={segmentClass(timeFormat === "24h")}
                >
                  {locale.TimeFormat24}
                </button>
                {["AM", "PM"].map((period) => (
                  <button
                    key={period}
                    type="button"
                    onClick={() => handlePeriodChange(period)}
                    className={segmentClass(
                      timeFormat === "12h" && meridiem === period,
                    )}
                  >
                    {period}
                  </button>
                ))}
              </div>
            </div>
          </div>

          <div className="w-40 flex-shrink-0">
            <Field
              variant="combobox"
              label={
                <>
                  {locale.MatchFormat}
                  <HelpHint
                    hint={locale.MatchFormatHint}
                    themeClasses={themeClasses}
                  />
                </>
              }
              value={form.format}
              onChange={(value) => update({ format: value })}
              items={formatOptions}
              placeholder={locale.MatchFormatPlaceholder}
              themeClasses={themeClasses}
            />
          </div>
        </div>

        <div className="flex items-start gap-3">
          <div className="flex-1 min-w-0 space-y-2">
            <div className="flex items-end gap-2">
              <div className="w-24 flex-shrink-0">
                <Field
                  icon={Users}
                  label={
                    <>
                      {locale.TeamTag1Label}
                      <HelpHint
                        hint={locale.TeamTagHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.teamTag1}
                  onChange={(value) => update({ teamTag1: value })}
                  placeholder={locale.TeamTagPlaceholder}
                  themeClasses={themeClasses}
                />
              </div>
              <div className="flex-1 min-w-0">
                <Field
                  icon={User}
                  label={
                    <>
                      {locale.ParticipantName1Label}
                      <HelpHint
                        hint={locale.ParticipantNameHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.participantName1}
                  onChange={(value) => update({ participantName1: value })}
                  placeholder={locale.ParticipantPlaceholder}
                  themeClasses={themeClasses}
                />
              </div>
          <div className="w-24 flex-shrink-0">
            <ResultStepper
              label={locale.Result1Label}
              value={form.result1}
              onChange={(value) => update({ result1: value })}
              dqLabel={locale.DQ}
              themeClasses={themeClasses}
              disabled={incompleteMatchResultsDisabled}
            />
          </div>
            </div>

            <ParticipantOrDivider label={locale.PickParticipantOrLabel} />

            <Field
              variant="button"
              icon={UserSearch}
              labelButton={locale.PickParticipantButton}
              height="2.4rem"
              themeClasses={themeClasses}
              onClick={() => setPickerTarget(1)}
            />
          </div>

          {isEdit && !isTrial && !isMatchmaking && (
            <div className="flex shrink-0 items-center self-stretch pt-6">
              <button
                type="button"
                onClick={handleSwapSides}
                title={locale.SwapSidesTitle}
                aria-label={locale.SwapSidesTitle}
                className={`flex h-9 w-9 items-center justify-center rounded-xl border transition-colors ${themeClasses.field}`}
              >
                <ArrowLeftRight size={16} className="text-blue-500" />
              </button>
            </div>
          )}

          <div className="flex-1 min-w-0 space-y-2">
            <div className="flex items-end gap-2">
              <div className="w-24 flex-shrink-0">
                <ResultStepper
                  label={locale.Result2Label}
                  value={form.result2}
                  onChange={(value) => update({ result2: value })}
                  dqLabel={locale.DQ}
                  themeClasses={themeClasses}
                  disabled={incompleteMatchResultsDisabled}
                />
              </div>
              <div className="flex-1 min-w-0">
                <Field
                  icon={User}
                  label={
                    <>
                      {locale.ParticipantName2Label}
                      <HelpHint
                        hint={locale.ParticipantNameHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.participantName2}
                  onChange={(value) => update({ participantName2: value })}
                  placeholder={locale.ParticipantPlaceholder}
                  themeClasses={themeClasses}
                />
              </div>
              <div className="w-24 flex-shrink-0">
                <Field
                  icon={Users}
                  label={
                    <>
                      {locale.TeamTag2Label}
                      <HelpHint
                        hint={locale.TeamTagHint}
                        themeClasses={themeClasses}
                      />
                    </>
                  }
                  value={form.teamTag2}
                  onChange={(value) => update({ teamTag2: value })}
                  placeholder={locale.TeamTagPlaceholder}
                  themeClasses={themeClasses}
                />
              </div>
            </div>

            <ParticipantOrDivider label={locale.PickParticipantOrLabel} />

            <Field
              variant="button"
              icon={UserSearch}
              labelButton={locale.PickParticipantButton}
              height="2.4rem"
              themeClasses={themeClasses}
              onClick={() => setPickerTarget(2)}
            />
          </div>
        </div>
        </div>

        {error && (
          <div className="px-1 text-[11px] font-bold text-red-500">{error}</div>
        )}
      </div>
    </Modal>
      <ElectronicQueueParticipantPickerModal
        isOpen={isOpen && pickerTarget !== null}
        onClose={() => setPickerTarget(null)}
        onSelect={handleParticipantPicked}
        locale={locale}
        themeClasses={themeClasses}
      />
    </>
  );
};

export default ElectronicQueueEntryModal;
