package adapters

import (
	"rules-elegibility/entities"

	"github.com/shopspring/decimal"
)

type FindContractAdapter struct {
}

func ProviderFindContractAdapter() *FindContractAdapter {
	return &FindContractAdapter{}
}

func (adapter *FindContractAdapter) GetContract(customer *entities.Customer) entities.Contract {
	return entities.Contract{
		decimal.NewFromFloat(10.0),
	}
}
