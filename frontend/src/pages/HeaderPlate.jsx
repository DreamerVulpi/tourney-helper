import { useAppStore } from "../store/useAppStore";
import { getThemeClasses as getAppThemeClasses } from "../utils/themeClasses.jsx";
import { getThemeClasses  as getHeaderThemeClasses } from "../utils/theme/HeaderPlate/themes";
import { useThemeClasses } from "../hooks/App/useThemeClasses"
import { useHotkeyAction } from "../hooks/App/useHotkeys.jsx";
import { useState, useEffect, useMemo } from "react";

import {
  Sun,
  Moon,
  HelpCircle,
  Info,
  UserCog,
  Mail,
  Trophy,
  Tag,
  Link2,
} from "lucide-react";

import { createThemeChanger } from "../utils/changeTheme";
import { SERVICE_STATUS } from "../utils/listStatus.js";
import { Field } from "../components/ui/Field.jsx";
import { StatusMessage } from "../components/ui/StatusMessage.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import AboutModal from "../components/modals/AboutModal.jsx"
import HelpModal from "../components/modals/help/HelpModal.jsx"
import UpdateModal from "../components/modals/UpdateModal.jsx"
import ProgressModal from "../components/modals/ProgressModal.jsx";
import { useAuthorizedIntegrations } from "../hooks/App/useAuthorizedIntegrations.jsx";
import { useScoreboardQueueSync } from "../hooks/App/useScoreboardQueueSync.jsx";
import { useScoreboardWidgetSync } from "../hooks/App/useScoreboardWidgetSync.jsx";
import { useLockedOAuthClients } from "../hooks/App/useLockedOAuthClients.jsx";
import { filterValidSelection, getAllBusyIds, getBusyUsage } from "../utils/integrations";
import IntegrationItem from "../components/ui/IntegrationItem"
import PlatformChip from "../components/ui/PlatformChip.jsx"

const HeaderPlate = ({
  locale,
  updateConfig,
  integrationsLocked = false,
  updateInfo,
  check,
  handleInstallUpdate,
  updateProgressOpen,
  updateStatus,
  updateMessage,
  updateProgress,
  setUpdateProgressOpen,
  setUpdateStatus,
  setUpdateMessage,
  setUpdateProgress,
}) => {
  // ---- store ----
  const theme        = useAppStore((s) => s.theme);
  const setTheme     = useAppStore((s) => s.setTheme);
  const lang         = useAppStore((s) => s.lang);
  const setLang      = useAppStore((s) => s.setLang);
  const activeTab    = useAppStore((s) => s.activeTab);
  const activeModal  = useAppStore((s) => s.activeModal);
  const setActiveModal = useAppStore((s) => s.setActiveModal);

  const settings      = useAppStore((s) => s.settings);
  const widgets       = useAppStore((s) => s.widgets);
  const widgetBaseUrl = useAppStore((s) => s.widgetBaseUrl);
  const statusWidgetBracket = useAppStore((s) => s.statusWidgetBracket);
  const statusWidgetScoreboard = useAppStore((s) => s.statusWidgetScoreboard);
  const statusWidgetElectronicQueue = useAppStore((s) => s.statusWidgetElectronicQueue);
  const selections = settings?.integrationsSelections || {};

  const themeClasses = useThemeClasses(getAppThemeClasses)
  const headerThemeClasses = useThemeClasses(getHeaderThemeClasses);

  const tournamentItems = useAuthorizedIntegrations({ category: "tournament" });
  const deliveryItems  = useAuthorizedIntegrations({ category: "delivery"  });
  const lockedOAuthClients = useLockedOAuthClients();

  // Function for change theme & save to configuration of programm
  const changeTheme = createThemeChanger(theme, setTheme, updateConfig);

  useHotkeyAction("toggleTheme", changeTheme);

  useHotkeyAction("nextLanguage", () => {
    const next = String(lang).toUpperCase() === "RU" ? "EN" : "RU";
    setLang(next);
    updateConfig("settings", { Language: next });
  });

  useHotkeyAction("openHelp", () => {
    setActiveModal("help");
  });

  // все ID, занятые другими полями/табами, кроме текущего
 const itemsByField = useMemo(() => {
  const pageLabels = {
    notifications: locale.MultiSelectClient.PageNotifications,
    dbPlayers: locale.MultiSelectClient.PageDatabase,
    widgetBracket: locale.MultiSelectClient.PageWidgetBracket,
    widgetScoreboard: locale.MultiSelectClient.PageWidgetScoreboard,
    widgetElectronicQueue: locale.MultiSelectClient.PageWidgetElectronicQueue,
    integrations: locale.MultiSelectClient.PageIntegrations,
    profiles: locale.MultiSelectClient.PageProfiles,
    settings: locale.MultiSelectClient.PageSettings,
  };

  const buildFor = (fieldKey, baseItems) => {
    const usage = getBusyUsage(selections, activeTab, fieldKey);
    const current = selections?.[activeTab]?.[fieldKey] || [];

    const items = baseItems.map((item) => {
      const usedInTabs = usage.get(item.id);
      if (!usedInTabs || current.includes(item.id)) return item;

      const pages = [...usedInTabs]
        .map((tab) => pageLabels[tab] ?? tab)
        .filter(Boolean);

      return {
        ...item,
        disabled: true,
        usedIn: pages.length
          ? `${locale.MultiSelectClient.UsedInLabel}: ${pages.join(", ")}`
          : "",
      };
    });

    console.log(
      "[HP] buildFor | activeTab:", activeTab,
      "| fieldKey:", fieldKey,
      "| usage:", [...usage.entries()],
      "| current:", current,
      "| allItems:", baseItems.map((it) => it.id),
      "| items:", items.map((it) => it.id)
    );

    return items;
  };

  return {
    tourney:  buildFor("tourney",  tournamentItems),
    dbTourney: buildFor(
      "tourney",
      tournamentItems.filter((item) => item.platformId !== "challonge"),
    ),
    delivery: buildFor("delivery", deliveryItems),
  };
}, [selections, activeTab, tournamentItems, deliveryItems, locale]);

  const isWidgetTab =
    activeTab === "widgetBracket" ||
    activeTab === "widgetScoreboard" ||
    activeTab === "widgetElectronicQueue";

  const hasRunningWidget = [
    statusWidgetBracket,
    statusWidgetScoreboard,
    statusWidgetElectronicQueue,
  ].includes(SERVICE_STATUS.RUNNING);

  const eqMode = widgets?.electronicQueue?.mode || "online";
  const queueSyncEnabled = Boolean(widgets?.scoreboard?.syncWithQueue);

  useScoreboardQueueSync({
    enabled: queueSyncEnabled,
    updateConfig,
  });
  useScoreboardWidgetSync();

  const renderSelectedClientItems = (selectedItems) => {
    const title = selectedItems
      .map((item) => item.clientName || item.label)
      .join(", ");

    const isMultiDelivery =
      selectedItems.length > 1 &&
      selectedItems.every((item) => item.category === "delivery");

    if (isMultiDelivery) {
      const first = selectedItems[0];
      const logos = selectedItems.slice(0, 5);
      return (
        <span
          className="flex w-full min-w-0 items-center justify-between gap-2"
          title={title}
        >
          <span className="flex min-w-0 flex-1 items-center gap-1 overflow-hidden">
            <span className="truncate">{first.clientName || first.label}</span>
            <span className="shrink-0 opacity-40">, ...</span>
          </span>
          <span className="flex shrink-0 items-center gap-1">
            {logos.map((item) => (
              <PlatformChip
                key={item.value}
                platform={item.platformId}
                kind="delivery"
                iconOnly
              />
            ))}
          </span>
        </span>
      );
    }

    return (
      <span
        className="flex w-full min-w-0 items-center justify-between gap-2"
        title={title}
      >
        <span className="flex min-w-0 flex-1 items-center gap-1 overflow-hidden">
          {selectedItems.map((item, index) => (
            <span
              key={item.value}
              className="inline-flex min-w-0 items-center gap-1"
            >
              {index > 0 && <span className="opacity-30">,</span>}
              <span className="truncate">{item.clientName || item.label}</span>
            </span>
          ))}
        </span>
        <span className="flex shrink-0 items-center gap-1">
          {selectedItems.map((item) => (
            <PlatformChip
              key={item.value}
              platform={item.platformId}
              kind={item.category === "delivery" ? "delivery" : "tournament"}
            />
          ))}
        </span>
      </span>
    );
  };

  const TAB_CLIENT_CONFIG = useMemo(() => ({
    notifications: [
      {
        fieldKey: "tourney",
        label: locale.MultiSelectClient.TourneyLabel,
        labelWidth: "6rem",
        width: "23.5rem",
        items: itemsByField.tourney,
        icon: Trophy,
        maxVisible: 2,
        single: true,
        hint: locale.MultiSelectClient.TourneyHint,
        hintActions: ["cycleTournamentClient", "clearTournamentClient"],
      },
      {
        fieldKey: "delivery",
        label: locale.MultiSelectClient.DeliveryMethodLabel,
        labelWidth: "5rem",
        width: "22.35rem",
        items: itemsByField.delivery,
        icon: Mail,
        maxVisible: 3,
        single: false,
        hint: locale.MultiSelectClient.DeliveryMethodHint,
        hintActions: ["cycleDeliveryClient", "clearDeliveryClient"],
      },
    ],

    dbPlayers: [
      {
        fieldKey: "tourney",
        label: locale.MultiSelectClient.TourneyLabel,
        labelWidth: "6rem",
        width: "23rem",
        items: itemsByField.dbTourney,
        icon: Trophy,
        maxVisible: 2,
        single: false,
        hint: locale.MultiSelectClient.TourneyHint,
        hintActions: ["cycleTournamentClient", "clearTournamentClient"],
      },
    ],

    widgetBracket: [
      {
        fieldKey: "tourney",
        label: locale.MultiSelectClient.TourneyLabel,
        labelWidth: "6rem",
        width: "23.5rem",
        items: itemsByField.tourney,
        icon: Trophy,
        maxVisible: 2,
        single: true,
        hint: locale.MultiSelectClient.TourneyHint,
        hintActions: ["cycleTournamentClient", "clearTournamentClient"],
      },
    ],

    widgetElectronicQueue: [
      {
        fieldKey: "tourney",
        label: locale.MultiSelectClient.TourneyLabel,
        labelWidth: "6rem",
        width: "24rem",
        items: itemsByField.tourney,
        icon: Trophy,
        maxVisible: 2,
        single: true,
        hint: locale.MultiSelectClient.TourneyHint,
        hintActions: ["cycleTournamentClient", "clearTournamentClient"],
      },
    ],
  }), [locale, itemsByField]);

  const isFieldLocked = (fieldKey) => {
    const current = selections?.[activeTab]?.[fieldKey] || [];
    return current.some((id) => lockedOAuthClients.has(String(id)));
  };

  const cycleSelection = (fieldKey) => {
    const cfg = TAB_CLIENT_CONFIG[activeTab]?.find(
      (item) => item.fieldKey === fieldKey,
    );
    if (!cfg) return;
    if (integrationsLocked || isFieldLocked(fieldKey)) return;

    const current = selections?.[activeTab]?.[fieldKey] || [];
    const baseItems =
      fieldKey === "delivery"
        ? deliveryItems
        : activeTab === "dbPlayers"
          ? tournamentItems.filter((item) => item.platformId !== "challonge")
          : tournamentItems;
    const busy = getAllBusyIds(selections, activeTab, fieldKey);
    const allowed = baseItems.filter((item) => !busy.has(item.id));
    if (allowed.length === 0) return;

    const currentId = current[0] ?? null;
    const currentIndex = allowed.findIndex((item) => item.id === currentId);
    const next = allowed[(currentIndex + 1) % allowed.length];
    if (!next) return;

    let nextIds = [next.id];
    if (!cfg.single) {
      nextIds = current.includes(next.id)
        ? current.filter((id) => id !== next.id)
        : [...current, next.id];
    }

    updateConfig("settings", {
      integrationsSelections: {
        ...selections,
        [activeTab]: {
          ...(selections[activeTab] || {}),
          [fieldKey]: nextIds,
        },
      },
    });
  };

  const clearSelection = (fieldKey) => {
    const cfg = TAB_CLIENT_CONFIG[activeTab]?.find(
      (item) => item.fieldKey === fieldKey,
    );
    if (!cfg) return;
    if (integrationsLocked || isFieldLocked(fieldKey)) return;

    updateConfig("settings", {
      integrationsSelections: {
        ...selections,
        [activeTab]: {
          ...(selections[activeTab] || {}),
          [fieldKey]: [],
        },
      },
    });
  };

  useHotkeyAction("cycleTournamentClient", () => cycleSelection("tourney"));
  useHotkeyAction("cycleDeliveryClient", () => cycleSelection("delivery"));
  useHotkeyAction("clearTournamentClient", () => clearSelection("tourney"));
  useHotkeyAction("clearDeliveryClient", () => clearSelection("delivery"));

  console.log(
  "[HP] render | activeTab:", activeTab,
  "| selections:", JSON.stringify(selections)
);

  return (
    <header
      className={`h-[4rem] flex items-center justify-between px-[1rem] shrink-0 border-b z-50 transition-colors duration-300 ${
        headerThemeClasses.header
      }`}
    >
      <div className="flex items-center gap-[0.5rem]">
        {activeTab &&
          TAB_CLIENT_CONFIG[activeTab] &&
          TAB_CLIENT_CONFIG[activeTab].map((cfg) => {
            const currentValue = selections?.[activeTab]?.[cfg.fieldKey] || [];
            const fieldLocked =
              integrationsLocked ||
              currentValue.some((id) => lockedOAuthClients.has(String(id)));
            return (
              <Field
                key={cfg.fieldKey}
                variant="multiselect"
                label={cfg.label}
                labelPosition="left"
                labelWidth={cfg.labelWidth}
                labelHint={cfg.hint}
                labelHintActions={cfg.hintActions}
                value={currentValue}
                onChange={(ids) => {
                  const nextSelections = {
                    ...selections,
                    [activeTab]: {
                      ...(selections[activeTab] || {}),
                      [cfg.fieldKey]: ids,
                    },
                  };

                  updateConfig("settings", {
                    integrationsSelections: nextSelections,
                  });
                }}
                items={cfg.items}
                width={
                  cfg.fieldKey === "delivery" && currentValue.length > 1
                    ? `${19 + (Math.min(currentValue.length, 5) - 1) * 1.35}rem`
                    : cfg.width
                }
                icon={cfg.icon}
                placeholder={locale.MultiSelectClient.ChooseClient}
                searchable
                maxVisible={cfg.maxVisible}
                single={cfg.single}
                dataHint={
                  activeTab === "widgetBracket" && cfg.fieldKey === "tourney"
                    ? "bracket-oauth-client"
                    : activeTab === "notifications" && cfg.fieldKey === "tourney"
                      ? "notifications-oauth-client"
                      : activeTab === "notifications" && cfg.fieldKey === "delivery"
                        ? "notifications-delivery-client"
                        : undefined
                }
                disabled={fieldLocked}
                themeClasses={themeClasses}
                locale={locale.MultiSelectClient}
                renderItem={(item) => <IntegrationItem item={item} />}
                renderSelected={renderSelectedClientItems}
              />
            );
          })}
        {isWidgetTab && (
          <div className="flex items-center gap-1">
            <StatusMessage
              variant="info"
              text={
                <>
                  {hasRunningWidget && widgetBaseUrl
                    ? locale.MultiSelectClient.WidgetHubHintActive
                    : locale.MultiSelectClient.WidgetHubHint}
                  {hasRunningWidget && widgetBaseUrl && (
                    <>
                      {": "}
                      <span
                        title={widgetBaseUrl}
                        className={`relative top-[2px] inline-block max-w-[18rem] select-all truncate align-baseline leading-none font-mono font-bold normal-case tracking-normal ${
                          theme === "dark" ? "text-blue-200" : "text-blue-700"
                        }`}
                      >
                        {widgetBaseUrl}
                      </span>
                    </>
                  )}
                </>
              }
              theme={theme}
              compact
              animate={false}
              iconSize={14}
              className="h-[2.1rem] w-max max-w-[34rem] [&_span]:whitespace-nowrap"
            />
            <HelpHint
              hint={locale.MultiSelectClient.WidgetHubHintInfo}
              themeClasses={themeClasses}
              className="ml-0"
              iconSize={14}
            />
          </div>
        )}
        {activeTab === "widgetScoreboard" && eqMode !== "trial" && (
          <div className="flex items-center gap-1">
            <button
              type="button"
              role="switch"
              aria-checked={queueSyncEnabled}
              onClick={() =>
                updateConfig("widgets", {
                  scoreboard: { syncWithQueue: !queueSyncEnabled },
                })
              }
              className={`flex h-[2.1rem] shrink-0 items-center gap-2 whitespace-nowrap rounded-lg border px-2.5 text-[10px] font-black uppercase italic transition-colors ${
                queueSyncEnabled
                  ? "border-emerald-500/40 bg-emerald-600/20 text-emerald-500"
                  : themeClasses.field
              }`}
            >
              <span>{locale.MultiSelectClient.QueueSyncLabel}</span>
              <span
                className={`relative h-5 w-9 rounded-full transition-colors ${
                  queueSyncEnabled ? "bg-emerald-600" : "bg-slate-600"
                }`}
              >
                <span
                  className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-all ${
                    queueSyncEnabled ? "right-0.5" : "left-0.5"
                  }`}
                />
              </span>
            </button>
            <HelpHint
              hint={locale.MultiSelectClient.QueueSyncHint}
              themeClasses={themeClasses}
              className="ml-0"
            />
          </div>
        )}
      </div>

      <div className="flex items-center gap-[0.5rem]">
        <button
          onClick={changeTheme}
          className={`flex items-center gap-[0.25rem] p-[0.25rem] rounded-full border  duration-300 ${
            headerThemeClasses.themeButton
          }`}
        >
          <div
            className={`p-[0.25rem] rounded-full  ${
              headerThemeClasses.sunIcon
            }`}
          >
            <Sun style={{ width: "0.875rem", height: "0.875rem" }} />
          </div>
          <div
            className={`p-[0.25rem] rounded-full  ${
              headerThemeClasses.moonIcon
            }`}
          >
            <Moon style={{ width: "0.875rem", height: "0.875rem" }} />
          </div>
        </button> 

        <div
          className={`flex items-center gap-[0.5rem] pl-[0.5rem] border-l h-[1.5rem] text-slate-500 ${
            headerThemeClasses.divider
          }`}
        >
          <Field
            variant="button"
            width="6.2rem"
            icon={HelpCircle}
            labelButton={locale.Help.Label}
            themeClasses={themeClasses}
            onClick={()=> setActiveModal("help")}
          />
          <Field
            variant="button"
            icon={Info}
            width="6.2rem"
            labelButton={locale.About.Label}
            themeClasses={themeClasses}
            onClick={()=> setActiveModal("about")}
          />
        </div>
      </div>
    <AboutModal
      isOpen={activeModal === "about"}
      locale={locale.About}
      themeClasses={themeClasses}
      onClose={() => {
          setActiveModal(null);
      }}
      settings={settings}
      updateInfo={updateInfo}
      setActiveModal={setActiveModal}
      check={check}
    />
    <HelpModal
      activeTab={activeTab}
      isOpen={activeModal === "help"}
      locale={locale.Help}
      themeClasses={themeClasses}
      onClose={() => {
          setActiveModal(null);
      }}
    />
    <UpdateModal 
      isOpen={activeModal === "update"}
      locale={locale.Update}
      themeClasses={themeClasses}
      onClose={() => {
          setActiveModal(null);
      }}
      lang={lang}
      updateInfo={updateInfo}
      check={check}
      updateConfig={updateConfig}
      settings={settings}
      onInstallUpdate={handleInstallUpdate}
    />
    <ProgressModal
        isOpen={updateProgressOpen}
        status={updateStatus}
        progress={updateProgress}
        message={updateMessage}
        title={locale.Update.Title}
        themeClasses={themeClasses}
        onClose={() => {
          setUpdateProgressOpen(false);
          setUpdateStatus("idle");
          setUpdateMessage("");
          setUpdateProgress(0);
        }}
    />
    </header>
  );
};

export default HeaderPlate;
