import React, { useEffect, useState } from "react";
import { Plus, Save, Trophy } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { Field } from "../ui/Field.jsx";

const emptyDefinition = {
  name: "",
  description: "",
  points: 1,
};

const ElectronicQueueTrialDefinitionModal = ({
  isOpen,
  onClose,
  onSave,
  definition,
  loading = false,
  locale,
  themeClasses,
}) => {
  const isEdit = !!definition?.id;
  const [form, setForm] = useState(emptyDefinition);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!isOpen) return;
    setForm({
      name: definition?.name ?? "",
      description: definition?.description ?? "",
      points:
        definition?.points !== undefined
          ? Number(definition.points) || 0
          : 1,
    });
    setError(null);
  }, [isOpen, definition]);

  if (!isOpen) return null;

  const update = (patch) => {
    setForm((prev) => ({ ...prev, ...patch }));
    if (error) setError(null);
  };

  const handleSave = () => {
    if (!String(form.name ?? "").trim()) {
      setError(locale.TrialDefinitionNameLabel);
      return;
    }
    onSave({
      ...(definition?.id ? { id: definition.id } : {}),
      name: String(form.name ?? "").trim(),
      description: String(form.description ?? "").trim(),
      points: Math.max(0, Number(form.points) || 0),
    });
  };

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
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={
        isEdit ? locale.TrialDefinitionEditTitle : locale.TrialDefinitionAddTitle
      }
      icon={isEdit ? Save : Plus}
      iconColor="blue"
      themeClasses={themeClasses}
      footer={footer}
      width="max-w-xl"
    >
      <div className="p-6 space-y-3">
        <Field
          label={locale.TrialDefinitionNameLabel}
          value={form.name}
          onChange={(value) => update({ name: value })}
          themeClasses={themeClasses}
        />
        <Field
          variant="textarea"
          label={locale.TrialDefinitionDescriptionLabel}
          value={form.description}
          onChange={(value) => update({ description: value })}
          themeClasses={themeClasses}
          height="5rem"
        />
        <div className="w-48">
          <Field
            icon={Trophy}
            isNumber
            label={locale.TrialDefinitionPointsLabel}
            value={String(form.points)}
            onChange={(value) => update({ points: value })}
            themeClasses={themeClasses}
          />
        </div>
        {error && (
          <div className="px-1 text-[11px] font-bold text-red-500">
            {error}
          </div>
        )}
      </div>
    </Modal>
  );
};

export default ElectronicQueueTrialDefinitionModal;
