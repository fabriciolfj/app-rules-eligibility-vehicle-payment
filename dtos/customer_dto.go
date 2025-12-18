package dtos

import (
	"rules-elegibility/entities"
	"time"

	"github.com/shopspring/decimal"
)

type CustomerRequest struct {
	Code     string          `json:"code"`
	Vehicle  string          `json:"vehicle"`
	DateBith time.Time       `json:"dateBith"`
	Document string          `json:"document"`
	Income   decimal.Decimal `json:"income"`
}

type CustomerMessage struct {
	Code string `json:"code"`
}

func (dto CustomerRequest) ToEntity() *entities.Customer {
	return &entities.Customer{
		Code:      dto.Code,
		DateBirth: dto.DateBith,
		Document:  dto.Document,
		Income:    dto.Income,
		Vehicle:   dto.Vehicle,
	}
}
