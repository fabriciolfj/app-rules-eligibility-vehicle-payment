package adapters

import (
	"log"
	"rules-elegibility/data"
	"rules-elegibility/entities"
	"rules-elegibility/repositories"
)

type SaveCustomerAdapter struct {
	repository *repositories.CustomerRepository
}

func ProviderSaveCustomerAdapter(customerRepository *repositories.CustomerRepository) *SaveCustomerAdapter {
	return &SaveCustomerAdapter{
		repository: customerRepository,
	}
}

func (adapter *SaveCustomerAdapter) Process(customer *entities.Customer) error {
	result, _ := adapter.repository.Find(customer.Code)
	var customerData *data.CustomerData
	if result == nil {
		customerData = data.ToData(customer)
	} else {
		customerData = data.ToUpdateData(result, customer)
	}

	err := adapter.repository.Save(customerData)
	if err != nil {
		log.Println("INFO: failed to save customer", err)
	}

	return nil
}
