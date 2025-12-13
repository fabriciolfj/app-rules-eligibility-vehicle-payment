package processrisk

import (
	"errors"
	"log"
	"rules-elegibility/entities"

	"github.com/shopspring/decimal"
)

type MinimumIncomeUseCase struct {
	findContract FindContractGateway
}

type FindContractGateway interface {
	GetContract(customer *entities.Customer) entities.Contract
}

func ProviderMinimumIncomeUseCase(gateway FindContractGateway) *MinimumIncomeUseCase {
	return &MinimumIncomeUseCase{
		findContract: gateway,
	}
}

func (m MinimumIncomeUseCase) ProcessCheck(customer *entities.Customer) error {
	contract := m.findContract.GetContract(customer)

	incomeCalc := customer.Income.Mul(decimal.NewFromFloat(0.3))

	log.Println("INFO: income {}, contract {}, to customer {}", contract.Value, incomeCalc, customer.Document)

	if incomeCalc.Compare(contract.Value) == -1 {
		return errors.New("income calculation failed")
	}

	return nil
}
