package xpulsar

import (
	"github.com/apache/pulsar-client-go/pulsar"
	"testing"
)

func Test_Producer(t *testing.T) {
	client, err := pulsar.NewClient(pulsar.ClientOptions{
		URL:    "",
		Logger: nil,
	})
	if err != nil {
		panic(err)
	}
	_, _ = client.CreateProducer(pulsar.ProducerOptions{
		Topic:                           "",
		Name:                            "",
		Properties:                      nil,
		SendTimeout:                     0,
		DisableBlockIfQueueFull:         false,
		MaxPendingMessages:              0,
		HashingScheme:                   0,
		CompressionType:                 0,
		CompressionLevel:                0,
		MessageRouter:                   nil,
		DisableBatching:                 false,
		BatchingMaxPublishDelay:         0,
		BatchingMaxMessages:             0,
		BatchingMaxSize:                 0,
		Interceptors:                    nil,
		Schema:                          nil,
		MaxReconnectToBroker:            nil,
		BatcherBuilderType:              0,
		PartitionsAutoDiscoveryInterval: 0,
		Encryption:                      nil,
	})
}

func Test_Consumer(t *testing.T) {
	client, err := pulsar.NewClient(pulsar.ClientOptions{
		URL:    "",
		Logger: nil,
	})
	if err != nil {
		panic(err)
	}
	c, err := client.Subscribe(pulsar.ConsumerOptions{
		Topic:                          "",
		Topics:                         nil,
		TopicsPattern:                  "",
		AutoDiscoveryPeriod:            0,
		SubscriptionName:               "",
		Properties:                     nil,
		SubscriptionProperties:         nil,
		Type:                           0,
		SubscriptionInitialPosition:    0,
		DLQ:                            nil,
		KeySharedPolicy:                nil,
		RetryEnable:                    false,
		MessageChannel:                 nil,
		ReceiverQueueSize:              0,
		NackRedeliveryDelay:            0,
		Name:                           "",
		ReadCompacted:                  false,
		ReplicateSubscriptionState:     false,
		Interceptors:                   nil,
		Schema:                         nil,
		MaxReconnectToBroker:           nil,
		Decryption:                     nil,
		EnableDefaultNackBackoffPolicy: false,
		NackBackoffPolicy:              nil,
	})
	println(c)
}
