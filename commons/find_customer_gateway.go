package commons

import "rules-elegibility/entities"

type FindCustomerGateway interface {
	Process(code string) (*entities.Customer, error)
}
