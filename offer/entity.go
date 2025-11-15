package offer

type Offer struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	UserID      int     `json:"user_id"`
	CreatedAt   string  `json:"created_at"`
}
