package models

type CreateAdResponse struct {
	CreatedAt   string    `json:"created_at"`
	Description string    `json:"description"`
	ID          string    `json:"id"`
	Photos      []AdPhoto `json:"photos"`
	Price       float64   `json:"price"`
	Quantity    int       `json:"quantity"`
	Title       string    `json:"title"`
	UpdatedAt   string    `json:"updated_at"`
	UserID      string    `json:"user_id"`
}

type AdPhoto struct {
	CreatedAt string `json:"created_at"`
	ID        string `json:"id"`
	SortOrder int    `json:"sort_order"`
	URL       string `json:"url"`
}

type CreateAdErrorResponse struct {
	Details string `json:"details"`
	Error   string `json:"error"`
	Message string `json:"message"`
}
