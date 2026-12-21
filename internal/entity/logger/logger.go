package logger

const (
	Info    = "INFO"
	Warning = "WARNING"
	Debug   = "DEBUG"
	Error   = "ERROR"
	Success = "SUCCESS"
)

const (
	SourceNotifications   = "sending-notifications"
	SourceDataStorage     = "data-storage"
	SourceBracket         = "bracket-widget"
	SourceScoreboard      = "scoreboard-widget"
	SourceElectronicQueue = "electronic-queue-widget"
	SourceSystem          = "system"
)

type LogEntry struct {
	Time     string `json:"time"`
	Source   string `json:"source"`
	Type     string `json:"type"`
	Msg      string `json:"msg"`
	Location string `json:"location"`
}
