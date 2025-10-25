package kafka

import (
    "context"
    "encoding/json"
    "time"

    kfk "github.com/segmentio/kafka-go"

    "livecaption/pkg/shared/config"
    "livecaption/pkg/shared/models"
)

// NewWriter creates a kafka writer configured for the captions topic or provided topic
func NewWriter(topic string) *kfk.Writer {
    if topic == "" {
        if config.AppName == "" {
            config.Load()
        }
        topic = config.KafkaTopicCaptions
    }
    return &kfk.Writer{
        Addr:         kfk.TCP(config.KafkaBrokers...),
        Topic:        topic,
        Balancer:     &kfk.LeastBytes{},
        RequiredAcks: kfk.RequireOne,
        BatchTimeout: 50 * time.Millisecond,
    }
}

// PublishCaptionEvent encodes and publishes an event
func PublishCaptionEvent(ctx context.Context, w *kfk.Writer, evt models.CaptionEvent) error {
    b, err := json.Marshal(evt)
    if err != nil {
        return err
    }
    return w.WriteMessages(ctx, kfk.Message{Value: b})
}
