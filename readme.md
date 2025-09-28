
# AI-Powered Live Captioning Service — README

## Overview

This project implements an **AI-powered live captioning service** for video calls. It integrates **WebRTC (Pion)** for real-time audio/video communication, a **speech-to-text (STT) engine** for transcription, and delivers captions to users via **WebSockets**. To balance low latency with durability, it uses **Redis** for instant fanout and **Kafka** for logging and analytics.

## System Architecture

```
[User A]  [User B]                      +-----------------+
   \         /                          |   STT Service   |
    \       /  WebRTC (Pion) ---> [SFU/Media Server] ---->| (streams audio) |
     \     /                            +-----------------+
      \   /                                       |
      (video/audio)                               | transcribed captions (proto/json)
       \ /                                        v
  [WebSocket / Caption API Layer]  <--- Redis Pub/Sub channels  <---  STT Service
        |             ^                                    |
        |             | (subscribe)                        |
        v             |                                    v
   WebSocket -> Clients (receive caption)         Kafka Producer -> Kafka cluster
                                                (topics: captions.raw, captions.processed)
                                                       |
                                                       v
                                                Consumers:
                                           - Persist to object store/DB
                                           - Analytics / search index
                                           - Replay microservice
```

## Components

* **WebRTC (Pion)**: Handles peer-to-peer video/audio streams, routed through an SFU (Selective Forwarding Unit) media server.
* **STT Service**: Converts audio to live captions using Deepgram or a custom model.
* **Redis**: Provides ultra-low-latency Pub/Sub or Streams for real-time caption distribution.
* **Kafka**: Provides durable logging, ordering, and replay of caption events.
* **WebSocket API Layer**: Delivers captions to users instantly.
* **Storage & Analytics**: Stores finalized captions and runs analytics/search queries.
* **Prometheus/Grafana**: Provides system monitoring and visualization.

## Redis Usage

* **Pub/Sub** for immediate caption fanout to WebSocket servers.
* **Streams** for recovery and replay if servers disconnect.
* **Key Patterns**:

  * `room:{roomID}:channel` — Pub/Sub channel for caption events.
  * `session:{userID}` — Hash for user session metadata.
  * `room:{roomID}:participants` — Set of participants in a call.

## Kafka Usage

* **Topics**:

  * `captions.raw` — Raw STT transcription output.
  * `captions.processed` — Enriched/final captions with punctuation or diarization.
* **Partitioning**:

  * Partitioned by `room_id` to preserve message order per call.
* **Consumers**:

  * **Persistence Consumer** — Writes captions to DB or object storage.
  * **Analytics Consumer** — Generates metrics (accuracy, latency, speaker stats).
  * **Replay Consumer** — Supports playback of past captions for recorded sessions.

## Reliability & Flow

* Redis ensures <100ms caption delivery for active users.
* Kafka ensures durability, replay, and scalability for analytics.
* STT service publishes to **both Redis (fast)** and **Kafka (durable)** in parallel.

## Monitoring

* **Latency metrics**: Time from audio ingestion → caption displayed.
* **Redis metrics**: Pub/Sub throughput, memory usage.
* **Kafka metrics**: Lag per partition, throughput, consumer health.
* **WebSocket metrics**: Active connections, delivery success rate.
* Use **Prometheus exporters** for Redis and Kafka, dashboards in Grafana.

## Kubernetes Deployment Notes

* **WebRTC/SFU**: Deploy as a StatefulSet or Deployment with scaling.
* **STT service**: Deployment with HPA based on CPU load.
* **Redis**: StatefulSet with persistence or use a managed Redis service.
* **Kafka**: Deploy via Strimzi operator or use managed Kafka (Confluent/AWS MSK).
* **WebSocket API Layer**: Stateless Deployment with autoscaling.
* **Network policies**: Restrict inter-service communication; enforce TLS.

---

This README provides both the architecture diagram and explanations for Redis, Kafka, WebRTC, and WebSocket integration, making it easier for teams to understand how captions flow through the system.
