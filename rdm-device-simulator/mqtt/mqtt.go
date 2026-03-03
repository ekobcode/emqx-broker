package mqtt

import (
	"fmt"
	"log"

	"rdm-device-simulator/config"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	Conn paho.Client
}

func New(cfg *config.Config) *Client {

	opts := paho.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("%s:%s", cfg.MQTTBroker, cfg.MQTTPort))
	opts.SetClientID(cfg.ClientID)
	opts.SetUsername(cfg.MQTTUser)
	opts.SetPassword(cfg.MQTTPass)
	opts.SetAutoReconnect(true)
	opts.SetCleanSession(true)

	client := paho.NewClient(opts)

	token := client.Connect()
	token.Wait()

	if token.Error() != nil {
		log.Fatal("MQTT connection failed:", token.Error())
	}

	fmt.Println("Connected to MQTT broker")

	return &Client{Conn: client}
}

func (c *Client) Publish(topic string, payload string) {
	token := c.Conn.Publish(topic, 1, false, payload)
	token.Wait()
}

func (c *Client) Subscribe(topic string, handler func(topic string, payload string)) error {
	token := c.Conn.Subscribe(topic, 1, func(_ paho.Client, msg paho.Message) {
		handler(msg.Topic(), string(msg.Payload()))
	})
	token.Wait()
	return token.Error()
}
