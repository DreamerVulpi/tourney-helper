import React, { useEffect, useState } from "react";
import { ImagePlus, Link2, FolderOpen } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { Field } from "../ui/Field.jsx";
import {
  LoadImageDataURL,
  OpenImportImage,
  SaveLogoImageWithSource,
} from "../../../wailsjs/go/application/App.js";
import ImageCropModal from "./ImageCropModal.jsx";

const AddLogoModal = ({
  isOpen,
  onClose,
  onAdded,
  themeClasses,
  locale,
}) => {
  const [url, setUrl] = useState("");
  const [filePath, setFilePath] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [crop, setCrop] = useState(null);

  useEffect(() => {
    if (!isOpen) return;
    setUrl("");
    setFilePath("");
    setLoading(false);
    setError("");
    setCrop(null);
  }, [isOpen]);

  if (!isOpen) return null;

  const handleChooseFile = async () => {
    try {
      const selected = await OpenImportImage();
      if (selected) {
        setFilePath(selected);
        setError("");
      }
    } catch (err) {
      setError(String(err?.message ?? err));
    }
  };

  const handleSubmit = async () => {
    if (loading) return;

    const trimmedURL = url.trim();
    if (!trimmedURL && !filePath) {
      setError(locale.AddLogoEmptyError);
      return;
    }

    setLoading(true);
    setError("");

    try {
      const source = trimmedURL || filePath;
      const dataUrl = await LoadImageDataURL(source);
      const name = (() => {
        if (filePath) return filePath.split(/[\/]/).pop() || "logo";
        try {
          const parsed = new URL(trimmedURL);
          return decodeURIComponent(parsed.pathname.split("/").pop() || "") || "logo";
        } catch {
          return "logo";
        }
      })();

      setCrop({ dataUrl, sourceName: name });
    } catch (err) {
      setError(String(err?.message ?? err));
    } finally {
      setLoading(false);
    }
  };

  const handleCropApply = async (dataUrl) => {
    const info = await SaveLogoImageWithSource(
      dataUrl,
      crop?.dataUrl || "",
      crop?.sourceName || "logo",
    );
    await onAdded?.(info);
    setCrop(null);
    onClose?.();
  };

  const footer = (
    <button
      type="button"
      onClick={handleSubmit}
      disabled={loading}
      className={`
        w-full flex items-center justify-center gap-3
        h-[56px] rounded-xl
        font-black uppercase italic tracking-wider text-white
        bg-blue-600 hover:bg-blue-500
        ${loading ? "opacity-50 cursor-not-allowed" : ""}
      `}
    >
      <ImagePlus size={18} />
      {loading ? locale.AddingLogo : locale.AddLogoButton}
    </button>
  );

  return (
    <>
      <Modal
        isOpen={isOpen}
      onClose={loading ? undefined : onClose}
      title={locale.AddLogoModalTitle}
      icon={ImagePlus}
      iconColor="blue"
      themeClasses={themeClasses}
      footer={footer}
    >
      <div className="p-6 space-y-4">
        <Field
          label={locale.ImageUrlLabel}
          icon={Link2}
          value={url}
          onChange={(value) => {
            setUrl(value);
            if (error) setError("");
          }}
          placeholder="https://example.com/logo.png"
          themeClasses={themeClasses}
        />

        <div className="flex items-center gap-3 text-[10px] font-black uppercase opacity-40">
          <div className="flex-1 h-px bg-current/20" />
          {locale.OrLabel}
          <div className="flex-1 h-px bg-current/20" />
        </div>

        <Field
          variant="button"
          icon={FolderOpen}
          labelButton={locale.ChooseFileButton}
          height="2.4rem"
          themeClasses={themeClasses}
          onClick={handleChooseFile}
        />

        {filePath && (
          <div className="text-[10px] font-mono opacity-60 break-all">
            {filePath}
          </div>
        )}

        {error && (
          <div className="text-xs font-bold text-red-500 break-words">
            {error}
          </div>
        )}

        <p className="text-[10px] opacity-50 leading-relaxed">
          {locale.AddLogoUrlHint}
        </p>
      </div>
      </Modal>

      <ImageCropModal
        isOpen={Boolean(crop)}
        imageSrc={crop?.dataUrl}
        aspectRatio={1}
        outputWidth={256}
        outputHeight={256}
        title={locale.CropTitle}
        onClose={() => setCrop(null)}
        onApply={handleCropApply}
        themeClasses={themeClasses}
        locale={locale}
      />
    </>
  );
};

export default AddLogoModal;
