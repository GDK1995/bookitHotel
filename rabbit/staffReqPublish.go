package rabbit

import (
	"fmt"

	"github.com/streadway/amqp"
)

func DeclareStaffReqPublish(ch *amqp.Channel) error {
	errThree := ch.ExchangeDeclare(
		"staff_exchange",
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
		"staff_join_queue",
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
		"staff.join",
		"staff_exchange",
		false,
		nil,
	)
	if errFive != nil {
		return errFive
	}

	return nil
}
