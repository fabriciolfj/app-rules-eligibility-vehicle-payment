//go:build wireinject
// +build wireinject

package main

import (
	"rules-elegibility/adapters"
	"rules-elegibility/commons"
	"rules-elegibility/configuration"
	"rules-elegibility/controller"
	"rules-elegibility/customersave"
	"rules-elegibility/listeners"
	"rules-elegibility/processrisk"
	"rules-elegibility/producers"
	"rules-elegibility/repositories"

	"github.com/google/wire"
)

func InitController() (*controller.CustomerController, error) {
	wire.Build(
		configuration.ProviderDataBase,
		configuration.ProvideKafkaProperties,
		configuration.ProvideKafkaConfig,
		producers.ProviderRuleProcessProducer,
		repositories.ProviderCustomerRepository,
		adapters.ProviderSaveCustomerAdapter,
		adapters.ProviderNotifyCustomerCreatedAdapter,
		wire.Bind(new(customersave.CustomerSaveGateway), new(*adapters.SaveCustomerAdapter)),
		wire.Bind(new(customersave.NotifyCustomerCreatedGateway), new(*adapters.NotifyCustomerCreatedAdapter)),
		customersave.ProviderCustomerSaveUseCase,
		controller.ProviderCustomerController)

	return nil, nil
}

func provideAssess(
	minimumAge *processrisk.MinimumAgeUseCase,
	miniumIncome *processrisk.MinimumIncomeUseCase) []processrisk.AssessRisckUseCase {
	return []processrisk.AssessRisckUseCase{
		minimumAge,
		miniumIncome,
	}
}

func InitListenerProcessWire() (*listeners.CustomerCreatedListener, error) {
	wire.Build(
		configuration.ProvideKafkaProperties,
		configuration.ProvideKafkaConfig,
		configuration.ProviderDataBase,
		repositories.ProviderCustomerRepository,
		wire.Bind(new(commons.FindCustomerGateway), new(*adapters.FindCustomerAdapter)),
		adapters.ProviderFindCustomerAdapter,
		wire.Bind(new(processrisk.FindContractGateway), new(*adapters.FindContractAdapter)),
		adapters.ProviderFindContractAdapter,
		processrisk.ProviderMinimumAgeUsecase,
		processrisk.ProviderMinimumIncomeUseCase,
		provideAssess,
		processrisk.ProviderOrchestratorRiskUsecase,
		listeners.ProviderListenerCustomerCreated,
	)

	return nil, nil
}
