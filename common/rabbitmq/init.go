package rabbitmq

import "log"

var (
	RMQMessage *RabbitMQ
)

func InitRabbitMQ() error {
	var err error
	RMQMessage, err = NewWorkRabbitMQ("Message")
	if err != nil {
		return err
	}
	go RMQMessage.Consume(MQMessage)
	return nil
}

func DestroyRabbitMQ() {
	if RMQMessage == nil {
		return
	}
	if err := RMQMessage.channel.Cancel("", false); err != nil {
		log.Printf("cancel rabbitmq consumer failed: %v", err)
	}
	RMQMessage.Destroy()
}
