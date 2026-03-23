package pagination

// Params holds pagination parameters.
type Params struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
	Page   int `query:"page"`
}

// DefaultParams returns sensible pagination defaults.
func DefaultParams() Params {
	return Params{Limit: 20, Offset: 0, Page: 1}
}

// Result is a generic paginated response.
type Result[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"total_pages"`
}
