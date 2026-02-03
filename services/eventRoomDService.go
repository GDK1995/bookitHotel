package services

import (
	"bookitHotel/entitiesDTO"
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

type RoomDService interface {
	PublishRoomDeleteEvent(hotelID entitiesDTO.HotelIDs) error
}

type roomDService struct {
	channel    *amqp.Channel
	exchange   string
	routingKey string
}

func NewRoomDService(ch *amqp.Channel, exchange string, routingKey string) RoomDService {
	return &roomDService{channel: ch, exchange: exchange, routingKey: routingKey}
}

func (roomDService *roomDService) PublishRoomDeleteEvent(hotelID entitiesDTO.HotelIDs) error {
	fmt.Println("hotelID", hotelID)
	body, err := json.Marshal(hotelID)
	if err != nil {
		return err
	}

	errTwo := roomDService.channel.Publish(
		roomDService.exchange,
		roomDService.routingKey,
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
