import React from "react";
import { Check, Paintbrush, Settings2, Trophy } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { CompactStepper } from "../ui/CompactStepper.jsx";
import { Field } from "../ui/Field.jsx";
import { HelpHint } from "../ui/HelpHint.jsx";
import { HotkeyHint } from "../ui/HotkeyHint.jsx";

const ElectronicQueueModeSettingsModal = ({
  isOpen,
  onClose,
  mode,
  locale,
  themeClasses,
  values,
  handlers,
  widgetTheme,
  themeOptions,
  onThemeChange,
  scale,
  onScaleChange,
  scaleResetValue,
}) => {
  if (!isOpen) return null;

  const field = (key, label, hint, icon) => (
    <Field
      key={key}
      icon={icon}
      isNumber
      label={
        <>
          {label}
          <HelpHint hint={hint} themeClasses={themeClasses} />
        </>
      }
      value={String(values[key] ?? 0)}
      onChange={handlers[key]}
      themeClasses={themeClasses}
      height="2.2rem"
      width="12rem"
    />
  );

  const fields = [];

  if (mode === "lobby") {
    fields.push(
      field(
        "lobbyPointValue",
        locale.LobbyPointValueLabel,
        locale.LobbyPointValueHint,
        Check,
      ),
    );
  }

  if (mode === "matchmaking") {
    fields.push(
      field(
        "lobbyRoundPointValue",
        locale.LobbyRoundPointValueLabel,
        locale.LobbyRoundPointValueHint,
        Check,
      ),
      field(
        "lobbyWinStreakBonus",
        locale.LobbyWinStreakLabel,
        locale.LobbyWinStreakHint,
        Trophy,
      ),
      field(
        "lobbyWinStreakLimit",
        locale.LobbyWinStreakLimitLabel,
        locale.LobbyWinStreakLimitHint,
        Trophy,
      ),
      field(
        "lobbyRoundCells",
        locale.LobbyRoundCellsLabel,
        locale.LobbyRoundCellsHint,
        Check,
      ),
    );
  }

  const footer = (
    <button
      type="button"
      onClick={onClose}
      className="flex w-full items-center justify-center gap-2 h-11 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-[11px] font-black uppercase italic tracking-wider"
    >
      <Check size={16} />
      {locale.OkButtonLabel}
    </button>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={locale.ModeSettingsTitle}
      icon={Settings2}
      iconColor="blue"
      themeClasses={themeClasses}
      footer={footer}
      width="max-w-md"
    >
      <div className="flex flex-wrap justify-center gap-3 p-6">
        <div className="w-48 shrink-0">
          <Field
            variant="select"
            icon={Paintbrush}
            label={
              <>
                {locale.ListOfThemes}
                <HotkeyHint
                  actionId="widgetNextTheme"
                  hint={locale.ThemeHint}
                  themeClasses={themeClasses}
                />
              </>
            }
            value={widgetTheme}
            onChange={onThemeChange}
            items={themeOptions}
            themeClasses={themeClasses}
            height="2.2rem"
          />
        </div>

        <div className="w-48 shrink-0 space-y-1.5">
          <label
            className={`px-1 text-xs font-black uppercase italic ${themeClasses.label}`}
          >
            {locale.ScaleShortLabel}
            <HotkeyHint
              actionIds={["scaleUp", "scaleDown"]}
              hint={locale.ScaleHint}
              themeClasses={themeClasses}
            />
          </label>
          <div
            className={`flex items-center rounded-xl border px-3 ${themeClasses.field}`}
            style={{ height: "2.2rem" }}
          >
            <CompactStepper
              bare
              value={scale}
              min={50}
              max={250}
              step={5}
              onChange={onScaleChange}
              formatValue={(value) => `${Math.round(value)}%`}
              resetValue={scaleResetValue}
              resetLabel={locale.ScaleReset}
              themeClasses={themeClasses}
            />
          </div>
        </div>

        {fields}
      </div>
    </Modal>
  );
};

export default ElectronicQueueModeSettingsModal;
