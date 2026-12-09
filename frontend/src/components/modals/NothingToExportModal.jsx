import React from "react";
import { AlertTriangle, Check } from "lucide-react";
import { Modal } from "./Modal.jsx";
import { MessageBox } from "./MessageBox.jsx";

export default function NothingToExportModal({
  isOpen,
  onClose,
  title,
  message,
  themeClasses,
  okLabel = "OK",
}) {
  if (!isOpen) return null;

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={title}
      icon={AlertTriangle}
      iconColor="amber"
      themeClasses={themeClasses}
      footer={
        <button
          type="button"
          onClick={onClose}
          className="w-full flex items-center justify-center gap-3 h-14 rounded-xl font-black uppercase italic tracking-wider text-white bg-amber-600 hover:bg-amber-500 active:scale-[0.98] transition-all"
        >
          <Check size={18} />
          {okLabel}
        </button>
      }
    >
      <div className="p-8">
        <MessageBox
          icon={AlertTriangle}
          iconColor="text-amber-500"
          borderClass="bg-amber-500/10 border-amber-500/20"
          textClass="text-[11px] font-semibold leading-relaxed text-amber-700 dark:text-amber-300"
        >
          {message}
        </MessageBox>
      </div>
    </Modal>
  );
}
