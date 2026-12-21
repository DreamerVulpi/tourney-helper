package ui

import "github.com/dreamervulpi/tourney-helper/internal/entity/locale/stages"

type ValidationProfile struct {
	NameCannotBeEmpty   string
	NameTooLong         string
	NameAlreadyExists   string
	InvalidCharacters   string
	UnableCreateProfile string
	UnableDeleteProfile string
	UnableCopyProfile   string
	UnableRenameProfile string
	UnableSwitchProfile string
	ConfirmMsg          string
	ConfirmButtonLabel  string
}

type AuthorizationStatuses struct {
	Authorized   string
	Unauthorized string
	Expired      string
	Error        string
	Invalid      string
	Pending      string
	Unknown      string
	InProcess    string
	Empty        string
}

type ValidationUrlBracket struct {
	UrlValid              string
	InvalidUrlTitle       string
	InvalidUrlDescription string
	UnsupportedPlatform   string
	EnterUrlTitle         string
	EnterUrlDescription   string
}

type ProgressModal struct {
	Title    string
	Download string
	Extract  string
	Install  string
	Restart  string
	Success  string
	Error    string
}

type UpdateModal struct {
	Title                           string
	NoData                          string
	NoUpdateTitle                   string
	NoUpdateDescription             string
	UpdateDescriptionLabel          string
	DontShowAlertOnStartApplication string
	GetUpdateButtonLabel            string
	SkipUpdateButtonLabel           string
}

type MonitoringSystem struct {
	Title                 string
	TimeRemains           string
	WaitingCycle          string
	Min                   string
	Sec                   string
	LimitRequestPerMinute string
	LimitRequestPerSecond string
	TotalSuccessSent      string
	TotalAttemptsSent     string
	SuccessRate           string
	AverageTime           string
	Ms                    string
	MessagesLabel         string
	DataSourceLabel       string
	DeliveryChannelsLabel string
	StatusLabel           string
	PlatformLabel         string
	SlotLabel             string
	LastErrorLabel        string
	NoChannelsLabel       string
	ActiveChannelsLabel   string
	ChannelLabel          string
	SentLabel             string
	TotalLabel            string
	OverallTotalsLabel    string
	StatusRunning         string
	StatusStarting        string
	StatusError           string
	TableChannel          string
	TableStatus           string
	TableLimitPerMinute   string
	TableLimitPerSecond   string
	TableSent             string
	TableSuccess          string
	TableAverageTime      string
	TableEta              string
	TableSetID            string
	TableNickname         string
	TableDeliveryMethod   string
	TableTournamentSlug   string
	TableReceivedAt       string
	DeclinesLabel         string
	NoDeclinesLabel       string
	DeclineBadgeHint      string
	DebugDeclineLabel     string
	HideMonitor           string
	ShowMonitor           string
	DebugModeNotice       string
}

type NspLogs struct {
	NotificationDeliveryStopped string
	LaunchNewsletterInDebugMode string
	ErrorDuringTheMailing       string
	LaunchNewsletter            string
}

type LobbyLiveBroadcast struct {
	Label              string
	RegionLabel        string
	ListRegions        ListRegions
	LanguageLabel      string
	CrossplatformLabel string
	ListCrossplatform  ListCrossplatform
	TypeConnection     TypeConnection
	AccessCodeLabel    string
	LinkToLobbyLabel   string
	YourOpponent       string
}

type TypeConnection struct {
	Label string
	Any   string
	Lan   string
}

type Management struct {
	Label  string
	Edit   string
	Ban    string
	Unban  string
	Delete string
	Copy   string
	Copied string
}

type Table struct {
	Nickname               string
	GameID                 string
	Region                 string
	Language               string
	Rating                 string
	Contacts               string
	Connection             string
	UpdatedAt              string
	ReasonBan              string
	DescriptionBan         string
	DateBan                string
	IsExpiring             string
	EmptyDescription       string
	TimeRemains            TimeRemains
	Management             Management
	LogsActions            LogsActions
	NoData                 string
	NoDataAccordingFilters string
	LoadingDataPlayers     string
}

type LogsActions struct {
	Add          string
	AddBan       string
	Edit         string
	Ban          string
	Unban        string
	Delete       string
	Rating       string
	UpdateRating string
	Err          string
}

type TimeRemains struct {
	JustNow string
	MinAgo  string
	HourAgo string
}

type Filters struct {
	All      string
	Rating   string
	BanList  string
	Declines string
}

type AddButton struct {
	Label                    string
	ErrorFillParams          string
	OkButtonLabel            string
	One                      string
	EditTitle                string
	AddBanTitle              string
	EditBanTitle             string
	ImportFile               ImportFileModalWindow
	ConfirmDurationBan       string
	AddBanFields             AddBanFields
	AddContactOfMessenger    AddContactOfMessenger
	AddDataOfTourneyPlatform AddDataOfTourneyPlatform
	AddModalWindow           AddModalWindow
	BanTitle                 string
	BanButtonLabel           string
	UnbanTitle               string
	UnbanButtonLabel         string
	UnbanMsg                 string
	DeleteTitle              string
	DeleteButtonLabel        string
	DeleteMsg                string
	ResetRatingTitle         string
	ResetRatingButtonLabel   string
}

type ImportFileModalWindow struct {
	Label                         string
	Title                         string
	BanTitle                      string
	NameFile                      string
	TypeFile                      string
	TargetRegistry                string
	TargetBanList                 string
	TargetDatabase                string
	DescriptionImport             string
	DescriptionCSV                string
	RequirementsCSV               string
	FileFormat                    string
	FileBanFormat                 string
	DescriptionJSON               string
	GameLabel                     string
	SchemaFieldsJSONLabel         string
	SchemaFieldsBanJsonLabel      string
	SchemaCopyButtonLabel         string
	SchemaCopiedButtonLabel       string
	StartImportButtonLabel        string
	StartImportBannedButtonLabel  string
	StartImportBanListButtonLabel string
	LoadingImportFileModalWindows LoadingImportFileModalWindows
	OnlyJsonCSV                   string
}

type ValidationAlertModal struct {
	ErrorFillParams string
	OkButtonLabel   string
}

type LoadingImportFileModalWindows struct {
	InitImportFileMsg        string
	WriteParticipantsInDBMsg string
	SuccessImportDBMsg       string
	SuccessImportBanListMsg  string
	ErrorImportFileMsg       string
	CriticalFailureStatus    string
	StatusInProcess          string
	CloseButtonLabel         string
	DoneButtonLabel          string
	Strings                  string
	Warning                  string
	WarningStatusText        string
}

type AddModalWindow struct {
	Nickname                    string
	GameLabel                   string
	GameID                      string
	Email                       string
	Phone                       string
	Region                      string
	ListRegions                 ListRegions
	Language                    string
	Rating                      string
	TeamLabel                   string
	AddContactOfMessenger       string
	ContactOfMessengerLabel     string
	AddDataOfTourneyPlatform    string
	DataOfTourneyPlatformLabel  string
	CreateNoteButtonLabel       string
	EditNoteButtonLabel         string
	EditBanNoteButtonLabel      string
	SaveChangesButtonLabel      string
	ProcessingButtonLabel       string
	BanAndSaveButtonLabel       string
	ErrEmptyNickname            string
	ErrEmptyGameID              string
	ErrActivateMessengerNoLogin string
	ErrActivateTourneyNoLogin   string
	RequireMsgNickname          string
	RequireMsgGameID            string
}

type AddBanFields struct {
	ViolationCategoryLabel    string
	PermanentBanLabel         string
	ListViolationCategories   ListViolationCategories
	ListUnitsOfMeasurement    ListUnitsOfMeasurement
	ValidityPeriodLabel       string
	UnitOfMeasurementLabel    string
	DescriptionViolationLabel string
	DescriptionTip            string
}

type ListViolationCategories struct {
	UsingSoftwareOrCheats string
	ToxicBehavior         string
	ViolationOfRules      string
	SabotageMatches       string
	Smurfing              string
}

type ListUnitsOfMeasurement struct {
	Days   string
	Months string
}

type AddContactOfMessenger struct {
	Label       string
	Description string
	Login       string
}

type AddDataOfTourneyPlatform struct {
	Label       string
	Description string
	Nickname    string
}

type ConfigurationLogo struct {
	Label         string
	UrlImageLabel string
}

type Platform struct {
	AuthorizationStatuses        AuthorizationStatuses
	RequireMsgMessengerPlatform  string
	RequireMsgTournamentPlatform string
	DuplicateBotToken            string
	LaunchMsg                    string
	SuccessMsg                   string
	ErrMsg                       string
	TokenBot                     string
	TokenBotHint                 HelpQA
	DefaultLocale                string
	DebugUserID                  string
	DebugUserIDHint              HelpQA
	TestMessageButton            string
	TestMessageSuccess           string
	TestMessageError             string
	DownloadSettings             string
	RedirectURL                  string
	ParamsBot                    string
	ChooseClient                 string
	MultiSelectClient            MultiSelectClient
	DeleteClientTitle            string
	DeleteClientMsg1             string
	DeleteClientMsg2             string
	DeleteButtonLabel            string
}

type MultiSelectClient struct {
	SearchLabel               string
	NoClients                 string
	ChooseClient              string
	DeliveryMethodLabel       string
	TourneyLabel              string
	DeliveryMethodHint        HelpQA
	TourneyHint               HelpQA
	UsedInLabel               string
	PageNotifications         string
	PageDatabase              string
	PageWidgetBracket         string
	PageWidgetScoreboard      string
	PageWidgetElectronicQueue string
	PageIntegrations          string
	PageProfiles              string
	PageSettings              string
	WidgetHubHint             string
	WidgetHubHintActive       string
	WidgetHubHintInfo         HelpQA
	QueueSyncLabel            string
	QueueSyncHint             HelpQA
}

type AuthorizeStatePlatform struct {
	Authorized   string
	Unauthorized string
}

type Mailing struct {
	Debug                       string
	Start                       string
	AttentionDebugModeMsg       string
	Stop                        string
	TelegramChatIDRequired      string
	TelegramDebugUserIDRequired string
	ChallongeWarningTitle       string
	ChallongeWarningMessage     string
	ChallongeWarningConfirm     string
}

type RulesOfTournament struct {
	Label          string
	StandardFormat string
	FinalFormat    string
	Rounds         string
	Time           string
	Seconds        string
	Stage          string
	ListStages     stages.Stages
}

type ListRegions struct {
	Any          string
	Europe       string
	Asia         string
	NorthAmerica string
	SouthAmerica string
	Africa       string
	Other        string
	ND           string
}

type ListCrossplatform struct {
	Yes string
	No  string
}

type ResetRatingModal struct {
	Label                   string
	Title                   string
	Message                 string
	Attension               string
	ResetRaitingButtonLabel string
}

type AboutModal struct {
	Label              string
	Title              string
	Description        string
	Version            string
	Developer          string
	Frontend           string
	Backend            string
	License            string
	CheckUpdates       string
	Documentation      string
	ReportBug          string
	DonateOnProject    string
	DonateLink         string
	SubscribeOnProject string
	SubscribeLink      string
	CloseButtonLabel   string
}

type HelpQA struct {
	Question string
	Answer   string
}

type HelpPageWidgetBracket struct {
	HowIsWorks HelpQA
	WhatCanDo  HelpQA
	Slots      HelpQA
}

type HelpPageWidgetScoreboard struct {
	HowIsWorks HelpQA
	WhatCanDo  HelpQA
	Slots      HelpQA
}

type HelpPageWidgetElectronicQueue struct {
	HowIsWorks     HelpQA
	GeneralActions HelpQA
	Online         HelpQA
	Offline        HelpQA
	Duels          HelpQA
	Lobby          HelpQA
	Trial          HelpQA
}

type HelpPageIntegrations struct {
	HowIsWorks             HelpQA
	WhatIsThis             HelpQA
	InitialSetup           HelpQA
	HowGetDataForStartgg   HelpQA
	HowGetDataForChallonge HelpQA
	HowGetDataForDiscord   HelpQA
	HowGetDataForTelegram  HelpQA
}

type HelpPageProfiles struct {
	WhatCanDo     HelpQA
	WhatIsThis    HelpQA
	WhatIsContent HelpQA
}

type HelpPageSettings struct {
	Interface HelpQA
	Updates   HelpQA
	Logs      HelpQA
	Hotkeys   HelpQA
}

type HelpPageNotificationSystem struct {
	HowIsWorks      HelpQA
	WhatIsDebugMode HelpQA
	WhatCanDo       HelpQA
	UsuallyUsing    HelpQA
}

type HelpPageDatabase struct {
	WhatIsDatabase HelpQA
	HowUse         HelpQA
}

type HelpModal struct {
	Label                         string
	Title                         string
	CloseButtonLabel              string
	HelpPageNotificationSystem    HelpPageNotificationSystem
	HelpPageDatabase              HelpPageDatabase
	HelpPageWidgetBracket         HelpPageWidgetBracket
	HelpPageWidgetScoreboard      HelpPageWidgetScoreboard
	HelpPageWidgetElectronicQueue HelpPageWidgetElectronicQueue
	HelpPageIntegrations          HelpPageIntegrations
	HelpPageProfiles              HelpPageProfiles
	HelpPageSettings              HelpPageSettings
}
