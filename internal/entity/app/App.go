package app

type ValidationResult struct {
	Valid    bool   `json:"valid"`
	Platform string `json:"platform"`
}

// DeliveryRef identifies a concrete delivery integration slot.
type DeliveryRef struct {
	Platform string `json:"platform"`
	Slot     int    `json:"slot"`
}
