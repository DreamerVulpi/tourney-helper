import "./App.css";

import { useState, useEffect, useRef } from "react";

import HeaderPlate from "./pages/HeaderPlate.jsx";
import SidePanel from "./pages/SidePanel.jsx";
import NotificationSystemPanel from "./pages/NotificationSystemPanel.jsx";
import DatabasePanel from "./pages/DatabasePanel.jsx";
import WidgetBracketPanel from "./pages/WidgetBracketPanel.jsx";
import WidgetScoreboardPanel from "./pages/WidgetScoreboardPanel.jsx";
import WidgetElectronicQueue from "./pages/WidgetElectronicQueue.jsx";
import LoggerPlate from "./pages/LoggerPlate.jsx";


import { useScale } from "./hooks/App/useScale.jsx";
import { useLocale } from "./hooks/App/useLocale.jsx";
import { useAppInit } from "./hooks/App/useAppInit.jsx"
import { useAutoSave } from "./hooks/App/useAutoSave.jsx";
import { useConfigUpdater } from "./hooks/App/useConfigUpdater.jsx";
import { getThemeClasses } from "./utils/themeClasses.jsx";
import { useThemeClasses } from "./hooks/App/useThemeClasses";
import { useCheckUpdate } from "./hooks/App/useCheckUpdate.jsx";
import { useAuthEvents } from "./hooks/App/useAuthEvents.jsx";
import { useHotkeyAction, useHotkeysEngine } from "./hooks/App/useHotkeys.jsx";
import {
  InstallUpdate,
  GetPendingPanelPasswords,
  AcknowledgePendingPanelPasswords,
} from "../wailsjs/go/application/App.js";
import { EventsOn, EventsOff } from "../wailsjs/runtime/runtime.js"
import { useBracketFlagsSync } from "./hooks/App/useBracketFlagsSync.jsx";
import { useAppStore } from "./store/useAppStore"
import IntegrationsPanel from "./pages/IntegrationsPanel.jsx";
import ProfilesPanel from "./pages/ProfilesPanel.jsx";
import SettingsPanel from "./pages/SettingsPanel.jsx";
import { useToolsLocked } from "./hooks/App/useToolsLocked.jsx";
import WindowTitleBar from "./components/WindowTitleBar.jsx";
import PanelPasswordsModal from "./components/modals/PanelPasswordsModal.jsx";
import LogToasts from "./components/LogToasts.jsx";

const App = () => {
  // ---- UI ----
  const { locale }     = useLocale();
  const activeTab      = useAppStore((s) => s.activeTab);
  const setActiveModal = useAppStore((s) => s.setActiveModal);

  // ---- Configs ----
  const settings      = useAppStore((s) => s.settings);
  const hideLogsWindow =
    settings?.HideLogsWindow ?? settings?.hideLogsWindow ?? false;

  // Scale UI
  const scale = useScale();
  const isLoaded = useAppStore((s) => s.isLoaded);

  const {
    debouncedSaveSettings,
    debouncedSaveWidgets,
    debouncedSaveAuthorizations,
    debouncedSaveTools,
  } = useAutoSave();

  const {
    updateConfig,
    selectWidgetSlot,
    renameWidgetSlot,
    resetWidgetSlot,
    selectNotificationSlot,
    renameNotificationSlot,
    resetNotificationSlot,
  } = useConfigUpdater({
    isLoaded,
    debouncedSaveSettings,
    debouncedSaveWidgets,
    debouncedSaveAuthorizations,
    debouncedSaveTools,
  });

  useEffect(() => {
    const flushPendingSaves = () => {
      debouncedSaveSettings.flush?.();
      debouncedSaveWidgets.flush?.();
      debouncedSaveAuthorizations.flush?.();
      debouncedSaveTools.flush?.();
    };

    window.addEventListener("beforeunload", flushPendingSaves);
    window.addEventListener("pagehide", flushPendingSaves);
    return () => {
      flushPendingSaves();
      window.removeEventListener("beforeunload", flushPendingSaves);
      window.removeEventListener("pagehide", flushPendingSaves);
    };
  }, [
    debouncedSaveSettings,
    debouncedSaveWidgets,
    debouncedSaveAuthorizations,
    debouncedSaveTools,
  ]);

  useAuthEvents();
  useBracketFlagsSync();
  useHotkeysEngine();

  const toolsLocked = useToolsLocked();
  const setActiveTab = useAppStore((s) => s.setActiveTab);

  useHotkeyAction("pageNotifications", () => setActiveTab("notifications"));
  useHotkeyAction("pageDatabase", () => setActiveTab("dbPlayers"));
  useHotkeyAction("pageWidgetBracket", () => setActiveTab("widgetBracket"));
  useHotkeyAction("pageWidgetScoreboard", () => setActiveTab("widgetScoreboard"));
  useHotkeyAction("pageWidgetElectronicQueue", () =>
    setActiveTab("widgetElectronicQueue"),
  );
  useHotkeyAction("pageIntegrations", () => setActiveTab("integrations"));
  useHotkeyAction("pageProfiles", () => setActiveTab("profiles"), !toolsLocked);
  useHotkeyAction("pageSettings", () => setActiveTab("settings"));
  useHotkeyAction("toggleLogsWindow", () => {
    updateConfig("settings", { HideLogsWindow: !hideLogsWindow });
  });

  useEffect(() => {
    if (toolsLocked && activeTab === "profiles") {
      setActiveTab("notifications");
    }
  }, [toolsLocked, activeTab, setActiveTab]);

  // Initialization application
  useAppInit({
    locale
  });
  

  // System variables

  // Status of the messaging system
  const [isProcessingNS, setIsProcessing] = useState(false);
  const [isProcessingWB, setIsProcessingWB] = useState(false);
  const [isProcessingWS, setIsProcessingWS] = useState(false);
  const [isProcessingWEQ, setIsProcessingWEQ] = useState(false);
  
  // Detail description components for Light/Dark themes 
  const themeClasses = useThemeClasses(getThemeClasses);
  // State for modal "Monitoring"
  const [report, setReport] = useState({ isOpen: false, hidden: false });


  // Status of projects
  const [isMailingRunning, setIsMailingRunning] = useState(false);
  const [isWidgetBracketRunning, setIsWidgetBracketRunning] = useState(false);
  const [isWidgetScoreboardRunning, setIsWidgetScoreboardRunning] = useState(false);
  const [isWidgetElectronicQueueRunning, setIsWidgetElectronicQueueRunning] = useState(false);

  const [pendingPanelPasswords, setPendingPanelPasswords] = useState([]);

  useEffect(() => {
    if (!isLoaded) return;
    let cancelled = false;
    GetPendingPanelPasswords()
      .then((passwords) => {
        if (!cancelled && Array.isArray(passwords) && passwords.length > 0) {
          setPendingPanelPasswords(passwords);
        }
      })
      .catch((err) => {
        console.error("[panel security] pending passwords load failed:", err);
      });
    return () => {
      cancelled = true;
    };
  }, [isLoaded]);

  const closePendingPanelPasswords = () => {
    setPendingPanelPasswords([]);
    AcknowledgePendingPanelPasswords().catch((err) => {
      console.error("[panel security] acknowledge failed:", err);
    });
  };

  // Statement for update modal window
  const { updateInfo, check } = useCheckUpdate();
  const [updateProgressOpen, setUpdateProgressOpen] = useState(false);
  const [updateStatus, setUpdateStatus] = useState("idle");
  const [updateMessage, setUpdateMessage] = useState("");
  const [updateProgress, setUpdateProgress] = useState(0);

  const handleInstallUpdate = async () => {
    setUpdateStatus("loading");
    setUpdateProgress(0);
    setUpdateMessage(
      locale.ProgressModal.Download
    );
    setUpdateProgressOpen(true);

    try {
      await InstallUpdate();
    } catch (err) {
      const errorText =
        err?.message ||
        err?.toString() ||
        "Unknown error";

      setUpdateStatus("error");
      setUpdateMessage(
        `${locale.ProgressModal.Error} ${errorText}`
      );
    }
  };

  const [urlValidationWidgetBracket, setURLValidationWidgetBracket] = useState({
      valid: null,
      platform: '',
  });


  useEffect(() => {
      if (!settings) return;
      if (settings?.CheckUpdatesOnStartUp) {
          check().catch(console.error);
      }
  }, [check, settings?.IgnoredVersion]);

  useEffect(() => {
      if (!settings) return;
      if (!updateInfo?.Available) return;

      if (settings.IgnoredVersion === updateInfo.Latest.Version) return;
      if (!settings.CheckUpdatesOnStartUp) return;

      const timer = setTimeout(() => {
          setActiveModal("update");
      }, 1000);

      return () => clearTimeout(timer);
  }, [updateInfo, settings?.IgnoredVersion, settings?.CheckUpdatesOnStartUp]);

  useEffect(() => {
    const unsubscribe = EventsOn(
      "update-download-progress",
      (downloaded, total) => {
        if (!total || total <= 0) {
          return;
        }

        const progress = Math.round((downloaded / total) * 100);

        setUpdateProgress(progress);
      }
    );

    return () => {
      EventsOff("update-download-progress");
    };
  }, []);

  useEffect(() => {
    EventsOn("update-status", (status) => {
      switch (status) {
        case "extracting":
          setUpdateStatus("loading");
          setUpdateMessage(locale.ProgressModal.Extract);
          break;

        case "installing":
          setUpdateStatus("loading");
          setUpdateMessage(locale.ProgressModal.Install);
          break;

        case "restarting":
          setUpdateStatus("loading");
          setUpdateMessage(locale.ProgressModal.Restart);
          break;
      }
    });

    return () => {
      EventsOff("update-status");
    };
  }, [locale]);

  const iframeRef_WidgetBracket = useRef(null);
  const iframeRef_WidgetScoreboard = useRef(null);

  useEffect(() => {
    EventsOn("widgets:config-changed", (widgets) => {
      if (widgets) {
        useAppStore.getState().setWidgets(widgets);
      }
    });

    return () => {
      EventsOff("widgets:config-changed");
    };
  }, []);

  return (
    <div className={`flex flex-col h-screen min-w-[80rem] max-w-full overflow-hidden transition-colors duration-300 ${themeClasses.app}`}>
      <WindowTitleBar/>
      <div className="flex-1 min-h-0 overflow-hidden">
        {!locale ? (
          <div className="h-full w-full bg-[#050505] flex flex-col items-center justify-center gap-4">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
            <span className="font-mono text-xs text-slate-400">
              Loading localization...
            </span>
          </div>
        ) : (
          <div className="grid grid-cols-[auto_1fr] grid-rows-[4rem_1fr] h-full w-full overflow-hidden">
            <div className="row-span-2 min-h-0">
              <SidePanel
                locale={locale.SidePanel}
                updateConfig={updateConfig}
              />
            </div>
            <HeaderPlate
              locale={locale.HeaderPanel}
              updateConfig={updateConfig}
              integrationsLocked={
                activeTab === "notifications" &&
                (isMailingRunning || isProcessingNS)
              }
              updateInfo={updateInfo}
              check={check}
              handleInstallUpdate={handleInstallUpdate}
              updateProgressOpen={updateProgressOpen}
              updateStatus={updateStatus}
              updateMessage={updateMessage}
              updateProgress={updateProgress}
              setUpdateProgressOpen={setUpdateProgressOpen}
              setUpdateMessage={setUpdateMessage}
              setUpdateProgress={setUpdateProgress}
            />

            {/* MainWindow */}
            <div className="flex flex-col min-w-0 min-h-0 overflow-hidden">
              <main className="flex-1 overflow-y-auto p-8 relative">
                {activeTab === "notifications" && (
                  <NotificationSystemPanel
                    locale={locale.NotificationSystemPanel}
                    localeValidation={locale.ValidationAlertModal}
                    updateConfig={updateConfig}
                    isStartedSending={isMailingRunning}
                    setIsStartedSending={setIsMailingRunning}
                    isProcessing={isProcessingNS}
                    setIsProcessing={setIsProcessing}
                    report={report}
                    setReport={setReport}
                    selectNotificationSlot={selectNotificationSlot}
                    renameNotificationSlot={renameNotificationSlot}
                    resetNotificationSlot={resetNotificationSlot}
                  />
                )}

                {activeTab === "dbPlayers" && (
                  <DatabasePanel
                    locale={locale.DatabasePanel}
                    scoreboardLocale={locale.WidgetScoreboardPanel}
                    updateConfig={updateConfig}
                  />
                )}
                <div
                  className={
                    activeTab === "widgetBracket" ? "contents" : "hidden"
                  }
                >
                  <WidgetBracketPanel
                    locale={locale.WidgetBracketPanel}
                    updateConfig={updateConfig}
                    selectWidgetSlot={selectWidgetSlot}
                    renameWidgetSlot={renameWidgetSlot}
                    resetWidgetSlot={resetWidgetSlot}
                    isProcessing={isProcessingWB}
                    setIsProcessingWB={setIsProcessingWB}
                    isWidgetBracketRunning={isWidgetBracketRunning}
                    setIsWidgetBracketRunning={setIsWidgetBracketRunning}
                    iframeRef_WidgetBracket={iframeRef_WidgetBracket}
                    urlValidation={urlValidationWidgetBracket}
                    setURLValidation={setURLValidationWidgetBracket}
                  />
                </div>

                {activeTab === "integrations" && (
                  <IntegrationsPanel
                    locale={locale.IntegrationsPanel}
                    updateConfig={updateConfig}
                    debouncedSaveAuthorizations={debouncedSaveAuthorizations}
                  />
                )}
                {activeTab === "profiles" && (
                  <ProfilesPanel
                    locale={locale.ProfilesPanel}
                    updateConfig={updateConfig}
                  />
                )}
                {activeTab === "settings" && (
                  <SettingsPanel
                    locale={locale.SettingsPanel}
                    scoreboardLocale={locale.WidgetScoreboardPanel}
                    selectWidgetSlot={selectWidgetSlot}
                    renameWidgetSlot={renameWidgetSlot}
                    resetWidgetSlot={resetWidgetSlot}
                    updateConfig={updateConfig}
                  />
                )}

                
                <div
                  className={
                    activeTab === "widgetScoreboard" ? "contents" : "hidden"
                  }
                >
                  <WidgetScoreboardPanel
                    locale={locale.WidgetScoreboardPanel}
                    pickerLocale={locale.WidgetElectronicQueuePanel}
                    isActive={activeTab === "widgetScoreboard"}
                    updateConfig={updateConfig}
                    selectWidgetSlot={selectWidgetSlot}
                    renameWidgetSlot={renameWidgetSlot}
                    resetWidgetSlot={resetWidgetSlot}
                    isProcessing={isProcessingWS}
                    setIsProcessingWS={setIsProcessingWS}
                    isWidgetScoreboardRunning={isWidgetScoreboardRunning}
                    setIsWidgetScoreboardRunning={setIsWidgetScoreboardRunning}
                    iframeRef_WidgetScoreboard={iframeRef_WidgetScoreboard}
                  />
                </div>

                <div
                  className={
                    activeTab === "widgetElectronicQueue"
                      ? "contents"
                      : "hidden"
                  }
                >
                  <WidgetElectronicQueue
                    locale={locale.WidgetElectronicQueuePanel}
                    updateConfig={updateConfig}
                    isProcessing={isProcessingWEQ}
                    setIsProcessingWEQ={setIsProcessingWEQ}
                    isWidgetElectronicQueueRunning={isWidgetElectronicQueueRunning}
                    setIsWidgetElectronicQueueRunning={setIsWidgetElectronicQueueRunning}
                  />
                </div>
              </main>

              {!hideLogsWindow && (
                <LoggerPlate
                  locale={locale.LogPanel}
                />
              )}
            </div>
          </div>
        )}
      </div>

      <PanelPasswordsModal
        isOpen={pendingPanelPasswords.length > 0}
        passwords={pendingPanelPasswords}
        locale={locale?.SettingsPanel}
        themeClasses={themeClasses}
        onClose={closePendingPanelPasswords}
      />
      {locale && (
        <LogToasts enabled={hideLogsWindow} locale={locale.LogPanel} />
      )}
      </div>
  );
};

export default App;
