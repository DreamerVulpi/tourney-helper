import React, { useEffect, useMemo, useState } from "react";
import { Crop, ImagePlus, Minus, Pencil, Plus, Trash2, Users, X } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { Field } from "../ui/Field.jsx";
import AddLogoModal from "./AddLogoModal.jsx";
import ConfirmModal from "./ConfirmModal.jsx";
import PromptModal from "./PromptModal.jsx";
import ImageCropModal from "./ImageCropModal.jsx";
import {
  DeleteLogo,
  GetLogoCropSource,
  RenameLogo,
  SaveLogoImage,
} from "../../../wailsjs/go/application/App.js";

const stripLogoExtension = (name) =>
  name ? String(name).replace(/\.[^.]+$/, "") : "";

const emptyForm = {
  name: "",
  tag: "",
  path_logo: "",
  rating: 0,
  temp: 0,
};

const TeamModal = ({
  isOpen,
  onClose,
  onSave,
  team,
  locale,
  logoLocale,
  logoOptions = [],
  reloadLogos,
  themeClasses,
  theme = "dark",
  loading = false,
}) => {
  const [form, setForm] = useState(emptyForm);
  const [addLogoOpen, setAddLogoOpen] = useState(false);
  const [logoDelete, setLogoDelete] = useState({ open: false, name: null });
  const [logoRename, setLogoRename] = useState({ open: false, name: null });
  const [logoEdit, setLogoEdit] = useState({
    open: false,
    name: null,
    dataUrl: "",
  });
  const [logoPending, setLogoPending] = useState(false);
  const [logoError, setLogoError] = useState("");

  useEffect(() => {
    if (!isOpen) return;
    setForm({
      name: team?.name ?? "",
      tag: team?.tag ?? "",
      path_logo: team?.path_logo ?? "",
      rating: Math.max(0, Number(team?.rating) || 0),
      temp: Number(team?.temp) || 0,
    });
    setAddLogoOpen(false);
    setLogoDelete({ open: false, name: null });
    setLogoRename({ open: false, name: null });
    setLogoEdit({ open: false, name: null, dataUrl: "" });
    setLogoPending(false);
    setLogoError("");
  }, [isOpen, team]);

  const selectedLogo = useMemo(
    () => logoOptions.find((logo) => logo.value === form.path_logo),
    [logoOptions, form.path_logo],
  );
  const logoPreview =
    selectedLogo?.dataUrl ||
    (/^(https?:|data:|blob:)/i.test(form.path_logo) ? form.path_logo : "");

  if (!isOpen) return null;

  const setRating = (value) => {
    const digits = String(value ?? "").replace(/[^0-9]/g, "");
    setForm((prev) => ({
      ...prev,
      rating: digits ? Number.parseInt(digits, 10) : 0,
    }));
  };

  const shiftRating = (delta) => {
    setForm((prev) => ({
      ...prev,
      rating: Math.max(0, Number(prev.rating || 0) + delta),
    }));
  };

  const handleLogoAdded = async (info) => {
    await reloadLogos?.();
    if (info?.name) {
      setForm((prev) => ({ ...prev, path_logo: info.name }));
    }
    setAddLogoOpen(false);
  };

  const handleDeleteLogo = async () => {
    const name = logoDelete.name;
    if (!name) return;

    setLogoPending(true);
    try {
      await DeleteLogo(name);
      if (form.path_logo === name) {
        setForm((prev) => ({ ...prev, path_logo: "" }));
      }
      await reloadLogos?.();
      setLogoDelete({ open: false, name: null });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
    } finally {
      setLogoPending(false);
    }
  };

  const handleRenameLogo = async (oldName, newName) => {
    if (!oldName || !newName?.trim()) return;

    setLogoPending(true);
    try {
      const info = await RenameLogo(oldName, newName.trim());
      if (form.path_logo === oldName) {
        setForm((prev) => ({ ...prev, path_logo: info.name }));
      }
      await reloadLogos?.();
      setLogoRename({ open: false, name: null });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
    } finally {
      setLogoPending(false);
    }
  };

  const openLogoEditor = async (item) => {
    if (!item?.value) return;
    try {
      const dataUrl = await GetLogoCropSource(item.value);
      setLogoEdit({
        open: true,
        name: item.value,
        dataUrl: dataUrl || item.dataUrl || "",
      });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
      setLogoEdit({
        open: true,
        name: item.value,
        dataUrl: item.dataUrl || "",
      });
    }
  };

  const handleLogoEditApply = async (dataUrl) => {
    const oldName = logoEdit.name;
    if (!oldName) return;

    setLogoPending(true);
    try {
      const info = await SaveLogoImage(dataUrl, oldName);
      if (form.path_logo === oldName) {
        setForm((prev) => ({ ...prev, path_logo: info.name }));
      }
      if (info.name !== oldName) {
        try {
          await DeleteLogo(oldName);
        } catch (err) {
          console.warn("[team logo edit] failed to delete old file:", err);
        }
      }
      await reloadLogos?.();
      setLogoEdit({ open: false, name: null, dataUrl: "" });
    } catch (err) {
      setLogoError(String(err?.message ?? err));
    } finally {
      setLogoPending(false);
    }
  };

  const footer = (
    <button
      type="button"
      onClick={() => onSave?.(form)}
      disabled={loading || !form.name.trim()}
      className={`flex h-[52px] w-full items-center justify-center gap-3 rounded-xl font-black uppercase italic tracking-wider text-white transition-colors bg-blue-600 hover:bg-blue-500 ${
        loading || !form.name.trim()
          ? "opacity-50 cursor-not-allowed"
          : ""
      }`}
    >
      <Users size={18} />
      {locale.TeamSaveButton}
    </button>
  );

  return (
    <>
      <Modal
        isOpen={isOpen}
        onClose={onClose}
        title={team?.id ? locale.TeamModalEditTitle : locale.TeamModalAddTitle}
        icon={Users}
        iconColor="blue"
        themeClasses={themeClasses}
        footer={footer}
      >
        <div className="space-y-4 p-6">
          <div className="flex flex-wrap items-end gap-2">
            <div className="min-w-0 flex-1">
              <Field
                label={locale.TeamNameLabel}
                labelClassName="text-[9px]"
                value={form.name}
                onChange={(value) =>
                  setForm((prev) => ({ ...prev, name: value }))
                }
                placeholder={locale.TeamNameLabel}
                themeClasses={themeClasses}
              />
            </div>
            <div className="w-24 shrink-0">
              <Field
                label={locale.TeamTagLabel}
                labelClassName="text-[9px]"
                value={form.tag}
                onChange={(value) =>
                  setForm((prev) => ({ ...prev, tag: value }))
                }
                placeholder={locale.TeamTagLabel}
                themeClasses={themeClasses}
              />
            </div>
            <div className="shrink-0">
              <span className={`px-1 text-[9px] font-black uppercase italic ${themeClasses.label}`}>
                {locale.TeamRatingLabel}
              </span>
              <div className="mt-1 flex items-center gap-1">
                <button
                  type="button"
                  onClick={() => shiftRating(-10)}
                  aria-label="-"
                  title="-"
                  className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-red-500/20 bg-red-600/10 text-red-500 transition-colors hover:bg-red-500/20"
                >
                  <Minus size={12} />
                </button>
                <input
                  type="text"
                  inputMode="numeric"
                  value={String(form.rating)}
                  onChange={(event) => setRating(event.target.value)}
                  className={`w-11 min-w-0 rounded-lg border px-2 py-1 text-center text-sm font-black italic tabular-nums outline-none focus:border-blue-500/50 ${themeClasses.field}`}
                />
                <button
                  type="button"
                  onClick={() => shiftRating(10)}
                  aria-label="+"
                  title="+"
                  className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-green-600/20 bg-green-600/10 text-green-500 transition-colors hover:bg-green-600/20"
                >
                  <Plus size={12} />
                </button>
              </div>
            </div>
          </div>

          <div className="flex gap-3">
            <div
              className={`flex h-20 w-20 shrink-0 items-center justify-center overflow-hidden rounded-xl border ${themeClasses.field}`}
            >
              {logoPreview ? (
                <img
                  src={logoPreview}
                  alt={form.path_logo}
                  className="h-full w-full object-contain"
                />
              ) : (
                <ImagePlus size={24} className="opacity-40" />
              )}
            </div>

            <div className="min-w-0 flex-1 space-y-2">
              <div className="flex items-end gap-2">
                <div className="min-w-0 flex-1">
              <Field
                variant="multiselect"
                single
                searchable
                label={logoLocale.LogoLabel}
                value={form.path_logo ? [form.path_logo] : []}
                onChange={(values) =>
                  setForm((prev) => ({
                    ...prev,
                    path_logo: values?.[0] ?? "",
                  }))
                }
                items={logoOptions}
                locale={logoLocale}
                themeClasses={themeClasses}
                height="2rem"
                placeholder={logoLocale.LogoPlaceholder}
                maxVisible={5}
                renderItem={(item, { closeMenu } = {}) => (
                  <span className="flex min-w-0 flex-1 items-center gap-2">
                    {item.dataUrl && (
                      <img
                        src={item.dataUrl}
                        alt=""
                        className="h-6 w-6 shrink-0 rounded-sm object-contain"
                      />
                    )}
                    <span className="min-w-0 flex-1 truncate">
                      {item.label}
                    </span>
                    <span
                      role="button"
                      tabIndex={0}
                      title={logoLocale.EditImageTitle}
                      onMouseDown={(event) => event.stopPropagation()}
                      onClick={(event) => {
                        event.stopPropagation();
                        closeMenu?.();
                        openLogoEditor(item);
                      }}
                      className="shrink-0 cursor-pointer rounded p-1 hover:bg-white/10"
                    >
                      <Crop size={12} />
                    </span>
                    <span
                      role="button"
                      tabIndex={0}
                      title={logoLocale.RenameLogoTitle}
                      onMouseDown={(event) => event.stopPropagation()}
                      onClick={(event) => {
                        event.stopPropagation();
                        closeMenu?.();
                        setLogoRename({ open: true, name: item.value });
                      }}
                      className="shrink-0 cursor-pointer rounded p-1 hover:bg-white/10"
                    >
                      <Pencil size={12} />
                    </span>
                    <span
                      role="button"
                      tabIndex={0}
                      title={logoLocale.DeleteLogoTitle}
                      onMouseDown={(event) => event.stopPropagation()}
                      onClick={(event) => {
                        event.stopPropagation();
                        closeMenu?.();
                        setLogoDelete({ open: true, name: item.value });
                      }}
                      className="shrink-0 cursor-pointer rounded p-1 text-red-400 hover:bg-red-500/10"
                    >
                      <Trash2 size={12} />
                    </span>
                  </span>
                )}
              />
                </div>
                <div className="w-32 shrink-0">
                  <Field
                    variant="select"
                    label={locale.TeamTypeLabel}
                    labelClassName="text-[9px]"
                    value={String(form.temp)}
                    onChange={(value) =>
                      setForm((prev) => ({ ...prev, temp: Number(value) || 0 }))
                    }
                    items={[
                      { value: "0", label: locale.TeamTypeStandard },
                      { value: "1", label: locale.TeamTypeTemporary },
                      { value: "2", label: locale.TeamTypeSponsor },
                    ]}
                    themeClasses={themeClasses}
                    height="2rem"
                  />
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  onClick={() => setAddLogoOpen(true)}
                  className="flex items-center gap-2 rounded-lg border border-blue-500/30 bg-blue-600/10 px-3 py-1.5 text-[10px] font-black uppercase italic text-blue-500 transition-colors hover:bg-blue-600 hover:text-white"
                >
                  <ImagePlus size={13} />
                  {logoLocale.AddLogoButton}
                </button>

                {form.path_logo && (
                  <button
                    type="button"
                    onClick={() =>
                      setForm((prev) => ({ ...prev, path_logo: "" }))
                    }
                    className="flex items-center gap-2 rounded-lg border border-red-500/20 bg-red-600/10 px-3 py-1.5 text-[10px] font-black uppercase italic text-red-500 transition-colors hover:bg-red-600 hover:text-white"
                  >
                    <X size={13} />
                    {locale.TeamClearLogo}
                  </button>
                )}
              </div>
            </div>
          </div>

          {logoError && (
            <div className="text-xs font-bold text-red-500 break-words">
              {logoError}
            </div>
          )}
        </div>
      </Modal>

      <AddLogoModal
        isOpen={addLogoOpen}
        onClose={() => setAddLogoOpen(false)}
        onAdded={handleLogoAdded}
        themeClasses={themeClasses}
        locale={logoLocale}
      />

      <ConfirmModal
        isOpen={logoDelete.open}
        onClose={() => setLogoDelete({ open: false, name: null })}
        onConfirm={handleDeleteLogo}
        loading={logoPending}
        title={logoLocale.DeleteLogoModalTitle}
        message={logoLocale.DeleteLogoModalMessage.replace(
          "%v",
          logoDelete.name ?? "",
        )}
        confirmLabel={logoLocale.DeleteLogoConfirmButton}
        icon={Trash2}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <PromptModal
        isOpen={logoRename.open}
        onClose={() => setLogoRename({ open: false, name: null })}
        onConfirm={(newName) => handleRenameLogo(logoRename.name, newName)}
        loading={logoPending}
        title={logoLocale.RenameLogoModalTitle}
        label={logoLocale.FileNameLabel}
        defaultValue={stripLogoExtension(logoRename.name)}
        confirmLabel={logoLocale.SaveButton}
        validate={(value) =>
          value.trim() ? null : logoLocale.NameCannotBeEmpty
        }
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ImageCropModal
        isOpen={logoEdit.open}
        imageSrc={logoEdit.dataUrl}
        aspectRatio={1}
        outputWidth={256}
        outputHeight={256}
        title={logoLocale.EditImageTitle}
        onClose={() => setLogoEdit({ open: false, name: null, dataUrl: "" })}
        onApply={handleLogoEditApply}
        themeClasses={themeClasses}
        locale={logoLocale}
      />
    </>
  );
};

export default TeamModal;
