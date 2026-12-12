package mqx

import (
	"context"
	"fmt"
	"time"

	"esx/pkg/lifecycle"
	"esx/pkg/outboxx"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
)

// ProducerConfig 生产者配置
type ProducerConfig struct {
	NameServer  string // NameServer 地址
	GroupName   string // 生产者组名
	Retry       int    // 重试次数
	SendTimeout int    // 发送超时(毫秒)
}

// Producer RocketMQ 生产者封装
type Producer struct {
	p rocketmq.Producer
}

// NewProducer 创建进程级生产者，由 lifecycle 在投递停止后统一关闭。
func NewProducer(config ProducerConfig) (*Producer, error) {
	opts := []producer.Option{
		producer.WithNameServer([]string{config.NameServer}),
		producer.WithGroupName(config.GroupName),
		producer.WithRetry(config.Retry),
	}
	if config.SendTimeout > 0 {
		opts = append(opts, producer.WithSendMsgTimeout(time.Duration(config.SendTimeout)*time.Millisecond))
	}
	p, err := rocketmq.NewProducer(opts...)
	if err != nil {
		return nil, err
	}

	if err := p.Start(); err != nil {
		return nil, err
	}

	producer := &Producer{p: p}
	lifecycle.TrackResource(producer)
	return producer, nil
}

// NewOutboxRelay 让已提交的事件经 RocketMQ 同步投递。未配置 MQ 时仍写 outbox，
// StartRelay 对 nil 为空操作，后续启用投递时能处理积压。
func NewOutboxRelay(mq ProducerConfig, store outboxx.Store, cfg outboxx.RelayConfig) (*outboxx.Relay, error) {
	if mq.NameServer == "" {
		return nil, nil
	}
	p, err := NewProducer(mq)
	if err != nil {
		return nil, fmt.Errorf("%s RocketMQ producer: %w", cfg.Service, err)
	}
	return outboxx.NewRelay(store, p, cfg)
}

// Publish 只有在 broker 确认接收后才向 outbox 报告成功。
func (p *Producer) Publish(ctx context.Context, record outboxx.Record) error {
	_, err := p.Send(ctx, Message{Topic: record.Topic, Tag: record.Tag, Key: record.Key, Body: record.Payload})
	return err
}

// Message contains the transport metadata needed by event producers.
type Message struct {
	Topic      string
	Tag        string
	Key        string
	Body       []byte
	Properties map[string]string
}

// BuildMessage converts the transport-neutral input into a RocketMQ message.
func BuildMessage(input Message) (*primitive.Message, error) {
	if input.Topic == "" {
		return nil, fmt.Errorf("mqx: topic is required")
	}
	if len(input.Body) == 0 {
		return nil, fmt.Errorf("mqx: body is required")
	}
	msg := &primitive.Message{Topic: input.Topic, Body: input.Body}
	if len(input.Properties) > 0 {
		msg.WithProperties(input.Properties)
	}
	if input.Tag != "" {
		msg.WithTag(input.Tag)
	}
	if input.Key != "" {
		msg.WithKeys([]string{input.Key})
	}
	return msg, nil
}

// Send synchronously publishes a message and treats non-SendOK broker replies
// as failures. Callers may only acknowledge work after this method succeeds.
func (p *Producer) Send(ctx context.Context, input Message) (*primitive.SendResult, error) {
	msg, err := BuildMessage(input)
	if err != nil {
		return nil, err
	}
	result, err := p.p.SendSync(ctx, msg)
	if err != nil {
		return nil, err
	}
	if result == nil || result.Status != primitive.SendOK {
		return result, fmt.Errorf("mqx: broker did not acknowledge message")
	}
	return result, nil
}

// Close 在投递停止后关闭生产者，刷出待发送的消息。
func (p *Producer) Close() error {
	return p.p.Shutdown()
}
