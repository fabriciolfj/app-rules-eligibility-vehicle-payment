package processrisk

import (
	"log"
	"rules-elegibility/commons"
)

type OrchestratorRiskUsecase struct {
	find     commons.FindCustomerGateway
	useCases []AssessRisckUseCase
}

func ProviderOrchestratorRiskUsecase(find commons.FindCustomerGateway, useCases []AssessRisckUseCase) *OrchestratorRiskUsecase {
	return &OrchestratorRiskUsecase{
		find:     find,
		useCases: useCases,
	}
}

// TODO colocar status colocar regras no contrato
func (orchestrator *OrchestratorRiskUsecase) ProcessCheck(code string) {
	customer, err := orchestrator.find.Process(code)
	if err != nil {
		log.Println("WARN: fail search customer {} ", err)
		return
	}

	for _, usecase := range orchestrator.useCases {
		err = usecase.ProcessCheck(customer)
		if err != nil {
			log.Printf("ERROR: fail check risk customer %s, details %s", customer.Code, err.Error())
			return
		}
	}

	log.Println("INFO: customer approved successfully {}", customer.Code)
}
