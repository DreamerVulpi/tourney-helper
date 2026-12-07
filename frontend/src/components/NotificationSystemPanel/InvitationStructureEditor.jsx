import React, { useState } from "react";
import {
  Eye,
  EyeOff,
  GripVertical,
  RotateCcw,
  Settings2,
  Users,
} from "lucide-react";
import {
  DEFAULT_INVITATION_STRUCTURE,
  INVITATION_FIELD_META,
  INVITATION_SECTION_META,
  cloneInvitationStructure,
} from "../../utils/NotificationSystemPanel.jsx/invitationStructure.js";

const move = (list, from, to) => {
  if (from === to || from < 0 || to < 0 || to >= list.length) return list;
  const next = [...list];
  const [item] = next.splice(from, 1);
  next.splice(to, 0, item);
  return next;
};

const DragHandle = ({ disabled, onDragStart }) => (
  <span
    draggable={!disabled}
    onDragStart={onDragStart}
    className={`p-1 rounded ${
      disabled
        ? "opacity-30 cursor-not-allowed"
        : "cursor-grab text-slate-500 hover:bg-white/10 hover:text-slate-300"
    }`}
    title=""
  >
    <GripVertical size={14} />
  </span>
);

const VisibilityButton = ({ visible, disabled, onClick }) => {
  const Icon = visible ? Eye : EyeOff;
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onClick}
      className={`p-1 rounded transition-colors ${
        disabled
          ? "opacity-30 cursor-not-allowed"
          : visible
            ? "text-green-500 hover:bg-green-500/10"
            : "text-slate-500 hover:bg-white/10"
      }`}
    >
      <Icon size={14} />
    </button>
  );
};

const FieldRow = ({
  field,
  meta,
  locale,
  disabled,
  onToggle,
  onDragStart,
  onDrop,
  onDragOver,
  isDragging,
}) => (
  <div
    onDragOver={onDragOver}
    onDrop={onDrop}
    className={`flex items-center gap-1.5 rounded-lg border px-2 py-1.5 text-[10px] font-bold transition-colors ${
      field.visible ? "border-slate-500/20" : "border-slate-700/30 opacity-50"
    } ${isDragging ? "border-blue-500 bg-blue-500/10" : "hover:bg-white/5"}`}
  >
    <DragHandle disabled={disabled} onDragStart={onDragStart} />
    <span className="min-w-0 flex-1 truncate">
      {locale[meta?.labelKey] ?? field.id}
    </span>
    <VisibilityButton
      visible={field.visible}
      disabled={disabled}
      onClick={onToggle}
    />
  </div>
);

export const InvitationStructureEditor = ({
  structure,
  onChange,
  locale,
  themeClasses,
  disabled = false,
}) => {
  const [drag, setDrag] = useState(null);

  const current = structure || DEFAULT_INVITATION_STRUCTURE;
  const sections = Array.isArray(current.sections) ? current.sections : [];

  const update = (next) => {
    if (disabled) return;
    onChange?.(next);
  };

  const toggleSection = (sectionIndex) => {
    const nextSections = sections.map((section, i) =>
      i === sectionIndex ? { ...section, visible: !section.visible } : section,
    );
    update({ ...current, sections: nextSections });
  };

  const dropSection = (toIndex) => {
    if (disabled || drag?.kind !== "section") return;
    update({ ...current, sections: move(sections, drag.index, toIndex) });
    setDrag(null);
  };

  const toggleField = (sectionIndex, variant, fieldIndex) => {
    const nextSections = sections.map((section, i) => {
      if (i !== sectionIndex) return section;
      const list = [...(section[variant] || [])];
      list[fieldIndex] = {
        ...list[fieldIndex],
        visible: !list[fieldIndex].visible,
      };
      return { ...section, [variant]: list };
    });
    update({ ...current, sections: nextSections });
  };

  const dropField = (sectionIndex, variant, toIndex) => {
    if (
      disabled ||
      drag?.kind !== "field" ||
      drag.sectionId !== sections[sectionIndex]?.id ||
      drag.variant !== variant
    ) {
      return;
    }
    const nextSections = sections.map((section, i) => {
      if (i !== sectionIndex) return section;
      return {
        ...section,
        [variant]: move(section[variant] || [], drag.index, toIndex),
      };
    });
    update({ ...current, sections: nextSections });
    setDrag(null);
  };

  return (
    <div className="flex h-full min-h-0 flex-col gap-3">
      <div className="flex-1 min-h-0 space-y-3 overflow-y-auto custom-scrollbar pr-1">
        {/* Sections */}
        {sections.map((section, sectionIndex) => {
          const sectionMeta = INVITATION_SECTION_META[section.id];
          const SectionIcon = section.id === "contact" ? Users : Settings2;

          return (
            <div
              key={section.id}
              onDragOver={(event) => event.preventDefault()}
              onDrop={() => dropSection(sectionIndex)}
              className={`rounded-xl border p-2 ${themeClasses.field} ${
                drag?.kind === "section" && drag.index === sectionIndex
                  ? "border-blue-500"
                  : ""
              }`}
            >
              <div className="mb-2 flex items-center gap-2">
                <DragHandle
                  disabled={disabled}
                  onDragStart={() =>
                    setDrag({ kind: "section", index: sectionIndex })
                  }
                />
                <SectionIcon size={14} className="shrink-0 text-blue-500" />
                <span className="min-w-0 flex-1 truncate text-[10px] font-black uppercase italic">
                  {locale[sectionMeta?.labelKey] ?? section.id}
                </span>
                <VisibilityButton
                  visible={section.visible}
                  disabled={disabled}
                  onClick={() => toggleSection(sectionIndex)}
                />
              </div>

              <div className="grid grid-cols-2 gap-2">
                {["normal", "stream"].map((variant) => (
                  <div key={variant} className="space-y-1">
                    <div className="px-1 text-[8px] font-black uppercase italic opacity-50">
                      {variant === "normal"
                        ? locale.NormalMatch
                        : locale.StreamLobby}
                    </div>
                    {(section[variant] || []).map((field, fieldIndex) => (
                      <FieldRow
                        key={field.id}
                        field={field}
                        meta={INVITATION_FIELD_META[field.id]}
                        locale={locale}
                        disabled={disabled || !section.visible}
                        isDragging={
                          drag?.kind === "field" &&
                          drag.sectionId === section.id &&
                          drag.variant === variant &&
                          drag.index === fieldIndex
                        }
                        onToggle={() =>
                          toggleField(sectionIndex, variant, fieldIndex)
                        }
                        onDragStart={() =>
                          setDrag({
                            kind: "field",
                            sectionId: section.id,
                            variant,
                            index: fieldIndex,
                          })
                        }
                        onDragOver={(event) => event.preventDefault()}
                        onDrop={() =>
                          dropField(sectionIndex, variant, fieldIndex)
                        }
                      />
                    ))}
                  </div>
                ))}
              </div>
            </div>
          );
        })}
      </div>

      <button
        type="button"
        disabled={disabled}
        onClick={() =>
          update(cloneInvitationStructure(DEFAULT_INVITATION_STRUCTURE))
        }
        className={`flex items-center justify-center gap-2 rounded-xl border px-3 py-2 text-[10px] font-black uppercase italic transition-colors ${
          disabled
            ? "opacity-40 cursor-not-allowed"
            : "border-amber-500/30 text-amber-500 hover:bg-amber-500/10"
        }`}
      >
        <RotateCcw size={14} />
        {locale.ResetStructure}
      </button>
    </div>
  );
};

export default InvitationStructureEditor;
