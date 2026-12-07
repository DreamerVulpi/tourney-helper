import { create } from 'zustand';
import type {
  Settings,
  WidgetsCfg,
  Authorizations,
  AuthFlags,
  ToolsCfg,
} from "../types/index.ts";
import { SERVICE_STATUS } from '../utils/listStatus.js';

type Updater<T> = T | null | ((prev: T | null) => T | null);

interface AppState {
  // UI
  theme: string;
  lang: string;
  activeTab: string;
  activeModal: string | null;
  activeAuthorizationSettings: string | null;
  activeSlotIndex: number | null;
  activeCategoryIntegration: string;
  categorySelectionIntegration: Record<string, { platform: string | null; slotIndex: number | null}>;

  // Initialization
  isLoaded: boolean;

  // Local server URLs (unique per application instance)
  oauthBaseUrl: string;
  widgetBaseUrl: string;

  // Profile
  activeProfile: string;

  // Side panel
  sidePanelCollapsed: boolean;
  isSidePanelHovered: boolean;

  // Statuses
  statusNotificationSystem: string;
  statusDatabase: string;
  statusWidgetBracket: string;
  statusWidgetScoreboard: string;
  statusWidgetElectronicQueue: string;

  // Selection
  activeTournamentPlatform: string;
  activeDeliveryMethod: string;
  selectedGame: string;

  // Configs
  settings: Settings | null;
  widgets: WidgetsCfg | null;
  tools: ToolsCfg | null;
  authorizations: Authorizations | null;
  authFlags: AuthFlags;
  selectionsHydrated: boolean;

  // Actions
  setIsLoaded: (v: boolean) => void;
  setTheme: (t: string) => void;
  setLang: (l: string) => void;
  setActiveTab: (tab: string) => void;
  setActiveModal: (m: string | null) => void;
  setActiveAuthorizationSettings: (s: string | null) => void;
  setActiveSlotIndex: (i: number | null) => void;
  setActiveCategoryIntegration: (id: string) => void;
  setCategorySelectionIntegration: (
    categoryId: string,
    selection: { platform: string | null; slotIndex: number | null }
  ) => void;

  setActiveProfile: (p: string) => void;

  setOAuthBaseUrl: (url: string) => void;
  setWidgetBaseUrl: (url: string) => void;

  setSidePanelCollapsed: (v: boolean) => void;
  setIsSidePanelHovered: (v: boolean) => void;

  setStatusNotificationSystem: (s: string) => void;
  setStatusDatabase: (s: string) => void;
  setStatusWidgetBracket: (s: string) => void;
  setStatusWidgetScoreboard: (s: string) => void;
  setStatusWidgetElectronicQueue: (s: string) => void;

  setActiveTournamentPlatform: (p: string) => void;
  setActiveDeliveryMethod: (m: string) => void;
  setSelectedGame: (g: string) => void;

  setSettings: (v: Updater<Settings>) => void;
  setWidgets: (v: Updater<WidgetsCfg>) => void;
  setAuthorizations: (v: Updater<Authorizations>) => void;
  setAuthFlags: (v: AuthFlags | ((prev: AuthFlags) => AuthFlags)) => void;

  toggleAuthorizationSettings: (s: string | null) => void;
  setTools: (v: Updater<ToolsCfg>) => void;

  
  // Integrations selections
  setSelectionsHydrated: (v: boolean) => void;
}

const defaultAuthFlags: AuthFlags = {
  startgg: false,
  challonge: false,
  discord: false,
  telegram: false,
};

export const useAppStore = create<AppState>((set) => ({
  // UI
  theme: 'dark',
  lang: 'EN',
  activeTab: 'notifications',
  activeModal: null,
  activeAuthorizationSettings: null,
  activeSlotIndex: null,
  activeCategoryIntegration: "tournament",
  categorySelectionIntegration: {},

  // Initialization
  isLoaded: false,

  // Profile
  activeProfile: '',

  // Local server URLs
  oauthBaseUrl: '',
  widgetBaseUrl: '',

  // Side panel
  sidePanelCollapsed: false,
  isSidePanelHovered: false,

  // Statuses
  statusNotificationSystem: SERVICE_STATUS.OFF,
  statusDatabase: SERVICE_STATUS.RUNNING,
  statusWidgetBracket: SERVICE_STATUS.OFF,
  statusWidgetScoreboard: SERVICE_STATUS.OFF,
  statusWidgetElectronicQueue: SERVICE_STATUS.OFF,

  // Selection
  activeTournamentPlatform: '',
  activeDeliveryMethod: '',
  selectedGame: 'Tekken8',

  // Configs
  settings:       {} as Settings,
  widgets:        {} as WidgetsCfg,
  tools: {
    notificationSystem: {
      urlToTournament: "",
      rules: { standardFormat: "FT2", finalsFormat: "FT3", rounds: 3, duration: 60, stage: "Random" },
      stream: { area: "Any", language: "EN", conn: "Wired", crossplatform: false, passcode: "0000", linkToLobby: "" },
      logo: { img: "" },
      tournamentSlug: "",
      bracketID: "",
      game: { name: "tekken" },
    },
  },
  authorizations: {} as Authorizations,
  authFlags:      defaultAuthFlags,
  selectionsHydrated: false,

  // Actions
  setIsLoaded: (isLoaded) => set({ isLoaded }),
  setTheme: (theme) => set({ theme }),
  setLang: (lang) => set({ lang }),
  setActiveTab: (activeTab) => set({ activeTab }),
  setActiveModal: (activeModal) => set({ activeModal }),
  setActiveCategoryIntegration: (id) => set({ activeCategoryIntegration: id }),
  setCategorySelectionIntegration: (categoryId, selection) =>
    set((state) => ({
      categorySelectionIntegration: {
        ...(state.categorySelectionIntegration || {}),
        [categoryId]: selection,
      },
  })),

  setActiveAuthorizationSettings: (activeAuthorizationSettings) =>
    set({ activeAuthorizationSettings, activeSlotIndex: null }),

  setActiveSlotIndex: (activeSlotIndex) => set({ activeSlotIndex }),

  toggleAuthorizationSettings: (id) =>
    set((state) => ({
      activeAuthorizationSettings:
        state.activeAuthorizationSettings === id ? null : id,
      activeSlotIndex: null,
    })),

  setActiveProfile: (activeProfile) => set({ activeProfile }),

  setOAuthBaseUrl: (oauthBaseUrl) => set({ oauthBaseUrl }),
  setWidgetBaseUrl: (widgetBaseUrl) => set({ widgetBaseUrl }),

  setSidePanelCollapsed: (sidePanelCollapsed) => set({ sidePanelCollapsed }),
  setIsSidePanelHovered: (isSidePanelHovered) => set({ isSidePanelHovered }),

  setStatusNotificationSystem: (statusNotificationSystem) =>
    set({ statusNotificationSystem }),
  setStatusDatabase: (statusDatabase) => set({ statusDatabase }),
  setStatusWidgetBracket: (statusWidgetBracket) =>
    set({ statusWidgetBracket }),
  setStatusWidgetScoreboard: ( statusWidgetScoreboard ) =>
    set({ statusWidgetScoreboard}),
  setStatusWidgetElectronicQueue: (statusWidgetElectronicQueue) =>
    set({ statusWidgetElectronicQueue }),
  setActiveTournamentPlatform: (activeTournamentPlatform) =>
    set({ activeTournamentPlatform }),
  setActiveDeliveryMethod: (activeDeliveryMethod) =>
    set({ activeDeliveryMethod }),
  setSelectedGame: (selectedGame) => set({ selectedGame }),

  setSettings: (v) =>
    set((state) => ({
      settings: typeof v === 'function' ? v(state.settings) : v,
    })),
  setWidgets: (v) =>
    set((state) => ({
      widgets: typeof v === 'function' ? v(state.widgets) : v,
    })),
  setAuthorizations: (v) =>
    set((state) => ({
      authorizations: typeof v === 'function' ? v(state.authorizations) : v,
    })),
  setAuthFlags: (v) =>
    set((state) => ({
      authFlags: typeof v === 'function' ? v(state.authFlags) : v,
    })),
  setTools: (v) =>
    set((state) => ({
      tools: typeof v === 'function' ? v(state.tools) : v,
    })),  

  setSelectionsHydrated: (selectionsHydrated) => set({selectionsHydrated}),
}));