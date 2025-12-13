package data

import (
	"rules-elegibility/entities"
	"time"

	"github.com/shopspring/decimal"
)

type CustomerData struct {
	Id          int64
	Code        string
	Document    string
	Income      decimal.Decimal
	DateBirth   time.Time
	DateCreated string
	DateUpdated string
}

func (data *CustomerData) ToEntity() *entities.Customer {
	return &entities.Customer{
		Code:      data.Code,
		Document:  data.Document,
		Income:    data.Income,
		DateBirth: data.DateBirth,
	}
}

func ToData(entity *entities.Customer) CustomerData {
	return CustomerData{
		Document:    entity.Document,
		Code:        entity.Code,
		Income:      entity.Income,
		DateBirth:   entity.DateBirth,
		DateCreated: time.DateTime,
		DateUpdated: time.DateTime,
	}
}
