package adapters

import (
	"encoding/json"
	"log"
	"rules-elegibility/dtos"
	"rules-elegibility/entities"
	"rules-elegibility/producers"

	"github.com/magiconair/properties"
)

type NotifyCustomerCreatedAdapter struct {
	producer *producers.RuleProcessProducer
}

func ProviderNotifyCustomerCreatedAdapter(ruleProducer *producers.RuleProcessProducer) *NotifyCustomerCreatedAdapter {
	return &NotifyCustomerCreatedAdapter{
		producer: ruleProducer,
	}
}

func (notify NotifyCustomerCreatedAdapter) Process(customer *entities.Customer) {
	topic, _ := getTopic()
	dto := dtos.CustomerMessage{
		Code: customer.Code,
	}

	message, err := json.Marshal(dto)
	if err != nil {
		log.Println("ERROR: error marshalling customer message {}", err)
	}

	notify.producer.SendMessage(string(message), topic)
}

func getTopic() (string, error) {
	prod, err := properties.LoadFile("config.properties", properties.UTF8)
	if err != nil {
		panic(err)
	}

	topic := prod.GetString("topic.request.process.evaluate", "")
	if topic == "" {
		log.Println("WARN: no topic information provided")
	}

	return topic, nil
}
