package rabbit

import (
	"fmt"

	"github.com/streadway/amqp"
)

func DeclareRoomCountPub(ch *amqp.Channel) error {
	errThree := ch.ExchangeDeclare(
		"room_exchange",
		"direct",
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

	q, errFour := ch.QueueDeclare(
		"room_count_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if errFour != nil {
		return errFour
	}

	errFive := ch.QueueBind(
		q.Name,
		"room.count",
		"room_exchange",
		false,
		nil,
	)
	if errFive != nil {
		return errFive
	}

	return nil
}
