package models

import (
	"time"

	"github.com/google/uuid"
)

// Currency constants
const (
	CurrencyBTC   = "BTC"
	CurrencyTON   = "TON"
	CurrencyUSDT  = "USDT"
	CurrencyStars = "XTR"
)

// Payment status constants
const (
	PaymentStatusCancelled = "cancelled"
	PaymentStatusFailed    = "failed"
	PaymentStatusPaid      = "paid"
	PaymentStatusPending   = "pending"
)

// UserState represents temporary state for multi-step operations.
type UserState struct {
	ID        uuid.UUID  `db:"id"`
	UserID    int64      `db:"user_id"`
	State     string     `db:"state"`
	Data      *string    `db:"data"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

// Payment represents a payment transaction.
type Payment struct {
	ID                 uuid.UUID  `db:"id"`
	UserID             int64      `db:"user_id"`
	Amount             float64    `db:"amount"`
	Currency           string     `db:"currency"`
	Description        *string    `db:"description"`
	Status             string     `db:"status"`
	CryptoBotInvoiceID *int64     `db:"cryptobot_invoice_id"`
	Username           *string    `db:"username"`
	CreatedAt          time.Time  `db:"created_at"`
	PaidAt             *time.Time `db:"paid_at"`
	DeletedAt          *time.Time `db:"deleted_at"`
}

// Admin represents a bot administrator.
type Admin struct {
	ID        int64      `db:"id"`
	Username  *string    `db:"username"`
	FirstName *string    `db:"first_name"`
	LastName  *string    `db:"last_name"`
	IsBot     bool       `db:"is_bot"`
	LastSeen  time.Time  `db:"last_seen"`
	CreatedAt time.Time  `db:"created_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

// User represents a Telegram user.
type User struct {
	ID        int64      `db:"id"`
	Username  *string    `db:"username"`
	FirstName *string    `db:"first_name"`
	LastName  *string    `db:"last_name"`
	IsBot     bool       `db:"is_bot"`
	LastSeen  time.Time  `db:"last_seen"`
	CreatedAt time.Time  `db:"created_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
