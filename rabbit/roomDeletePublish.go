package rabbit

import (
	"fmt"

	"github.com/streadway/amqp"
)

func DeclareRoomDeletePub(ch *amqp.Channel) error {
	errThree := ch.ExchangeDeclare(
		"hotel.event",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if errThree != nil {
		fmt.Println("Exchange declare error ", errThree)
		return errThree
	}

	return nil
}
