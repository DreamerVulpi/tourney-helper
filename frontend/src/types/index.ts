export interface Hotkeys {
  [actionId: string]: string;
}

export interface DatabaseFilterState {
  Game?: string;
  Team?: string;
  TeamType?: string;
  Status?: number;
  Active?: string;
  SearchFields?: string[];
  Integrations?: string[];
}

export interface DatabaseFilters {
  Players?: DatabaseFilterState;
  Teams?: DatabaseFilterState;
  Notifications?: DatabaseFilterState;
}

export interface Settings {
  Language: string;
  Theme: string;
  CheckUpdatesOnStartUp: boolean;
  IgnoredVersion: string;
  SidePanelCollapsed: boolean;
  DebugMode: boolean;
  UiScale: number;
  FormatOffset: number;
  HideLogsWindow: boolean;
  DisableHotkeys: boolean;
  MatchFormatMode: string;
  BracketWidgetLanguage: string;
  Hotkeys: Hotkeys;
  DatabaseFilters?: DatabaseFilters;
}

export interface WidgetBracket {
  urlToTournament: string;
  bracketId: string;
  theme: string;
  clearBackground: boolean;
  hideStages: boolean;
  bracketMode: string;
  scale: number;
  autoRefresh: boolean;
  showMatchIdentifier: boolean;
  clientId: string | null;
}

export interface ScoreboardSide {
  teamTag: string;
  name: string;
  resetIcon: string;
  resetIconData: string;
  resetIconScale: number;
  logoPath: string;
  flag: string;
  plateImage: string;
  points: number;
  scoreOffsetX: number;
  scoreOffsetY: number;
  scoreFontSize: number;
  showLogo: boolean;
  showFlag: boolean;
  showReset: boolean;
}

export interface WidgetScoreboard {
  theme: string;
  titleMatch: string;
  fontFamily: string;
  fontWeight: number;
  fontItalic: boolean;
  fontUppercase: boolean;
  mainFontSize: number;
  hideLogos: boolean;
  hideFlags: boolean;
  scale: number;
  sideGap: number;
  sideWidth: number;
  plateMode: string;
  format: string;
  hidden: boolean;
  showAnimation: string;
  hideAnimation: string;
  scoreAnimation: string;
  showAnimationDuration: number;
  hideAnimationDuration: number;
  scoreAnimationDuration: number;
  elementShadow: boolean;
  textShadow: boolean;
  textStroke: boolean;
  textStrokeColor: string;
  textStrokeWidth: number;
  titleOffsetY: number;
  sideOffsetY: number;
  syncWithQueue: boolean;
  previewMode: string;
  previewResolution: string;
  formatOffset: number;
  titlePlateImage: string;
  formatPlateImage: string;
  plateBackdropImage: string;
  plateBackdropEnabled: boolean;
  seamlessPlates: boolean;
  swapSidesSeq?: number;
  P1: ScoreboardSide;
  P2: ScoreboardSide;
}

export interface WidgetElectronicQueue {
  theme: string;
  mode: string;
  onlineScale: number;
  offlineScale: number;
  lobbyScale: number;
  trialPointValue: number;
  trialFailPenalty: number;
  trialWinStreakBonus: number;
  lobbyPointValue: number;
  lobbyWinStreakBonus: number;
  lobbyRoundPointValue: number;
  lobbyWinStreakLimit: number;
  lobbyRoundCells: number;
  muted: boolean;
}

export interface WidgetsCfg {
  bracket: WidgetBracket;
  scoreboard: WidgetScoreboard;
  electronicQueue: WidgetElectronicQueue;
  bracketSlots: WidgetBracket[];
  scoreboardSlots: WidgetScoreboard[];
  bracketSlotNames: string[];
  scoreboardSlotNames: string[];
  activeBracketSlot: number;
  activeScoreboardSlot: number;
}

export interface ToolsCfg {
  notificationSystem: NotificationSystemCfg;
  notificationSystemSlots: NotificationSystemCfg[];
  notificationSystemSlotNames: string[];
  activeNotificationSystemSlot: number;
}

export interface RulesMatches {
  standardFormat: string;
  finalsFormat: string;
  stage: string;
  rounds: number;
  duration: number;
}

export interface StreamLobby {
  area: string;
  language: string;
  conn: string;
  crossplatform: boolean;
  passcode: string;
  linkToLobby: string;
}

export interface DeliveryClientRef {
  platform: string;
  clientId: string;
}

export interface InvitationField {
  id: string;
  visible: boolean;
}

export interface InvitationSection {
  id: string;
  visible: boolean;
  normal: InvitationField[];
  stream: InvitationField[];
}

export interface InvitationStructure {
  sections: InvitationSection[];
}

export interface NotificationSystemCfg {
  urlToTournament: string;
  tournamentSlug: string;
  bracketID: string;
  defaultLocale: string;
  rules: RulesMatches;
  stream: StreamLobby;
  logo: { img: string };
  game: { name: string };
  invitationStructure: InvitationStructure;
}

/** Статус одного клиента/слота */
export type AuthSlotStatus =
  | "unknown"
  | "pending"
  | "authorized"
  | "unauthorized"
  | "expired"
  | "error"
  | "invalid";

export interface ClientCredentials {
  id: string;
  name: string;
  clientID: string;
  secretClient: string;
  token: string;
  guildID: string;
  debugChannelID: string;
  roles: { default: string; ru: string; en: string };
  status: AuthSlotStatus;
  statusReason: string;
  lastAuthAt?: string;
}

export interface PlatformAuthorizations {
  activeSlot: number;
  slots: ClientCredentials[];
}

export interface Authorizations {
  startgg: PlatformAuthorizations;
  challonge: PlatformAuthorizations;
  discord: PlatformAuthorizations;
  telegram: PlatformAuthorizations;
}

/** Флаги «есть ли хотя бы один авторизованный слот» по платформам */
export interface AuthFlags {
  startgg: boolean;
  challonge: boolean;
  discord: boolean;
  telegram: boolean;
}