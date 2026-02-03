package rabbit

import (
	"github.com/streadway/amqp"
)

func DeclareStaffReqQueue(ch *amqp.Channel) (<-chan amqp.Delivery, error) {
	_, errFour := ch.QueueDeclare(
		"staff_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if errFour != nil {
		return nil, errFour
	}

	msgs, _ := ch.Consume(
		"staff_queue",
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	return msgs, nil
}
