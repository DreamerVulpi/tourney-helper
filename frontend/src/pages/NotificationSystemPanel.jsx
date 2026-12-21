import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  AlertTriangle,
  Bug,
  Search,
  FileSignature,
  Image as ImageIcon,
  Key,
  ImagePlus,
  Settings2,
  Trophy,
  Timer,
  Monitor,
  Zap,
  Cpu,
  Globe,
  Languages,
  Map,
  Boxes,
  Pencil,
  RotateCcw,
} from "lucide-react";
import PanelTemplate from "../components/layout/PanelTemplate.jsx";
import { getLaunchButtonStyle } from "../utils/themeClasses.jsx";
import { changeRule } from "../utils/NotificationSystemPanel.jsx/changeRule.jsx";
import { useStartSendingToggle } from "../hooks/NotificationSystemPanel/useStartSendingToggle.jsx";
import { Field } from "../components/ui/Field.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import { ValidationModal } from "../components/ValidationModal.jsx";
import  NotificationMonitorModal from "../components/modals/NotificationMonitorModal.jsx"
import { durationItems, listFormats } from "../utils/NotificationSystemPanel.jsx/lists.js";
import { filterFormatOptions } from "../utils/formatMatches.js";
import { listGames } from "../utils/listGames.js";
import { locales } from "../utils/listLocales.js";
import { NotificationButton } from "../hooks/NotificationSystemPanel/useButtonFooter.jsx";
import { useThemeClasses } from "../hooks/App/useThemeClasses"
import { getThemeClasses } from "../utils/themeClasses";
import { useAppStore } from "../store/useAppStore";
import { TabbedSection } from "../components/ui/tabbedSection.jsx";
import { useClientFromRef } from "../hooks/App/useClientFromRef.jsx"
import { useClientsFromRefs } from "../hooks/App/useClientsFromRefs.jsx"
import { useHotkeyAction } from "../hooks/App/useHotkeys.jsx";
import { UpdateMailingConfig } from "../../wailsjs/go/application/App.js";
import { EventsOn } from "../../wailsjs/runtime/runtime.js";
import { HotkeyHint } from "../components/ui/HotkeyHint.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import InvitationStructureEditor from "../components/NotificationSystemPanel/InvitationStructureEditor.jsx";
import { normalizeInvitationStructure } from "../utils/NotificationSystemPanel.jsx/invitationStructure.js";
import PromptModal from "../components/modals/PromptModal.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import { StartHint } from "../components/ui/StartHint.jsx";

const NotificationSystemPlate = ({
  locale,
  localeValidation,
  updateConfig,
  isStartedSending,
  setIsStartedSending,
  isProcessing,
  setIsProcessing,
  report,
  setReport,
  selectNotificationSlot,
  renameNotificationSlot,
  resetNotificationSlot,
}) => {
  const settings = useAppStore((s) => s.settings);
  const selections = settings?.integrationsSelections || {};

  // Ключ совпадает с activeTab в сторе → "notifications"
  const tourneyRef = selections?.notifications?.tourney?.[0] ?? null;
  const deliveryRefs = selections?.notifications?.delivery ?? [];

  const tourneyClient = useClientFromRef(tourneyRef);
  const deliveryClients = useClientsFromRefs(deliveryRefs);
  const isStartgg = tourneyClient?.platform === "startgg";
  const isChallonge = tourneyClient?.platform === "challonge";
  const deliveryLabel =
    deliveryClients.length > 0
      ? deliveryClients
          .map((client) => `${client.platform} #${client.slotIndex + 1}`)
          .join(", ")
      : "";
 
  const notificationSystem = useAppStore((s) => s.tools?.notificationSystem);
  const theme        = useAppStore((s) => s.theme);
  const authorizations    = useAppStore((s) => s.authorizations);
  const activeModal  = useAppStore((s) => s.activeModal);
  
  const setStatusNotificationSystem = useAppStore((s) => s.setStatusNotificationSystem);
  const themeClasses = useThemeClasses(getThemeClasses);

  // Get data from configs
  const debugMode = settings?.DebugMode ?? false;
  const [declineCount, setDeclineCount] = useState(0);

  useEffect(() => {
    const cancel = EventsOn("mailing:declines", (count) => {
      setDeclineCount(Number(count) || 0);
    });
    return cancel;
  }, []);

  const urlToTournament = notificationSystem?.urlToTournament ?? "";
  const defaultLocale   = notificationSystem?.defaultLocale ?? "en";
  const gameName        = notificationSystem?.game?.name ?? "-";
  const stage           = notificationSystem?.rules?.stage ?? "Random";
  const rules = notificationSystem?.rules ?? {
    standardFormat: "FT2",
    finalsFormat:   "FT3",
    rounds:         3,
    duration:       60,
    stage,
  };
  const formatItems = filterFormatOptions(
    listFormats,
    settings?.MatchFormatMode ?? settings?.matchFormatMode,
  );
  const passcode    = notificationSystem?.stream?.passcode    ?? "0000";
  const linkToLobby = notificationSystem?.stream?.linkToLobby ?? "";
  const streamLobby = notificationSystem?.stream ?? {
    area: "Any",
    language: "Any",
    conn: "Any",
    crossplatform: true,
    passcode,
    linkToLobby,
  };
  const urlLogoTournament = notificationSystem?.logo?.img ?? "";
  const previewLogo = urlLogoTournament || "https://raw.githubusercontent.com/DreamerVulpi/tourney-helper/main/branding/icons/256.png"

  const deliveryReady =
    deliveryRefs.length > 0 &&
    deliveryClients.length === deliveryRefs.length &&
    deliveryClients.every((client) => client?.status === "authorized");

  const telegramMissingDebugUserID =
    debugMode &&
    deliveryClients.some(
      (client) => client?.platform === "telegram" && !client?.debugUserID,
    );

  const hasAuthorizedTournamentClient = useMemo(
    () =>
      ["startgg", "challonge"].some((platform) =>
        (authorizations?.[platform]?.slots || []).some(
          (slot) => slot?.status === "authorized",
        ),
      ),
    [authorizations],
  );

  const hasAuthorizedDeliveryClient = useMemo(
    () =>
      ["discord", "telegram"].some((platform) =>
        (authorizations?.[platform]?.slots || []).some(
          (slot) => slot?.status === "authorized",
        ),
      ),
    [authorizations],
  );

  // State for ready of notification system
  const isReadyToStart =
    tourneyClient?.status === "authorized" &&
    deliveryReady &&
    !!urlToTournament &&
    (!isStartgg || !!gameName);
  // State for selected tab: Tournament Rules || Live Broadcast Lobby
  const [activeTab, setActiveTab] = useState("rules"); // "rules" or "lobby"
  // State for revial validation alert
  const [validationAlert, setValidationAlert] = useState({
    isOpen: false,
    message: "",
  });
  const [challongeWarning, setChallongeWarning] = useState({ open: false });
  const [startHint, setStartHint] = useState(null);
  const closeStartHint = useCallback(() => setStartHint(null), []);

  const tools = useAppStore((s) => s.tools);
  const activeNotificationSlot = tools?.activeNotificationSystemSlot ?? 0;
  const notificationSlotNames = tools?.notificationSystemSlotNames ?? [];
  const [slotRename, setSlotRename] = useState({ open: false, index: null });
  const [slotReset, setSlotReset] = useState({ open: false, index: null });

  const slotDisplayName = (index) => {
    const stored = String(notificationSlotNames[index] ?? "").trim();
    return stored || `${locale.SlotLabel} ${index + 1}`;
  };

  const notificationSlotItems = useMemo(
    () =>
      Array.from({ length: 5 }, (_, index) => ({
        value: String(index),
        label: slotDisplayName(index),
      })),
    [notificationSlotNames, locale.SlotLabel],
  );

  const invitationStructure = normalizeInvitationStructure(
    notificationSystem?.invitationStructure,
  );

  const gameIdFieldVisible = useMemo(() => {
    const contact = invitationStructure?.sections?.find(
      (section) => section.id === "contact",
    );
    if (!contact || contact.visible === false) return false;

    return ["normal", "stream"].some((variant) =>
      (contact[variant] || []).some(
        (field) => field.id === "game_id" && field.visible !== false,
      ),
    );
  }, [invitationStructure]);

  const handleStructureChange = useCallback(
    (next) => {
      updateConfig("tools", {
        notificationSystem: {
          invitationStructure: next,
        },
      });
    },
    [updateConfig],
  );

  // Handler for start proccess - Sending notifications
  const handleStartedSendingToggle = useStartSendingToggle(
    isStartedSending,
    setIsStartedSending,
    isProcessing,
    setIsProcessing,
    setReport,
    setStatusNotificationSystem,
    {
      tourneyClient,
      deliveryClients,
      authorizations,
      notificationSystem,
      settings,
    },
  );

  const handleToggleSending = () => {
    if (!isStartedSending && telegramMissingDebugUserID) {
      setValidationAlert({
        isOpen: true,
        message: locale.Mailing.TelegramDebugUserIDRequired,
      });
      return;
    }
    if (!isStartedSending && isChallonge) {
      setChallongeWarning({ open: true });
      return;
    }
    handleStartedSendingToggle();
  };

  const showStartHint = useCallback(() => {
    if (isProcessing || isStartedSending) return;

    if (!tourneyRef) {
      if (!hasAuthorizedTournamentClient) {
        setStartHint({
          target: "integrations",
          position: "right",
          message: locale.StartHintAuthorizeClient,
        });
      } else {
        setStartHint({
          target: "notifications-oauth-client",
          position: "below",
          message: locale.StartHintSelectClient,
        });
      }
      return;
    }

    if (!tourneyClient) {
      setStartHint({
        target: "integrations",
        position: "right",
        message: locale.StartHintAuthorizeClient,
      });
      return;
    }

    if (deliveryRefs.length === 0) {
      if (!hasAuthorizedDeliveryClient) {
        setStartHint({
          target: "integrations",
          position: "right",
          message: locale.StartHintAuthorizeDeliveryClient,
        });
      } else {
        setStartHint({
          target: "notifications-delivery-client",
          position: "below",
          message: locale.StartHintSelectDeliveryClient,
        });
      }
      return;
    }

    if (!deliveryReady) {
      setStartHint({
        target: "integrations",
        position: "right",
        message: locale.StartHintAuthorizeDeliveryClient,
      });
      return;
    }

    if (!String(urlToTournament).trim()) {
      setStartHint({
        target: "notifications-url",
        position: "left",
        message: locale.StartHintEnterLink,
      });
    }
  }, [
    deliveryReady,
    deliveryRefs.length,
    hasAuthorizedDeliveryClient,
    hasAuthorizedTournamentClient,
    isProcessing,
    isStartedSending,
    locale,
    tourneyClient,
    tourneyRef,
    urlToTournament,
  ]);

  // Push live-editable settings to the running session (rules/lobby/logo/game).
  const liveConfigTimer = useRef(null);
  useEffect(() => {
    if (!isStartedSending || !notificationSystem) return;
    if (liveConfigTimer.current) clearTimeout(liveConfigTimer.current);
    liveConfigTimer.current = setTimeout(() => {
      UpdateMailingConfig(notificationSystem).catch((err) =>
        console.error("[NSP] UpdateMailingConfig failed:", err),
      );
    }, 250);
    return () => {
      if (liveConfigTimer.current) clearTimeout(liveConfigTimer.current);
    };
  }, [notificationSystem, isStartedSending]);

  const handleTournamentUrlChange = useCallback((value) => {
    updateConfig("tools", {
      notificationSystem: {
        urlToTournament: value,
      },
    });
  }, [updateConfig]);
  const handleDefaultLocaleChange = useCallback((value) => {
    updateConfig("tools", {
      notificationSystem: {
        defaultLocale: value,
      },
    });
  }, [updateConfig]);
  const handleDebugModeChange = useCallback((value) => {
    updateConfig("settings", {
      DebugMode: value,
    });
  }, [updateConfig]);

  // Button style for handler which start proccess
  const getButtonStyle = getLaunchButtonStyle(isStartedSending, debugMode);

  const handleStandardFormatChange = useCallback((value) => {
    changeRule("standardFormat", value, updateConfig);
  }, [updateConfig]);

  const handleFinalsFormatChange = useCallback((value) => {
    changeRule("finalsFormat", value, updateConfig);
  }, [updateConfig]);

  const handleRoundsChange = useCallback((value) => {
    const rounds = Math.min(5, Math.max(1, Number(value) || 1));
    changeRule("rounds", rounds, updateConfig);
  }, [updateConfig]);

  const handleDurationChange = useCallback((value) => {
    changeRule("duration", value, updateConfig);
  }, [updateConfig]);

  const handleStageChange = useCallback((value) => {
    changeRule("stage", value, updateConfig);
  }, [updateConfig]);

  useHotkeyAction("notificationsDebugMode", () => {
    if (isStartedSending) return;
    handleDebugModeChange(!debugMode);
  });

  useHotkeyAction("pageStart", () => {
    if (isStartedSending || !isReadyToStart || isProcessing) return;
    handleToggleSending();
  });

  useHotkeyAction("pageStop", () => {
    if (!isStartedSending || isProcessing) return;
    handleToggleSending();
  });

  useHotkeyAction("notificationNextSlot", () => {
    if (isStartedSending) return;
    const next = (Number(activeNotificationSlot) + 1) % 5;
    selectNotificationSlot?.(next);
  });

  const TOOL_TABS = [
    { id: "rules", icon: FileSignature, label: locale.RulesOfTournament.Label },
    { id: "lobby", icon: Monitor,        label: locale.LobbyLiveBroadcast.Label },
    { id: "logo", icon: ImageIcon, label: locale.ConfigurationLogo.Label}
  ]
  const handleRenameSlot = useCallback(
    (newName) => {
      if (isStartedSending || slotRename.index === null) return;
      renameNotificationSlot?.(slotRename.index, newName);
      setSlotRename({ open: false, index: null });
    },
    [isStartedSending, slotRename.index, renameNotificationSlot],
  );

  const handleResetSlot = useCallback(() => {
    if (isStartedSending || slotReset.index === null) return;
    resetNotificationSlot?.(
      slotReset.index,
      `${locale.SlotLabel} ${slotReset.index + 1}`,
    );
    setSlotReset({ open: false, index: null });
  }, [isStartedSending, slotReset.index, resetNotificationSlot, locale.SlotLabel]);

  console.log("[NSP] notificationSystem before toggle:", notificationSystem);

  return (
    <PanelTemplate
      themeClasses={themeClasses}
      needToBlock={false}
      exceptionElement={
        activeModal ? null : 
        <>
          {report.isOpen && !report.hidden && (
            <NotificationMonitorModal
              isOpen={true}
              isStartedSending={isStartedSending}
              debugMode={debugMode}
              onClose={() =>
                setReport((prev) => ({ ...prev, hidden: true }))
              }
              onHide={() =>
                setReport((prev) => ({ ...prev, hidden: true }))
              }
              locale={locale.MonitoringSystem}
              themeClasses={themeClasses}
              layer={40}
            />
          )}
        </>
      }
    >
      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-stretch flex-1 min-h-0">
        {/* Column 1: invitation structure */}
        <div className="xl:col-span-5 flex flex-col min-h-0 h-full">
          <div className="mb-2 flex items-center justify-center gap-1 text-[10px] font-black uppercase italic tracking-tight text-amber-500">
            {locale.InvitationStructureLabel}
            <HelpHint
              hint={locale.InvitationStructureHint}
              themeClasses={themeClasses}
              className="ml-0"
            />
          </div>
          <InvitationStructureEditor
            structure={invitationStructure}
            onChange={handleStructureChange}
            locale={locale.InvitationStructure}
            themeClasses={themeClasses}
          />
        </div>

        {/* Column 2: invitation content */}
        <div className="xl:col-span-4 flex flex-col min-h-0 h-full">
          <div className="mb-2 flex items-center justify-center gap-1 text-[10px] font-black uppercase italic tracking-tight text-amber-500">
            {locale.InvitationContentLabel}
            <HelpHint
              hint={locale.InvitationContentHint}
              themeClasses={themeClasses}
              className="ml-0"
            />
          </div>
          <TabbedSection
            tabs={TOOL_TABS}
            activeTab={activeTab}
            onChange={setActiveTab}
            themeClasses={themeClasses}
            fitContent={activeTab === "logo"}
          >
            {(tab) =>
              tab === "rules" ? (
                <div className="flex flex-col h-full min-h-0 space-y-4">
                  <div className="grid grid-cols-1 gap-y-2">
                    <Field
                      label={locale.RulesOfTournament.StandardFormat}
                      variant="select"
                      value={rules.standardFormat}
                      icon={Settings2}
                      themeClasses={themeClasses}
                      onChange={handleStandardFormatChange}
                      items={formatItems}
                    />
                    <Field
                      label={locale.RulesOfTournament.FinalFormat}
                      variant="select"
                      value={rules.finalsFormat}
                      themeClasses={themeClasses}
                      icon={Trophy}
                      onChange={handleFinalsFormatChange}
                      items={formatItems}
                    />
                    <Field
                      label={`${locale.RulesOfTournament.Rounds} (1-5)`}
                      value={rules.rounds}
                      icon={Trophy}
                      themeClasses={themeClasses}
                      isNumber={true}
                      onChange={handleRoundsChange}
                    />
                    <Field
                      label={locale.RulesOfTournament.Time}
                      variant="select"
                      value={rules.duration}
                      themeClasses={themeClasses}
                      icon={Timer}
                      items={durationItems}
                      onChange={handleDurationChange}
                    />
                    <Field
                      label={locale.RulesOfTournament.Stage}
                      variant="combobox"
                      value={stage}
                      themeClasses={themeClasses}
                      icon={Map}
                      items={[
                        {
                          label: locale.RulesOfTournament.ListStages.Any,
                          value: "Any",
                        },
                        {
                          label: locale.RulesOfTournament.ListStages.Random,
                          value: "Random",
                        },
                        {
                          label: locale.RulesOfTournament.ListStages.Selected,
                          value: "Selected",
                        },
                        {
                          label: locale.RulesOfTournament.ListStages.Repeat,
                          value: "Repeat",
                        },
                      ]}
                      onChange={handleStageChange}
                    />
                  </div>
                </div>
              ) : tab === "logo" ? (
                <div className="flex flex-col space-y-4">
                  <div className="flex gap-4 items-start">
                    <div className={`w-24 h-24 rounded-2xl border-2 border-dashed flex items-center justify-center overflow-hidden shrink-0  ${themeClasses.divider}`}>
                      {previewLogo ? (
                        <img
                          src={previewLogo}
                          className="w-full h-full object-cover"
                          alt="Logo"
                        />
                      ) : (
                        <ImageIcon size={24} className="text-slate-500/20" />
                      )}
                    </div>
                    <Field
                      label={locale.ConfigurationLogo.UrlImageLabel}
                      icon={Globe}
                      value={urlLogoTournament}
                      onChange={(value) =>
                        updateConfig("tools", {
                          notificationSystem: {
                            logo: { img: value },
                          },
                        })
                      }
                      themeClasses={themeClasses}
                    />
                  </div>
                  
                </div>
              ) : (
                <div className="flex flex-col h-full min-h-0 space-y-4">
                  <div className="grid grid-cols-1 gap-y-2">
                      <Field
                        variant="select"
                        label={locale.LobbyLiveBroadcast.RegionLabel}
                        icon={Globe}
                        themeClasses={themeClasses}
                        value={streamLobby.area}
                        onChange={(value) =>
                          updateConfig("tools", {
                            notificationSystem: {
                              stream: { area: value },
                            },
                          })
                        }
                        items={[
                          {
                            label: locale.LobbyLiveBroadcast.ListRegions.Any,
                            value: "Any",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.ListRegions.Europe,
                            value: "Europe",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.ListRegions.Asia,
                            value: "Asia",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.ListRegions.NorthAmerica,
                            value: "North America",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.ListRegions.SouthAmerica,
                            value: "South America",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.ListRegions.Africa,
                            value: "Africa",
                          },
                        ]}
                      />
                      <Field
                        variant="select"
                        icon={Zap}
                        label={locale.LobbyLiveBroadcast.TypeConnection.Label}
                        themeClasses={themeClasses}
                        value={streamLobby.conn}
                        onChange={(value) =>
                          updateConfig("tools", {
                            notificationSystem: {
                              stream: { conn: value },
                            },
                          })
                        }
                        items={[
                          {
                            label: locale.LobbyLiveBroadcast.TypeConnection.Any,
                            value: "Any",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.TypeConnection.Lan,
                            value: "LAN",
                          },
                        ]}
                      />
                      <Field
                          variant="select"
                          icon={Cpu}
                          label={locale.LobbyLiveBroadcast.CrossplatformLabel}
                          themeClasses={themeClasses}
                          value={streamLobby.crossplatform}
                          onChange={(value) => {
                            const boolValue = value === "true";
                            updateConfig("tools", {
                              notificationSystem: {
                                stream: {
                                  crossplatform: boolValue,
                                },
                              },
                            });
                          }}
                          items={[
                          {
                            label: locale.LobbyLiveBroadcast.ListCrossplatform.Yes,
                            value: "true",
                          },
                          {
                            label: locale.LobbyLiveBroadcast.ListCrossplatform.No,
                            value: "false",
                          },
                        ]}
                        />
                        <Field
                          icon={Key}
                          label={locale.LobbyLiveBroadcast.AccessCodeLabel}
                          themeClasses={themeClasses}
                          value={passcode}
                          onChange={(value) =>
                            updateConfig("tools", {
                              notificationSystem: {
                                stream: { passcode: value },
                              },
                            })
                          }
                        />
                    </div>
                
                  <Field
                      icon={Globe}
                      label={locale.LobbyLiveBroadcast.LinkToLobbyLabel}
                      themeClasses={themeClasses}
                      value={linkToLobby}
                      onChange={(value) =>
                        updateConfig("tools", {
                          notificationSystem: {
                            stream: { linkToLobby: value },
                          },
                        })
                      }
                    />
                </div>
              )
            }
          </TabbedSection>
        </div>

        {/* Column 3: debug / slot / URL / game */}
        <div className="xl:col-span-3 flex flex-col h-full min-h-0 gap-4">
          <div className="space-y-2">
          <ToggleSwitch
            label={
              <>
                {locale.DebugModeSwitchLabel}
                <HotkeyHint
                  actionId="notificationsDebugMode"
                  hint={locale.DebugModeHint}
                  themeClasses={themeClasses}
                />
              </>
            }
            icon={Bug}
            checked={debugMode}
            color="amber"
            compact
            disabled={isStartedSending}
            themeClasses={themeClasses}
            onChange={handleDebugModeChange}
          />

          <div className="space-y-2">
            <Field
              variant="multiselect"
              single
              label={
                <>
                  {locale.SlotLabel}
                  <HotkeyHint
                    actionId="notificationNextSlot"
                    hint={locale.SlotHint}
                    themeClasses={themeClasses}
                  />
                </>
              }
              icon={Boxes}
              disabled={isStartedSending}
              value={[String(activeNotificationSlot)]}
              onChange={(values) => {
                if (isStartedSending) return;
                selectNotificationSlot?.(Number(values?.[0] ?? 0));
              }}
              items={notificationSlotItems}
              locale={locale}
              themeClasses={themeClasses}
              height="1.9rem"
              maxVisible={5}
              renderItem={(item) => (
                <span className="flex items-center gap-2 min-w-0 flex-1">
                  <span className="truncate flex-1 min-w-0">{item.label}</span>
                  <span
                    role="button"
                    tabIndex={0}
                    title={locale.RenameSlotTitle}
                    onMouseDown={(event) => event.stopPropagation()}
                    onClick={(event) => {
                      event.stopPropagation();
                      if (!isStartedSending) {
                        setSlotRename({ open: true, index: Number(item.value) });
                      }
                    }}
                    className={`shrink-0 p-1 rounded ${isStartedSending ? "opacity-30 cursor-not-allowed" : "hover:bg-white/10 cursor-pointer"}`}
                  >
                    <Pencil size={12} />
                  </span>
                  <span
                    role="button"
                    tabIndex={0}
                    title={locale.ResetSlotTitle}
                    onMouseDown={(event) => event.stopPropagation()}
                    onClick={(event) => {
                      event.stopPropagation();
                      if (!isStartedSending) {
                        setSlotReset({ open: true, index: Number(item.value) });
                      }
                    }}
                    className={`shrink-0 p-1 rounded text-red-400 ${isStartedSending ? "opacity-30 cursor-not-allowed" : "hover:bg-red-500/10 cursor-pointer"}`}
                  >
                    <RotateCcw size={12} />
                  </span>
                </span>
              )}
            />
  
            <Field
              label={locale.UrlToTournamentLabel + "*"}
              witdh="320"
              dataHint="notifications-url"
              icon={Globe}
              value={urlToTournament}
              onChange={handleTournamentUrlChange}
              disabled={isStartedSending}
              themeClasses={themeClasses}
            />
  
            <Field
              variant="select"
              label={
                <>
                  {locale.DefaultLocaleLabel}
                  <HelpHint
                    hint={locale.DefaultLocaleHint}
                    themeClasses={themeClasses}
                  />
                </>
              }
              icon={Languages}
              value={defaultLocale}
              onChange={handleDefaultLocaleChange}
              items={locales}
              disabled={isStartedSending}
              themeClasses={themeClasses}
            />
  
            {gameIdFieldVisible && (
              <Field
                variant="select"
                label={locale.GenreOrGameLabel + "*"}
                icon={Search}
                value={gameName}
                onChange={(value) =>
                  updateConfig("tools", {
                    notificationSystem: {
                      game: { name: value },
                    },
                  })
                }
                items={listGames}
                themeClasses={themeClasses}
              />
            )}
          </div>
          </div>

          <div className="mt-auto flex flex-col items-end gap-3">
            {isStartedSending && report.isOpen && report.hidden && (
              <div className="relative">
                <button
                  type="button"
                  onClick={() =>
                    setReport((prev) => ({ ...prev, hidden: false }))
                  }
                  title={locale.MonitoringSystem.ShowMonitor}
                  aria-label={locale.MonitoringSystem.ShowMonitor}
                  className="flex h-11 w-11 items-center justify-center rounded-2xl bg-blue-600 text-white shadow-xl transition-colors hover:bg-blue-500 active:scale-95"
                >
                  <Monitor size={20} />
                </button>
                {declineCount > 0 && (
                  <span
                    title={locale.MonitoringSystem.DeclineBadgeHint}
                    className="absolute -right-1.5 -top-1.5 flex min-h-5 min-w-5 items-center justify-center rounded-full bg-red-600 px-1 text-[10px] font-black text-white shadow-lg"
                  >
                    {declineCount > 10 ? "10+" : declineCount}
                  </span>
                )}
              </div>
            )}
            <NotificationButton
              isStartedSending={isStartedSending}
              debugMode={debugMode}
              theme={theme}
              locale={locale}
              deliveryLabel={deliveryLabel}
              isReadyToStart={isReadyToStart}
              isProcessing={isProcessing}
              handleStartedSendingToggle={handleToggleSending}
              onDisabledClick={
                !isStartedSending && !isProcessing ? showStartHint : undefined
              }
              getButtonStyle={getButtonStyle}
            />
          </div>
        </div>
      </div>

      <StartHint hint={startHint} onClose={closeStartHint} theme={theme} />

      <PromptModal
        isOpen={slotRename.open}
        onClose={() => setSlotRename({ open: false, index: null })}
        onConfirm={handleRenameSlot}
        title={locale.RenameSlotModalTitle}
        label={locale.SlotNameLabel}
        defaultValue={
          slotRename.index === null ? "" : slotDisplayName(slotRename.index)
        }
        confirmLabel={locale.SaveButton}
        validate={(value) => (value.trim() ? null : locale.NameCannotBeEmpty)}
        resetValue={
          slotRename.index === null
            ? undefined
            : `${locale.SlotLabel} ${slotRename.index + 1}`
        }
        resetLabel={locale.ResetSlotNameButton}
        icon={Pencil}
        iconColor="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={slotReset.open}
        onClose={() => setSlotReset({ open: false, index: null })}
        onConfirm={handleResetSlot}
        title={locale.ResetSlotModalTitle}
        message={(() => {
          const parts = locale.ResetSlotModalMessage.split("%v");
          const index = slotReset.index ?? 0;
          const name = slotDisplayName(index);
          return (
            <>
              {parts[0]}
              <span className="text-red-500 font-black italic">{name}</span>
              {parts[1]}
            </>
          );
        })()}
        confirmLabel={locale.ResetSlotConfirmButton}
        icon={RotateCcw}
        iconColor="red"
        iconColorClass="text-red-500"
        danger
        theme={theme}
        themeClasses={themeClasses}
      />

      <ConfirmModal
        isOpen={challongeWarning.open}
        onClose={() => setChallongeWarning({ open: false })}
        onConfirm={() => {
          setChallongeWarning({ open: false });
          handleStartedSendingToggle();
        }}
        title={locale.Mailing.ChallongeWarningTitle}
        message={locale.Mailing.ChallongeWarningMessage}
        confirmLabel={locale.Mailing.ChallongeWarningConfirm}
        icon={AlertTriangle}
        iconColor="amber"
        iconColorClass="text-amber-500"
        borderClass="bg-amber-500/10 border-amber-500/20"
        textClass={theme === "dark" ? "text-slate-300" : "text-slate-600"}
        danger={false}
        confirmTone="amber"
        theme={theme}
        themeClasses={themeClasses}
      />

      <ValidationModal
        isOpen={validationAlert.isOpen}
        onClose={() => setValidationAlert({ isOpen: false, message: "" })}
        message={validationAlert.message}
        theme={theme}
        locale={localeValidation}
        themeClasses={themeClasses}
      />
    </PanelTemplate>
  );
};

export default NotificationSystemPlate;
