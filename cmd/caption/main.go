package main

import (
    "log"
    "net/http"
)

func main() {
    hub := NewHub()
    go hub.Run()

    http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
        serveWs(hub, w, r)
    })
    http.HandleFunc("/audio", func(w http.ResponseWriter, r *http.Request) {
        handleAudioWS(hub, w, r)
    })

    log.Println("Caption service listening on :8090")
    if err := http.ListenAndServe(":8090", nil); err != nil {
        log.Fatal(err)
    }
}
