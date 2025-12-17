package adapters

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"rules-elegibility/entities"
	"time"
)

type FindContractAdapter struct {
	httpClient *http.Client
}

func ProviderFindContractAdapter() *FindContractAdapter {
	return &FindContractAdapter{
		httpClient: &http.Client{
			Timeout: time.Second * 10,
		},
	}
}

func (adapter *FindContractAdapter) GetContract(customer *entities.Customer) (*entities.Contract, error) {
	req, err := adapter.getRequest(customer)

	if err != nil {
		log.Println("fail create request {}", err.Error())
		return nil, err
	}

	resp, err := adapter.httpClient.Do(req)
	if err != nil {
		log.Println("fail get contract {}", err.Error())
		return nil, err
	}

	defer resp.Body.Close()

	var contract entities.Contract
	if err := json.NewDecoder(resp.Body).Decode(&contract); nil != err {
		log.Println("fail decode response {}", err.Error())
		return nil, err
	}

	return &contract, nil
}

func (adapter *FindContractAdapter) getRequest(customer *entities.Customer) (*http.Request, error) {
	baseUrl := os.Getenv("BASE_URL")
	if baseUrl == "" {
		baseUrl = "http://127.0.0.1:9001"
	}

	url := fmt.Sprintf("%s/api/v1/contracts/%s", baseUrl, customer.Document)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Println("fail create request {}", err.Error())
		return nil, err
	}

	return req, nil
}
