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
	Vehicle     string
	DateBirth   time.Time
	DateCreated string
	DateUpdated string
}

func (data *CustomerData) ToEntity() *entities.Customer {
	return &entities.Customer{
		Code:      data.Code,
		Document:  data.Document,
		Income:    data.Income,
		Vehicle:   data.Vehicle,
		DateBirth: data.DateBirth,
	}
}

func ToData(entity *entities.Customer) *CustomerData {
	return &CustomerData{
		Document:    entity.Document,
		Code:        entity.Code,
		Income:      entity.Income,
		DateBirth:   entity.DateBirth,
		Vehicle:     entity.Vehicle,
		DateCreated: time.Now().Format("2006-01-02 15:04:05"),
		DateUpdated: time.Now().Format("2006-01-02 15:04:05"),
	}
}

func ToUpdateData(data *CustomerData, entity *entities.Customer) *CustomerData {
	data.DateBirth = entity.DateBirth
	data.Document = entity.Document
	data.Income = entity.Income
	data.DateUpdated = time.Now().Format("2006-01-02 15:04:05")

	return data
}
