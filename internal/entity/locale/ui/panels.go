package ui

type Ui struct {
	HeaderPanel                HeaderPanel
	SidePanel                  SidePanel
	LogPanel                   LogPanel
	NotificationSystemPanel    NotificationSystemPanel
	DatabasePanel              DatabasePanel
	WidgetBracketPanel         WidgetBracketPanel
	WidgetScoreboardPanel      WidgetScoreboardPanel
	WidgetElectronicQueuePanel WidgetElectronicQueuePanel
	ProfilesPanel              ProfilesPanel
	IntegrationsPanel          IntegrationsPanel
	SettingsPanel              SettingsPanel
	ValidationAlertModal       ValidationAlertModal
	ProgressModal              ProgressModal
}

type HeaderPanel struct {
	Help              HelpModal
	About             AboutModal
	Update            UpdateModal
	Authorization     IntegrationsPanel
	MultiSelectClient MultiSelectClient
}

type ProfilesPanel struct {
	MultiSelectLabel            string
	Add                         string
	Delete                      string
	Duplicate                   string
	Rename                      string
	Share                       string
	ImportProfile               string
	ExportCurrentProfile        string
	Placeholder                 string
	DuplicateProfile            string
	RenameProfile               string
	NameNewProfileLabel         string
	PlaceholderProfile          string
	ConfirmButtonDuplicateLabel string
	ConfirmButtonRenameLabel    string
	ExportProfileWarningTitle   string
	ExportProfileWarningMessage string
	ExportProfileConfirmButton  string
	ExportContentWarningTitle   string
	ExportContentWarningMessage string
	ExportContentConfirmButton  string
	SearchLabel                 string
	NoItemsLabel                string
	ErrorFillParams             string
	OkButtonLabel               string
	ImportSuccessTitle          string
	ImportSuccessMsg            string
	ExportSuccessTitle          string
	ExportSuccessMsg            string
	ExportWidgetsContent        string
	ImportWidgetsContent        string
	ExportWidgetsContentMsg     string
	ImportWidgetsContentMsg     string
	ProfileBlockLabel           string
	WidgetsContentBlockLabel    string
	ColumnProfileName           string
	ColumnCreatedAt             string
	ColumnLastOpenedAt          string
	NoProfilesTitle             string
	NoProfilesDescription       string
	PageLabel                   string
	PreviousPage                string
	NextPage                    string
	ActiveProfileLabel          string
	ValidationProfile           ValidationProfile
}

type SidePanel struct {
	ManagementTourmanets         string
	NotificationSystemLabel      string
	DatabaseLabel                string
	WidgetOfBracketLabel         string
	WidgetOfScoreboardLabel      string
	WidgetOfElectronicQueueLabel string
	VersionLabel                 string
	LogsLabel                    string
	ClearButtonLabel             string
	IntegrationsLabel            string
	ProfilesLabel                string
	ProfilesLockedHint           string
	SettingsLabel                string
}

type NotificationSystemPanel struct {
	MonitoringSystem     MonitoringSystem
	DebugModeSwitchLabel string
	DebugModeHint        HelpQA
	Platform             Platform
	UrlToTournamentLabel string
	GenreOrGameLabel     string
	ListOfGamesLabel     string
	RulesOfTournament    RulesOfTournament
	LobbyLiveBroadcast   LobbyLiveBroadcast
	ConfigurationLogo    ConfigurationLogo
	Mailing              Mailing
	Logs                 NspLogs
}

type LogPanel struct {
	Label                            string
	ClearButtonLabel                 string
	OpenLogsFolder                   string
	ExportCurrentLog                 string
	LocaleLoaded                     string
	LocaleNotLoaded                  string
	MainConfigSuccessfulLoaded       string
	TournamentConfigSuccessfulLoaded string
	SettingsApplicationLoaded        string
	ErrorLoadingConfig               string
	NoLogs                           string
}

type DatabasePanel struct {
	AddButton                      AddButton
	AddField                       string
	ImportRequiresStartgg          string
	ModeLabel                      string
	ModePlayers                    string
	ModeTeams                      string
	ModeMailing                    string
	ModeHint                       HelpQA
	SearchLineLabel                string
	TeamModalAddTitle              string
	TeamModalEditTitle             string
	TeamNameLabel                  string
	TeamTagLabel                   string
	TeamRatingLabel                string
	TeamSaveButton                 string
	TeamClearLogo                  string
	TeamTempOn                     string
	TeamTempOff                    string
	TeamSponsorOn                  string
	TeamSponsorOff                 string
	TeamTypeLabel                  string
	TeamTypeStandard               string
	TeamTypeTemporary              string
	TeamTypeSponsor                string
	TeamDeleteTitle                string
	TeamDeleteMessage              string
	TeamDeleteConfirm              string
	TableTeamLogo                  string
	TableTeamName                  string
	TableTeamTag                   string
	TeamSearchLabel                string
	SentSetSearchLabel             string
	SearchFieldsLabel              string
	GamesLabel                     string
	IntegrationsLabel              string
	GameSearchLabel                string
	ResetSearchFieldsLabel         string
	TableSetID                     string
	TableTournamentPlatform        string
	TableDeliveryMethod            string
	TableTournamentSlug            string
	TableSentSetState              string
	SentSetStatePending            string
	SentSetStateInProgress         string
	SentSetStateCompleted          string
	TableSentAtP1                  string
	TableSentAtP2                  string
	SentSetDeleteTitle             string
	SentSetDeleteMessage           string
	SentSetDeleteConfirm           string
	TeamResetTitle                 string
	TeamResetMessage               string
	TeamResetConfirm               string
	Filters                        Filters
	Table                          Table
	ResetRatingButton              ResetRatingModal
	TotalCountNotesInDBLabel       string
	TotalCountBannedNotesInDBLabel string
	TotalCountRatingParticipants   string
}

type WidgetBracketPanel struct {
	UrlToBracketLabel      string
	ListOfBracketsLabel    string
	ListOfThemes           string
	ThemeHint              HelpQA
	Start                  string
	Stop                   string
	HideTheStages          string
	HideStagesHint         HelpQA
	ScaleHint              HelpQA
	LinkOfWidget           string
	LinkOfWidgetHint       HelpQA
	ClearBackground        string
	ClearBackgroundHint    HelpQA
	BracketDisplayMode     string
	BracketDisplayModeHint HelpQA
	AllMode                string
	WinnersMode            string
	LosersMode             string
	WidgetNotRunning       string
	ClickStartDescription  string
	LoadBracket            string
	FetchData              string
	AutoRefresh            string
	AutoRefreshHint        HelpQA
	ValidationUrlBracket   ValidationUrlBracket
	FlagsLabel             string
	FlagPlaceholder        string
	FlagNames              map[string]string
	HideLogosLabel         string
	HideFlagsLabel         string

	SlotLabel              string
	SlotHint               HelpQA
	SlotNameLabel          string
	RenameSlotTitle        string
	ResetSlotTitle         string
	ResetSlotModalTitle    string
	ResetSlotModalMessage  string
	ResetSlotConfirmButton string
	ResetSlotNameButton    string
	RenameSlotModalTitle   string
	SaveButton             string
	NameCannotBeEmpty      string

	ExternalErrorTitle       string
	ExternalErrorDescription string
	RetryLabel               string

	SettingsPanelLinkHint HelpQA
}

type WidgetScoreboardPanel struct {
	Start       string
	Stop        string
	SearchLabel string
	NoClients   string

	ListOfThemes        string
	ThemeHint           HelpQA
	Format              string
	FormatHint          HelpQA
	FormatPlaceholder   string
	ScaleTab            string
	GapTab              string
	CenterPlateWidthTab string
	PlateWidthTab       string
	ScoreTab            string
	ResetTab            string
	SlotLabel           string

	PreviewModeLabel          string
	WidgetSizeLabel           string
	PreviewZoomHint           string
	PreviewModeAuto           string
	PreviewModeFixed          string
	PreviewMovedTitle         string
	PreviewMovedDescription   string
	PreviewWindowTitle        string
	PreviewWindowClose        string
	PreviewZoomIn             string
	PreviewZoomOut            string
	PreviewZoomReset          string
	SlotHint                  HelpQA
	SlotNameLabel             string
	RenameSlotTitle           string
	ResetSlotTitle            string
	ActiveSlotResetBlocked    string
	WidgetRunningResetBlocked string
	ResetSlotModalTitle       string
	ResetSlotModalMessage     string
	ResetSlotConfirmButton    string
	ResetSlotNameButton       string
	RenameSlotModalTitle      string
	ResetIconLabel            string
	ResetIconScaleLabel       string
	SelectResetIcon           string
	SearchIconsPlaceholder    string
	CustomIconsLabel          string
	NoIconLabel               string
	AddIconButton             string
	AddButton                 string
	AddIconModalTitle         string
	AddingIcon                string
	AddIconEmptyError         string
	RenameIconTitle           string
	DeleteIconTitle           string
	DeleteIconModalTitle      string
	DeleteIconModalMessage    string
	DeleteIconConfirmButton   string
	RenameIconModalTitle      string
	ScoreOffsetReset          string
	ScoreFontSizeLabel        string
	FontLabel                 string
	FontDefaultLabel          string
	MainFontSizeLabel         string

	TitleEventLabel       string
	TitleEventPlaceholder string
	TeamNameLabel         string
	TeamNameHint          HelpQA
	TeamTagPlaceholder    string
	PlayerNameHint        HelpQA
	PlayerNamePlaceholder string

	LogoLabel           string
	LogoHint            HelpQA
	LogoPlaceholder     string
	LogoPathPlaceholder string
	AddLogoButton       string

	PlateModeLabel            string
	PlateModeHint             HelpQA
	BuiltInMode               string
	CustomMode                string
	PlankLabel                string
	PlankPlaceholder          string
	AddPlankButton            string
	AddPlankModalTitle        string
	AddingPlank               string
	PlankRecommendedSizeLabel string
	PlankSupportedFormats     string

	FlagsLabel      string
	FlagsHint       HelpQA
	FlagPlaceholder string
	FlagNames       map[string]string

	HideLogoTitle  string
	ShowLogoTitle  string
	HideFlagTitle  string
	ShowFlagTitle  string
	HideResetTitle string
	ShowResetTitle string

	RenameLogoTitle  string
	DeleteLogoTitle  string
	RenamePlankTitle string
	DeletePlankTitle string
	SwitchSidesTitle string
	SwitchSidesHint  HelpQA
	ResetScoreTitle  string
	ResetScoreHint   HelpQA

	LinkOfWidgetHint      HelpQA
	SettingsPanelLinkHint HelpQA

	WidgetNotRunning       string
	ClickStartDescription  string
	LoadScoreboard         string
	FetchData              string
	ShowWidgetTitle        string
	HideWidgetTitle        string
	WidgetVisibilityHotkey string

	// Add logo modal
	AddLogoModalTitle string
	ImageUrlLabel     string
	OrLabel           string
	ChooseFileButton  string
	AddingLogo        string
	AddLogoUrlHint    string
	AddLogoEmptyError string
	CropTitle         string
	EditImageTitle    string
	CropZoomLabel     string
	CropFrameLabel    string
	CropHint          string
	CropApplyButton   string
	CropCancelButton  string

	// Delete logo modal
	DeleteLogoModalTitle    string
	DeleteLogoModalMessage  string
	DeleteLogoConfirmButton string

	// Delete plank modal
	DeletePlankModalTitle    string
	DeletePlankModalMessage  string
	DeletePlankConfirmButton string

	// Rename plank modal
	RenamePlankModalTitle string

	// Rename logo modal
	RenameLogoModalTitle string
	FileNameLabel        string
	SaveButton           string
	NameCannotBeEmpty    string

	// Validation modal
	ErrorTitle    string
	OkButtonLabel string
}

type WidgetElectronicQueuePanel struct {
	Start       string
	Stop        string
	Pause       string
	Resume      string
	SearchLabel string
	AddField    string

	PickParticipantButton      string
	PickParticipantOrLabel     string
	PickParticipantFromFile    string
	PickParticipantFileEmpty   string
	PickParticipantFileError   string
	PickParticipantTitle       string
	PickParticipantSearch      string
	PickParticipantEmpty       string
	PickParticipantLoadMore    string
	PickParticipantIdLabel     string
	PickParticipantRatingLabel string

	ClearQueue                    string
	ClearList                     string
	ClearConfirm                  string
	ClearLobbyQueueTitle          string
	ClearLobbyQueueMessage        string
	ClearTrialParticipantsTitle   string
	ClearTrialParticipantsMessage string
	ClearTrialDefinitionsTitle    string
	ClearTrialDefinitionsMessage  string
	OnlineQueueTitle              string
	OfflineQueueTitle             string
	DuelsQueueTitle               string
	ClearModeQueueTitle           string
	ClearModeQueueMessage         string

	BroadcastLabel  string
	ModeLabel       string
	ModeHint        HelpQA
	OnlineMode      string
	OfflineMode     string
	LobbyMode       string
	MatchmakingMode string
	TrialMode       string

	CreatedAt    string
	TableID      string
	MatchID      string
	StartAt      string
	MatchFormat  string
	Participants string
	Participant  string
	Status       string
	Results      string
	DQ           string
	Options      string

	WidgetNotRunning                string
	ClickStartDescription           string
	LoadWidget                      string
	FetchData                       string
	ListOfThemes                    string
	ThemeHint                       HelpQA
	LinkOfWidgetHint                HelpQA
	SettingsPanelLinkHint           HelpQA
	TableScaleLabel                 string
	ScaleShortLabel                 string
	ScaleHint                       HelpQA
	ScaleReset                      string
	TrialFlagsLabel                 string
	TrialPointValueLabel            string
	TrialFailPenaltyLabel           string
	TrialWinStreakLabel             string
	TrialParticipantsTitle          string
	TrialDefinitionsTitle           string
	TrialDefinitionNameLabel        string
	TrialDefinitionDescriptionLabel string
	TrialDefinitionPointsLabel      string
	TrialDefinitionAdd              string
	TrialDefinitionAddTitle         string
	TrialDefinitionEditTitle        string
	LobbyPointValueLabel            string
	LobbyWinStreakLabel             string
	LobbyRoundPointValueLabel       string
	LobbyWinStreakLimitLabel        string
	LobbyRoundCellsLabel            string
	LobbyRoundTitle                 string
	LobbyFillCellsHint              string
	LobbyFillCellsHintTitle         string
	QueueIndexLabel                 string
	LobbyQueueFullError             string
	ModeSettingsButton              string
	ModeSettingsTitle               string
	MuteSound                       string
	UnmuteSound                     string
	SoundOn                         string
	SoundOff                        string
	AFKLabel                        string
	TrialPointValueHint             HelpQA
	TrialFailPenaltyHint            HelpQA
	TrialWinStreakHint              HelpQA
	LobbyPointValueHint             HelpQA
	LobbyRoundPointValueHint        HelpQA
	LobbyWinStreakHint              HelpQA
	LobbyAwardWinStreakBonusLabel   string
	LobbyAwardWinStreakBonusHint    HelpQA
	LobbyBonusRoundsLabel           string
	LobbyBonusRoundsHint            HelpQA
	LobbyWinStreakLimitHint         HelpQA
	LobbyRoundCellsHint             HelpQA
	CurrentMatchTitle               string
	WaitingQueueTitle               string
	QueuePointsLabel                string
	StartMatch                      string
	FinishMatch                     string
	ResetMatch                      string
	AddPlayer                       string
	AddLobbyPlayerTitle             string
	EditLobbyPlayerTitle            string
	MatchTieError                   string
	MatchNotFinishedError           string
	NotEnoughPlayersError           string
	DeleteLobbyPlayerTitle          string
	DeleteLobbyPlayerMessage        string
	TrialSummarize                  string
	TrialSummarizeHint              HelpQA
	TrialCancelSummary              string
	ResultsTableTitle               string
	PlaceLabel                      string
	TotalPointsLabel                string
	ResultsExportTitle              string
	ResultsExportMessage            string
	OpenResultsFolder               string

	PauseTitle       string
	PauseDescription string

	NoEntriesTitle       string
	NoEntriesDescription string

	Edit   string
	Delete string
	Alert  string

	AddEntryTitle                  string
	EditEntryTitle                 string
	TableIDLabel                   string
	TableIDHint                    HelpQA
	TableIDPlaceholder             string
	MatchIDLabel                   string
	MatchIDHint                    HelpQA
	MatchIDPlaceholder             string
	StartAtLabel                   string
	TimeAndFormatLabel             string
	StartAt24Placeholder           string
	StartAt12Placeholder           string
	TimeFormat24                   string
	TimeFormat12                   string
	MatchFormatPlaceholder         string
	MatchFormatHint                HelpQA
	StatusLabel                    string
	StatusWaiting                  string
	StatusInProgress               string
	StatusDone                     string
	StatusLate                     string
	TeamTag1Label                  string
	ParticipantName1Label          string
	TeamTag2Label                  string
	ParticipantName2Label          string
	TeamTagHint                    HelpQA
	ParticipantNameHint            HelpQA
	TeamTagPlaceholder             string
	ParticipantPlaceholder         string
	Result1Label                   string
	Result2Label                   string
	ResultPlaceholder              string
	SwapSidesTitle                 string
	SaveButton                     string
	CancelButton                   string
	ValidationParticipantsRequired string
	ValidationParticipantRequired  string

	DeleteEntryTitle   string
	DeleteEntryMessage string
	DeleteEntryConfirm string

	ErrorTitle    string
	OkButtonLabel string
}

type IntegrationsPanel struct {
	Platform              Platform
	SignInButtonLabel     string
	AuthorizeButtonLabel  string
	AuthorizationStatuses AuthorizationStatuses
	ClientsLabel          string
	EmptyFieldHeader      string
	EmptyFieldHint        string
	ClientSettings        string
	DeliveryMethodLabel   string
	TourneyLabel          string
}

type SettingsPanel struct {
	SearchLabel          string
	NoResultsTitle       string
	NoResultsDescription string

	AppearanceTitle             string
	CustomizationTitle          string
	FormatOffsetLabel           string
	ScoreboardWidgetLabel       string
	BracketWidgetLabel          string
	TitlePlateImageLabel        string
	FormatPlateImageLabel       string
	PlateBackdropImageLabel     string
	PlateBackdropEnabledLabel   string
	SeamlessPlatesLabel         string
	SeamlessPlatesHint          HelpQA
	RemoveImageLabel            string
	FontWeightLabel             string
	FontWeightThin              string
	FontWeightExtraLight        string
	FontWeightLight             string
	FontWeightRegular           string
	FontWeightMedium            string
	FontWeightSemiBold          string
	FontWeightBold              string
	FontWeightExtraBold         string
	FontWeightBlack             string
	FontItalicLabel             string
	FontUppercaseLabel          string
	ShowAnimationLabel          string
	HideAnimationLabel          string
	AnimDefault                 string
	AnimFade                    string
	AnimSlideBottom             string
	AnimSlideLeft               string
	AnimSlideRight              string
	AnimZoom                    string
	AnimFlip                    string
	AnimBlur                    string
	AnimWipe                    string
	AnimPop                     string
	ScoreAnimationLabel         string
	ElementShadowLabel          string
	ElementShadowHint           HelpQA
	TextShadowLabel             string
	TextStrokeLabel             string
	TextStrokeColorLabel        string
	TextStrokeWidthLabel        string
	TitleOffsetLabel            string
	SideOffsetLabel             string
	ShowAnimationDurationLabel  string
	HideAnimationDurationLabel  string
	ScoreAnimationDurationLabel string
	ScoreAnimNone               string
	ScoreAnimSlide              string
	ScoreAnimPop                string
	ScoreAnimFade               string
	ScoreAnimFlip               string
	BracketWidgetLanguageLabel  string
	LanguageLabel               string
	InterfaceScaleLabel         string
	InterfaceScaleHint          HelpQA
	HideLogsWindowLabel         string
	MatchFormatModeLabel        string
	FormatModeAll               string
	FormatModeFT                string
	FormatModeBO                string

	PanelSecurityTitle           string
	PanelSecurityDescription     string
	PanelQueueLabel              string
	PanelScoreboardLabel         string
	PanelBracketLabel            string
	PanelPasswordProtection      string
	PanelPasswordRegenerate      string
	PanelPasswordStatusSet       string
	PanelPasswordStatusMissing   string
	PanelPasswordWarning         string
	PanelPasswordWarningOne      string
	PanelPasswordsTitle          string
	PanelPasswordsTitleOne       string
	PanelPasswordsDescription    string
	PanelPasswordsDescriptionOne string
	PanelPasswordDone            string
	PanelPasswordCopy            string
	PanelPasswordDisableHint     string

	UpdatesTitle               string
	CurrentVersionLabel        string
	CheckUpdatesOnStartUpLabel string
	IgnoredVersionLabel        string
	IgnoredVersionEmpty        string
	ResetIgnoredVersion        string

	HotkeysTitle                    string
	DisableHotkeysLabel             string
	HotkeysGeneralSection           string
	HotkeysToolsWidgetsSection      string
	HotkeysBracketWidgetSection     string
	HotkeysScoreboardWidgetSection  string
	HotkeysElectronicQueueSection   string
	HotkeyToggleSidePanel           string
	HotkeyPageStart                 string
	HotkeyPagePause                 string
	HotkeyPageStop                  string
	HotkeyNextMode                  string
	HotkeyNextPlayerFilter          string
	HotkeyNextGame                  string
	HotkeyScaleUp                   string
	HotkeyScaleDown                 string
	HotkeyToggleTheme               string
	HotkeyNextLanguage              string
	HotkeyToggleLogsWindow          string
	HotkeyCycleTournamentClient     string
	HotkeyCycleDeliveryClient       string
	HotkeyClearTournamentClient     string
	HotkeyClearDeliveryClient       string
	HotkeyOpenHelp                  string
	HotkeyWidgetNextTheme           string
	HotkeyWidgetNextSlot            string
	HotkeyBracketClearBackground    string
	HotkeyBracketHideStages         string
	HotkeyBracketAutoRefresh        string
	HotkeyP1ScoreUp                 string
	HotkeyP1ScoreDown               string
	HotkeyP2ScoreUp                 string
	HotkeyP2ScoreDown               string
	HotkeyP1AddPlayerFromDb         string
	HotkeyP2AddPlayerFromDb         string
	HotkeyP1ShowReset               string
	HotkeyP1ShowFlag                string
	HotkeyP1ShowLogo                string
	HotkeyP2ShowReset               string
	HotkeyP2ShowFlag                string
	HotkeyP2ShowLogo                string
	HotkeySwitchSides               string
	HotkeyResetScores               string
	HotkeyFormatVisibility          string
	HotkeyScoreboardVisibility      string
	HotkeyGapUp                     string
	HotkeyGapDown                   string
	HotkeyWidthUp                   string
	HotkeyWidthDown                 string
	HotkeyQueueSound                string
	HotkeyQueueSummarize            string
	HotkeyLobbyFillCells            string
	HotkeyPageNotifications         string
	HotkeyPageDatabase              string
	HotkeyPageWidgetBracket         string
	HotkeyPageWidgetScoreboard      string
	HotkeyPageWidgetElectronicQueue string
	HotkeyPageIntegrations          string
	HotkeyPageProfiles              string
	HotkeyPageSettings              string
	HotkeyDebugModeAction           string
	HotkeyEdit                      string
	HotkeyReset                     string
	HotkeyRecording                 string
	HotkeyAlreadyUsed               string

	LogsTitle        string
	OpenLogsFolder   string
	ExportCurrentLog string
	NoLogs           string
}
