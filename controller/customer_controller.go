package controller

import (
	"encoding/json"
	"log"
	"net/http"
	"rules-elegibility/customersave"
	"rules-elegibility/dtos"
)

type CustomerController struct {
	useCaseSave *customersave.CustomerSaveUseCase
}

func ProviderCustomerController(uc *customersave.CustomerSaveUseCase) *CustomerController {
	return &CustomerController{
		useCaseSave: uc,
	}
}

func (controller *CustomerController) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var request dtos.CustomerRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	log.Printf("INFO: receive payload: %s", request)
	if err != nil {
		badRequest(w, err)
	}

	err = controller.useCaseSave.Execute(request.ToEntity())
	if err != nil {
		serverError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func serverError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func badRequest(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}
