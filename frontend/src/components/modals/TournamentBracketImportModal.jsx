import React, { useEffect, useState } from "react";
import { Link2, Loader2 } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { Field } from "../ui/Field.jsx";
import { StatusMessage } from "../ui/StatusMessage.jsx";
import PlatformChip from "../ui/PlatformChip.jsx";
import { UrlValidationMessage } from "../../hooks/App/useValidationUrl.jsx";
import { useAppStore } from "../../store/useAppStore";
import { ValidateTournamentURL } from "../../../wailsjs/go/application/App.js";

const TournamentBracketImportModal = ({
  isOpen,
  onClose,
  onSubmit,
  onError,
  platformId,
  locale,
  themeClasses,
}) => {
  const [url, setUrl] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [warning, setWarning] = useState("");
  const [urlValidation, setUrlValidation] = useState({
    valid: null,
    platform: "",
  });
  const theme = useAppStore((state) => state.theme);
  const isChallonge = String(platformId ?? "").toLowerCase() === "challonge";

  useEffect(() => {
    if (!isOpen) return;
    setUrl("");
    setLoading(false);
    setError("");
    setWarning("");
    setUrlValidation({ valid: null, platform: "" });
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;
    const value = url.trim();
    if (!value) {
      setUrlValidation({ valid: null, platform: "" });
      return;
    }

    let cancelled = false;
    const timer = setTimeout(async () => {
      try {
        const result = await ValidateTournamentURL(value);
        if (cancelled) return;
        setUrlValidation({
          valid: result?.valid === true,
          platform: String(result?.platform ?? ""),
        });
      } catch {
        if (!cancelled) setUrlValidation({ valid: false, platform: "unknown" });
      }
    }, 350);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [isOpen, url]);

  const expectedPlatform = String(platformId ?? "").toLowerCase();
  const detectedPlatform = String(urlValidation.platform ?? "").toLowerCase();
  const platformMismatch =
    urlValidation.valid === true &&
    Boolean(expectedPlatform) &&
    Boolean(detectedPlatform) &&
    detectedPlatform !== expectedPlatform;
  const urlReady =
    Boolean(url.trim()) && urlValidation.valid === true && !platformMismatch;

  const handleSubmit = async () => {
    if (loading || !urlReady) return;
    const value = url.trim();

    setError("");
    setWarning("");
    setLoading(true);
    try {
      const result = await onSubmit?.(value);
      if (result?.warning) {
        setWarning(result.warning);
        return;
      }
      onClose?.();
    } catch (err) {
      onError?.(String(err?.message ?? err));
    } finally {
      setLoading(false);
    }
  };

  const footer = (
    <button
      type="button"
      onClick={handleSubmit}
      disabled={loading || !urlReady}
      className="flex h-14 w-full items-center justify-center gap-2 rounded-2xl bg-blue-600 text-[12px] font-black uppercase italic tracking-wider text-white transition-colors hover:bg-blue-500 disabled:cursor-not-allowed disabled:opacity-50"
    >
      {loading ? (
        <Loader2 size={16} className="animate-spin" />
      ) : (
        <Link2 size={16} />
      )}
      {loading ? locale.ImportBracketLoading : locale.ImportBracketSubmit}
    </button>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={loading ? undefined : onClose}
      title={locale.ImportBracketTitle}
      icon={Link2}
      iconColor="blue"
      themeClasses={themeClasses}
      width="max-w-2xl"
      footer={footer}
    >
      <div className="space-y-4 p-6">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center justify-center gap-2 px-1 text-center">
            <span className="text-xs font-black uppercase italic tracking-wide opacity-70">
              {locale.ImportBracketUrlLabel}
            </span>
            <PlatformChip platform={platformId || "startgg"} />
          </div>

          <Field
            icon={Link2}
            value={url}
            onChange={(value) => {
              setUrl(value);
              if (error) setError("");
              if (warning) setWarning("");
            }}
            placeholder=""
            themeClasses={themeClasses}
          />

          {urlValidation.valid !== null && (
            platformMismatch ? (
              <StatusMessage
                variant="warning"
                text={locale.PlatformMismatchMessage}
                theme={theme}
                compact
              />
            ) : (
              <UrlValidationMessage
                validation={urlValidation}
                theme={theme}
                locale={locale.ValidationUrlBracket}
              />
            )
          )}

          {isChallonge && (
            <p className="text-center text-[10px] font-bold leading-relaxed opacity-60">
              {locale.ImportBracketChallongeNote}
            </p>
          )}
        </div>

        {warning && (
          <div className="rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-[11px] font-bold text-amber-500">
            {warning}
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

export default TournamentBracketImportModal;
