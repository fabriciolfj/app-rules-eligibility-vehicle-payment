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
	GetContract(customer *entities.Customer) (*entities.Contract, error)
}

func ProviderMinimumIncomeUseCase(gateway FindContractGateway) *MinimumIncomeUseCase {
	return &MinimumIncomeUseCase{
		findContract: gateway,
	}
}

func (m MinimumIncomeUseCase) ProcessCheck(customer *entities.Customer) error {
	contract, err := m.findContract.GetContract(customer)
	if err != nil {
		return err
	}

	incomeCalc := customer.Income.Mul(decimal.NewFromFloat(0.3))

	log.Printf("INFO: income %s, contract %s, to customer %s", incomeCalc, contract.Value, customer.Document)

	if incomeCalc.Compare(contract.Value) == -1 {
		return errors.New("income calculation failed")
	}

	return nil
}
