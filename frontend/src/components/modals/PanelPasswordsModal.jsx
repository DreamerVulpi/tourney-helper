import { KeyRound } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { CopyButton } from "../ui/CopyButton.jsx";

const KIND_LABELS = (locale) => ({
  queue: locale?.PanelQueueLabel || "Queue",
  scoreboard: locale?.PanelScoreboardLabel || "Scoreboard",
  bracket: locale?.PanelBracketLabel || "Bracket",
});

export default function PanelPasswordsModal({
  isOpen,
  onClose,
  passwords = [],
  locale,
  themeClasses,
}) {
  if (!isOpen) return null;

  const labels = KIND_LABELS(locale);
  const single = passwords.length === 1;
  const title = single
    ? (locale?.PanelPasswordsTitleOne || "Widget settings panel PIN code")
    : (locale?.PanelPasswordsTitle || "Widget settings panel PIN codes");
  const description = single
    ? (locale?.PanelPasswordsDescriptionOne || "Save this PIN code. It is shown only once.")
    : (locale?.PanelPasswordsDescription || "Save these PIN codes. They are shown only once.");
  const warning = single
    ? (locale?.PanelPasswordWarningOne || "A new PIN will forget remembered devices.")
    : (locale?.PanelPasswordWarning || "New PINs will forget remembered devices.");
  const footer = (
    <button
      type="button"
      onClick={onClose}
      className="w-full h-[52px] rounded-xl bg-amber-600 text-white text-xs font-black uppercase italic tracking-wider hover:bg-amber-500 transition-colors"
    >
      {locale?.PanelPasswordDone || "Done"}
    </button>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={title}
      icon={KeyRound}
      iconColor="amber"
      footer={footer}
      themeClasses={themeClasses}
      width="max-w-lg"
      showCloseButton={false}
      closeOnOverlay={false}
    >
      <div className="p-6 space-y-3">
        <p className={`text-[11px] font-bold leading-relaxed ${themeClasses?.mutedText || "text-slate-400"}`}>
          {description}
        </p>

        {passwords.map((item) => (
          <div
            key={item.kind}
            className={`flex flex-col items-center gap-2 rounded-xl border p-4 text-center ${themeClasses?.field || ""}`}
          >
            <div className="text-[9px] font-black uppercase italic tracking-[0.12em] text-amber-500">
              {labels[item.kind] || item.kind}
            </div>
            <div
              className={`font-mono text-2xl font-black tracking-[0.35em] ${themeClasses?.logoTitle || "text-slate-100"}`}
              style={{ textIndent: "0.35em" }}
            >
              {item.pin}
            </div>
            <CopyButton
              text={item.pin}
              themeClasses={themeClasses}
              iconSize={20}
              paddingClass="p-0"
              className="h-8 w-8"
            />
          </div>
        ))}

        <p className="pt-1 text-[10px] font-black uppercase italic tracking-[0.08em] text-amber-500/80">
          {warning}
        </p>
        <p className="text-[9px] font-bold leading-relaxed text-slate-400">
          {locale?.PanelPasswordDisableHint || "Protection can be disabled in app settings → Panel security."}
        </p>
      </div>
    </Modal>
  );
}
