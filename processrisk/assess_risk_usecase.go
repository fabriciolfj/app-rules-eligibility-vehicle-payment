package processrisk

import "rules-elegibility/entities"

type AssessRisckUseCase interface {
	ProcessCheck(customer *entities.Customer) error
}
