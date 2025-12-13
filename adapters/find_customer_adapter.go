package adapters

import (
	"rules-elegibility/entities"
	"rules-elegibility/repositories"
)

type FindCustomerAdapter struct {
	repository *repositories.CustomerRepository
}

func ProviderFindCustomerAdapter(repository *repositories.CustomerRepository) *FindCustomerAdapter {
	return &FindCustomerAdapter{
		repository: repository,
	}
}

func (a *FindCustomerAdapter) Process(code string) (*entities.Customer, error) {
	data, err := a.repository.Find(code)
	if err != nil {
		return nil, err
	}

	return data.ToEntity(), nil
}
