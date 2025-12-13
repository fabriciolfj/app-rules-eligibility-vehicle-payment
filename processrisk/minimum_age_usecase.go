package processrisk

import (
	"errors"
	"rules-elegibility/entities"
	"time"
)

type MinimumAgeUseCase struct{}

func ProviderMinimumAgeUsecase() *MinimumAgeUseCase {
	return &MinimumAgeUseCase{}
}

const AgeMinium = 21

func (m *MinimumAgeUseCase) ProcessCheck(customer *entities.Customer) error {
	year := time.Now().Year() - customer.DateBirth.Year()

	if year < AgeMinium {
		return errors.New("age invalid, because it's too low")
	}

	return nil
}
