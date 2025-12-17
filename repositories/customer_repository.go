package repositories

import (
	"errors"
	"rules-elegibility/data"

	"gorm.io/gorm"
)

type CustomerRepository struct {
	db *gorm.DB
}

func ProviderCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{
		db: db,
	}
}

func (r *CustomerRepository) Save(data *data.CustomerData) error {
	return r.db.Save(&data).Error
}

func (r *CustomerRepository) Find(code string) (*data.CustomerData, error) {
	var customer data.CustomerData
	result := r.db.Where("code = ?", code).First(&customer)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &customer, nil
}
