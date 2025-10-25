package main

import (
    "context"
    "encoding/json"
    "log"
    "os"
    "time"

    skafka "livecaption/pkg/shared/kafka"
)

func main() {
    // topic/group from env via shared config is handled by caller; we pass explicit
    topic := "captions"
    group := "kafkalog"

    r := skafka.NewReader(topic, group)
    defer r.Close()

    // open JSONL file
    f, err := os.OpenFile("captions.log.jsonl", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    log.Println("kafkalog consuming from topic:", topic)
    ctx := context.Background()
    for {
        msg, err := r.ReadMessage(ctx)
        if err != nil {
            log.Println("read error:", err)
            time.Sleep(time.Second)
            continue
        }
        // keep as raw JSON to file
        var js map[string]any
        if err := json.Unmarshal(msg.Value, &js); err != nil {
            log.Println("bad json:", err)
            continue
        }
        enc, _ := json.Marshal(js)
        enc = append(enc, '\n')
        if _, err := f.Write(enc); err != nil {
            log.Println("write error:", err)
        }
    }
}
