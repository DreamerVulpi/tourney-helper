import React from "react";
import { Check, FolderOpen } from "lucide-react";

import { Modal } from "./Modal.jsx";

const ResultsExportModal = ({
  isOpen,
  onClose,
  onOpenFolder,
  filePath,
  locale,
  themeClasses,
}) => {
  if (!isOpen) return null;

  const message = String(locale.ResultsExportMessage || "%v").replace(
    "%v",
    filePath || "",
  );

  const footer = (
    <div className="flex items-center gap-3">
      <button
        type="button"
        onClick={onClose}
        className="flex flex-1 items-center justify-center gap-2 h-12 rounded-xl border border-white/10 text-[11px] font-black uppercase italic tracking-wider hover:bg-white/5"
      >
        <Check size={16} />
        {locale.OkButtonLabel}
      </button>
      <button
        type="button"
        onClick={onOpenFolder}
        className="flex flex-1 items-center justify-center gap-2 h-12 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-[11px] font-black uppercase italic tracking-wider"
      >
        <FolderOpen size={16} />
        {locale.OpenResultsFolder}
      </button>
    </div>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={locale.ResultsExportTitle}
      icon={FolderOpen}
      iconColor="green"
      themeClasses={themeClasses}
      footer={footer}
      width="max-w-2xl"
    >
      <div className="p-6">
        <div
          className={`flex flex-col items-center gap-3 rounded-xl border p-5 text-center ${themeClasses.validationSuccess || "bg-green-500/10 border-green-500/20 text-green-700 dark:text-green-400"}`}
        >
          <FolderOpen size={32} className="text-green-500" />
          <p className="text-[11px] font-semibold leading-relaxed whitespace-pre-line break-all">
            {message}
          </p>
        </div>
      </div>
    </Modal>
  );
};

export default ResultsExportModal;
