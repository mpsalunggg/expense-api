package expense

import "time"

type Expense struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	OccurredAt  time.Time `json:"occurred_at"`        // kapan terjadinya
	CreatedAt   time.Time `json:"created_at"`         // diisi otomatis GORM
	UpdatedAt   time.Time `json:"updated_at"`         // diisi otomatis GORM
}
