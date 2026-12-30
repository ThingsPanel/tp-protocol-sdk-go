package tpprotocolsdkgo

import (
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// MQTT客户端结构体
type MQTTClient struct {
	client  mqtt.Client
	initErr error
}

// 创建新的MQTT客户端
func NewMQTTClient(broker string, username string, password string) *MQTTClient {
	return newMQTTClient(broker, username, password, rand.Reader)
}

// randomMQTTClientID independently implements the RFC 4122 UUID version 4
// bit layout. The source is cryptographic randomness; never substitute a
// predictable or empty ID if entropy is unavailable.
func randomMQTTClientID(entropy io.Reader) (string, error) {
	var id [16]byte
	if _, err := io.ReadFull(entropy, id[:]); err != nil {
		return "", fmt.Errorf("generate MQTT client ID: %w", err)
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:]), nil
}

func newMQTTClient(broker, username, password string, entropy io.Reader) *MQTTClient {
	clientID, err := randomMQTTClientID(entropy)
	if err != nil {
		// Preserve the public constructor signature. The unusable client fails
		// immediately on every operation, before any broker interaction.
		return &MQTTClient{initErr: err}
	}
	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(clientID)
	opts.SetAutoReconnect(true) // 启用自动重新连接
	opts.SetUsername(username)
	opts.SetPassword(password)
	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		log.Printf("连接丢失: %v", err)
	})

	client := mqtt.NewClient(opts)
	return &MQTTClient{client: client}
}

// 连接到MQTT代理，如果连接失败则重试100次
func (client *MQTTClient) Connect() error {
	if client.initErr != nil {
		return client.initErr
	}
	for retry := 0; retry < 100; retry++ {
		if token := client.client.Connect(); token.Wait() && token.Error() == nil {
			return nil
		}
		log.Printf("连接失败, 尝试重新连接, 尝试 #%d...", retry+1)
		time.Sleep(6 * time.Second) // 等待6秒后重试
	}
	return fmt.Errorf("连接失败: 达到最大重试次数")
}

// 发布消息到指定主题
func (client *MQTTClient) Publish(topic string, payload string, qos uint8) error {
	if client.initErr != nil {
		return client.initErr
	}
	token := client.client.Publish(topic, qos, false, payload)
	token.Wait()
	return token.Error()
}

// 订阅指定主题，并提供一个处理接收到消息的回调函数
func (client *MQTTClient) Subscribe(topic string, callback mqtt.MessageHandler, qos uint8) error {
	if client.initErr != nil {
		return client.initErr
	}
	if token := client.client.Subscribe(topic, qos, callback); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

// 发送在线离线消息status 1-在线 0-离线
func (client *MQTTClient) SendStatus(deviceID string, status string) (err error) {
	if client.initErr != nil {
		return client.initErr
	}
	// 校验参数
	if deviceID == "" {
		return fmt.Errorf("deviceID不能为空")
	}
	if status != "1" && status != "0" {
		return fmt.Errorf("status只能为1或0")
	}
	token := client.client.Publish("devices/status/"+deviceID, 1, false, []byte(status))
	token.Wait()
	return token.Error()
}
