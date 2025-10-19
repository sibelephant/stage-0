package models

// User represents the user profile information
type User struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Stack string `json:"stack"`
}

// ProfileResponse represents the response structure for /me endpoint
type ProfileResponse struct {
	Status    string `json:"status"`
	User      User   `json:"user"`
	Timestamp string `json:"timestamp"`
	Fact      string `json:"fact"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// CatFactResponse represents the response from the Cat Facts API
type CatFactResponse struct {
	Fact   string `json:"fact"`
	Length int    `json:"length"`
}
