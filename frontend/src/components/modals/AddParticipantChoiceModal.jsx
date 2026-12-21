import React from "react";
import { FileUp, Lock, Plus, UserPlus } from "lucide-react";

import { Modal } from "./Modal.jsx";

const ChoiceButton = ({
  icon: Icon,
  label,
  onClick,
  themeClasses,
  accent,
  disabled = false,
  hint = "",
}) => (
  <div className="relative w-full" title={disabled ? hint : undefined}>
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className={`relative flex w-full flex-col items-center justify-center gap-2 overflow-hidden rounded-xl border p-4 text-center transition-colors ${themeClasses.field} ${
        disabled
          ? "cursor-not-allowed opacity-50"
          : "hover:border-blue-500/40 hover:bg-blue-500/5"
      }`}
    >
      <span
        className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-lg border ${accent}`}
      >
        <Icon size={20} />
      </span>
      <span className="min-w-0 text-xs font-black uppercase italic tracking-wider">
        {label}
      </span>

      {disabled && (
        <span className="pointer-events-none absolute inset-0 z-10 flex items-center justify-center bg-slate-950/35">
          <Lock size={18} className="text-amber-500" />
        </span>
      )}

    </button>

  </div>
);

const AddParticipantChoiceModal = ({
  isOpen,
  onClose,
  onManual,
  onImport,
  title,
  manualLabel,
  importLabel,
  importDisabled = false,
  importDisabledHint = "",
  themeClasses,
}) => {
  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={title}
      icon={Plus}
      iconColor="blue"
      themeClasses={themeClasses}
      width="max-w-md"
    >
      <div className="grid grid-cols-2 gap-3 p-6">
        <ChoiceButton
          icon={UserPlus}
          label={manualLabel}
          onClick={onManual}
          themeClasses={themeClasses}
          accent="border-blue-500/30 bg-blue-500/10 text-blue-500"
        />
        <ChoiceButton
          icon={FileUp}
          label={importLabel}
          onClick={onImport}
          themeClasses={themeClasses}
          accent="border-emerald-500/30 bg-emerald-500/10 text-emerald-500"
          disabled={importDisabled}
          hint={importDisabledHint}
        />
      </div>
    </Modal>
  );
};

export default AddParticipantChoiceModal;
