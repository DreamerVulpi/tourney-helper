package challonge

type ErrorResponse struct {
	Errors []ErrorModel `json:"errors"`
}

type ErrorModel struct {
	Detail string       `json:"detail"`
	Status int          `json:"status"`
	Source *ErrorSource `json:"source"`
}

type ErrorSource struct {
	Pointer string `json:"pointer"`
}
