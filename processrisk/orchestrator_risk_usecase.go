package processrisk

import (
	"log"
)

type OrchestratorRiskUsecase struct {
	find     FindCustomerGateway
	useCases []AssessRisckUseCase
}

func ProviderOrchestratorRiskUsecase(find FindCustomerGateway, useCases []AssessRisckUseCase) *OrchestratorRiskUsecase {
	return &OrchestratorRiskUsecase{
		find:     find,
		useCases: useCases,
	}
}

func (orchestrator *OrchestratorRiskUsecase) ProcessCheck(code string) {
	customer, err := orchestrator.find.Process(code)
	if err != nil {
		log.Println("WARN: fail search customer {} ", err)
		return
	}

	for _, usecase := range orchestrator.useCases {
		err = usecase.ProcessCheck(customer)
		if err != nil {
			log.Println("ERROR: fail check risck customer %s, details %w", customer.Code, err.Error())
			return
		}
	}

	log.Println("INFO: customer approved successfully {}", customer.Code)
}
