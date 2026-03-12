# War-Meet

A lightweight, air-gap-ready meeting app using **WebSocket relay only** (no WebRTC). One port, one binary, works behind NAT.

## Features

- **Single port (8080)** — HTTP and WebSocket on the same port; frontend and backend in one container.
- **No WebRTC** — No STUN, TURN, or ICE. All media is captured in the browser, encoded (WebM), and relayed via WebSocket. Works everywhere, including behind NAT and in air-gapped networks.
- **Short links** — Create a meeting to get an 8-character room ID (e.g. `/r/Ab3xY9k2`). Share the link to invite others.
- **Audio, video, screen share** — getUserMedia and getDisplayMedia; MediaRecorder sends chunks; server relays to other participants.
- **Vanilla frontend** — Web Components, no framework, no npm runtime dependencies. Mobile-friendly.

## Quick start

### Run locally

```bash
go build -o server ./cmd/server
./server
```

Open http://localhost:8080 — create a meeting or join with a room ID.

### Run with Docker

```bash
docker build -t war-meet .
docker run -p 8080:8080 war-meet
```

### Run on Kubernetes

One service, one container port:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: war-meet
spec:
  ports:
    - port: 8080
      targetPort: 8080
  selector:
    app: war-meet
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: war-meet
spec:
  replicas: 1
  selector:
    matchLabels:
      app: war-meet
  template:
    metadata:
      labels:
        app: war-meet
    spec:
      containers:
        - name: war-meet
          image: your-registry/war-meet:latest
          ports:
            - containerPort: 8080
          resources:
            requests:
              cpu: 50m
              memory: 100Mi
            limits:
              cpu: 100m
              memory: 128Mi
```

## Air-gap and NAT

- **No internet required at runtime** — The app does not call any external API, STUN, TURN, or CDN. All traffic is between clients and this server on the same network.
- **NAT-friendly** — Clients only need an outbound connection to the server (e.g. `http://server:8080`). No inbound ports or NAT traversal.
- **Image for air-gap** — Build the image where you have Go/Docker (or use CI), then transfer the image into the air-gapped environment (export/import or internal registry). At runtime the pod does not need outbound internet.

## API

- `GET /` — Landing (create or join).
- `GET /r/:id` — Room page; client connects via WebSocket and joins room `id`.
- `GET /api/create` — Returns `{ "room": "<8-char-id>" }`. Use this to create a new meeting link.
- `WS /ws` — WebSocket. First message must be `{ "type": "join", "room": "<id>" }`. Server replies with `{ "type": "joined", "peerId", "peers" }` and relays all messages to other peers in the room (with `from` added).

## Configuration

- **Port** — Server listens on `:8080`. Override with `PORT` if you add support in code.
- **Resource limits** — Designed for 50m CPU and 100Mi RAM; limit participants per room (default 10) to stay within budget.

## Development

```bash
go test ./...
go run ./cmd/server
```

## CI

GitHub Actions (`.github/workflows/ci.yml`):

- **Lint** — golangci-lint.
- **Test** — `go test ./...`.
- **Build** — Builds the binary.
- **Docker** — On push to `main`/`master` or tags: build and push to Docker Hub. Set secrets `DOCKER_HUB_USERNAME` and `DOCKER_HUB_TOKEN`.

## License

MIT
