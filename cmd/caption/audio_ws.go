package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"

    "github.com/gorilla/websocket"
    "livecaption/pkg/shared/models"
)

func handleAudioWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
    c, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println("upgrade:", err)
        return
    }
    defer c.Close()

    // Read binary audio frames; for now mock STT per frame and broadcast
    for {
        mt, message, err := c.ReadMessage()
        if err != nil {
            return
        }
        if mt != websocket.BinaryMessage {
            continue
        }
        text := mockSTT(message)
        evt := models.CaptionEvent{
            RoomID:    r.URL.Query().Get("room_id"),
            Participant: r.URL.Query().Get("participant"),
            Text:      text,
            Language:  "en",
            Timestamp: time.Now().UTC(),
        }
        b, _ := json.Marshal(evt)
        hub.BroadcastJSON(b)
    }
}
