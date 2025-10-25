package kafka

import (
    "encoding/json"

    kfk "github.com/segmentio/kafka-go"

    "livecaption/pkg/shared/config"
    "livecaption/pkg/shared/models"
)

// NewReader creates a kafka reader for a topic and group
func NewReader(topic, group string) *kfk.Reader {
    if config.AppName == "" {
        config.Load()
    }
    return kfk.NewReader(kfk.ReaderConfig{
        Brokers:  config.KafkaBrokers,
        Topic:    topic,
        GroupID:  group,
        MinBytes: 1,
        MaxBytes: 10e6,
    })
}

// DecodeCaptionEvent decodes a kafka message value into a CaptionEvent
func DecodeCaptionEvent(msg kfk.Message) (models.CaptionEvent, error) {
    var evt models.CaptionEvent
    err := json.Unmarshal(msg.Value, &evt)
    return evt, err
}