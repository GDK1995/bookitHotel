package services

import (
	"bookitHotel/entitiesDTO"
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

type EventStaffRService interface {
	PublishJoinStaff(reqRes entitiesDTO.RequestResDTO) error
}

type eventStaffRService struct {
	channel    *amqp.Channel
	exchange   string
	routingKey string
}

func NewEventStaffRService(ch *amqp.Channel, exchange string, routingKey string) EventStaffRService {
	return &eventStaffRService{channel: ch, exchange: exchange, routingKey: routingKey}
}

func (eventStaffRService *eventStaffRService) PublishJoinStaff(reqRes entitiesDTO.RequestResDTO) error {
	body, err := json.Marshal(reqRes)
	if err != nil {
		return err
	}

	errTwo := eventStaffRService.channel.Publish(
		eventStaffRService.exchange,
		eventStaffRService.routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if errTwo != nil {
		fmt.Println("ошибка публикаций")
		return errTwo
	} else {
		fmt.Println("успешно опубликовано")
	}

	return err
}
