package services

import (
	"bookitHotel/entitiesDTO"
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

type RoomCountService interface {
	PublishRoomCountEvent(roomCountDTO entitiesDTO.RoomCountDTO) error
}

type roomCountService struct {
	channel    *amqp.Channel
	exchange   string
	routingKey string
}

func NewRoomCountService(ch *amqp.Channel, exchange string, routingKey string) RoomCountService {
	return &roomCountService{channel: ch, exchange: exchange, routingKey: routingKey}
}

func (roomCountService *roomCountService) PublishRoomCountEvent(roomCountDTO entitiesDTO.RoomCountDTO) error {
	fmt.Println("roomCountDTO", roomCountDTO)
	body, err := json.Marshal(roomCountDTO)
	if err != nil {
		return err
	}

	errTwo := roomCountService.channel.Publish(
		roomCountService.exchange,
		roomCountService.routingKey,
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
