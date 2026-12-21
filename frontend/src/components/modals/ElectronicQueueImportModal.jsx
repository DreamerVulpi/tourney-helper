import React, { useEffect, useRef, useState } from "react";
import { Download, FilePlus2, FileUp, Loader2, Lock, Plus } from "lucide-react";

import { Modal } from "./Modal.jsx";
import PlatformChip from "../ui/PlatformChip.jsx";

const formatMessage = (template, value) =>
  String(template ?? "").replace("%v", value);

const readParticipant = (source) => ({
  tag: String(source?.tag ?? source?.teamTag ?? "").trim(),
  name: String(source?.nickname ?? source?.name ?? "").trim(),
});

const parseMatches = (text, locale) => {
  let parsed;
  try {
    parsed = JSON.parse(text);
  } catch (err) {
    throw new Error(
      formatMessage(locale.ImportQueueInvalidJSON, err?.message ?? err),
    );
  }

  const list = Array.isArray(parsed)
    ? parsed
    : Array.isArray(parsed?.matches)
      ? parsed.matches
      : null;

  if (!list || list.length === 0) {
    throw new Error(locale.ImportQueueEmpty);
  }

  return list.map((item, index) => {
    const number = index + 1;
    if (!item || typeof item !== "object") {
      throw new Error(formatMessage(locale.ImportQueueInvalidItem, number));
    }

    const matchId = String(item.matchId ?? "").trim();
    if (!matchId) {
      throw new Error(
        formatMessage(locale.ImportQueueMissingMatchId, number),
      );
    }

    const first = readParticipant(item.p1);
    const second = readParticipant(item.p2);
    if (!first.tag && !first.name && !second.tag && !second.name) {
      throw new Error(
        formatMessage(locale.ImportQueueNoParticipants, number),
      );
    }

    return {
      tableId: String(item.tableId ?? "").trim(),
      matchId,
      startAt: String(item.startAt ?? "").trim(),
      format: String(item.format ?? "").trim() || "FT2",
      teamTag1: first.tag,
      participantName1: first.name,
      teamTag2: second.tag,
      participantName2: second.name,
      status: "waiting",
      result1: "0",
      result2: "0",
      broadcast: false,
      trialFlags: Array(5).fill(0),
    };
  });
};

const ElectronicQueueImportModal = ({
  isOpen,
  onClose,
  onImport,
  onPlatformImport,
  onExportTemplate,
  platformId = "",
  platformSelected = false,
  locale,
  themeClasses,
}) => {
  const [error, setError] = useState("");
  const [fileName, setFileName] = useState("");
  const [loading, setLoading] = useState(false);
  const [exportingTemplate, setExportingTemplate] = useState(false);
  const inputRef = useRef(null);

  useEffect(() => {
    if (!isOpen) return;
    setError("");
    setFileName("");
    setLoading(false);
    setExportingTemplate(false);
    if (inputRef.current) inputRef.current.value = "";
  }, [isOpen]);

  const handleFile = async (event) => {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file) return;

    setError("");
    setFileName(file.name);
    setLoading(true);
    try {
      const text = await file.text();
      const entries = parseMatches(text, locale);
      await onImport?.(entries);
      onClose?.();
    } catch (err) {
      setError(
        formatMessage(locale.ImportQueueError, err?.message ?? err),
      );
    } finally {
      setLoading(false);
    }
  };

  const downloadTemplate = async () => {
    if (loading || exportingTemplate) return;
    setError("");
    setExportingTemplate(true);
    try {
      await onExportTemplate?.();
    } catch (err) {
      setError(
        formatMessage(locale.ImportQueueTemplateError, err?.message ?? err),
      );
    } finally {
      setExportingTemplate(false);
    }
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={loading ? undefined : onClose}
      title={locale.ImportQueueTitle}
      icon={FilePlus2}
      iconColor="blue"
      themeClasses={themeClasses}
      width="max-w-2xl"
    >
      <div className="space-y-3 p-6">
        <p className="text-center text-[11px] font-bold leading-relaxed opacity-70">
          {locale.ImportQueueDescription}
        </p>

        <input
          ref={inputRef}
          type="file"
          accept=".json,application/json"
          className="hidden"
          onChange={handleFile}
        />

        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <div className="flex min-w-0 flex-1 items-center gap-2">
            <button
              type="button"
              disabled={loading}
              onClick={() => inputRef.current?.click()}
              className={`flex h-11 min-w-0 flex-1 items-center justify-center gap-2 whitespace-nowrap rounded-xl border px-2 text-[10px] font-black uppercase italic transition-colors disabled:opacity-50 ${themeClasses.field}`}
            >
              <FileUp size={15} />
              {loading ? locale.ImportQueueImporting : locale.ImportQueueFileButton}
            </button>

            <button
              type="button"
              onClick={downloadTemplate}
              disabled={loading || exportingTemplate}
              title={locale.ImportQueueTemplate}
              aria-label={locale.ImportQueueTemplate}
              className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border transition-colors disabled:opacity-50 ${themeClasses.field}`}
            >
              {exportingTemplate ? (
                <Loader2 size={16} className="animate-spin" />
              ) : (
                <Download size={16} />
              )}
            </button>
          </div>

          <div
            className="relative min-w-0 flex-1"
            title={
              platformSelected
                ? undefined
                : locale.ImportQueueNoPlatformHint
            }
          >
            <button
              type="button"
              disabled={!platformSelected}
              onClick={() => onPlatformImport?.()}
              className={`flex h-11 w-full items-center justify-center gap-2 whitespace-nowrap rounded-xl border px-2 text-[10px] font-black uppercase italic transition-colors ${
                platformSelected
                  ? `${themeClasses.field} hover:border-blue-500/40 hover:bg-blue-500/5`
                  : `${themeClasses.field} cursor-not-allowed opacity-50`
              }`}
            >
              <Plus size={15} className="shrink-0" />
              <span className="min-w-0 whitespace-nowrap leading-tight">
                {locale.ImportQueueManualButton}
              </span>
              <PlatformChip platform={platformId || "startgg"} />
            </button>
            {!platformSelected && (
              <span className="pointer-events-none absolute inset-0 z-10 flex items-center justify-center rounded-xl bg-slate-950/35">
                <Lock size={18} className="text-amber-500" />
              </span>
            )}
          </div>
        </div>

        {fileName && (
          <div className="truncate text-[10px] font-bold opacity-60">
            {fileName}
          </div>
        )}

        {error && (
          <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2 text-[11px] font-bold text-red-500">
            {error}
          </div>
        )}
      </div>
    </Modal>
  );
};

export default ElectronicQueueImportModal;
