package entities

import (
	"time"

	"github.com/shopspring/decimal"
)

type Customer struct {
	Code      string
	DateBirth time.Time
	Document  string
	Income    decimal.Decimal
	Vehicle   string
}
