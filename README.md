# Block Watch Quality

Monitors Ethereum RPC provider quality by subscribing to `eth_subscribe newHeads` on multiple WebSocket endpoints concurrently. Tracks latency, missed blocks, and relative performance across providers.

## Requirements

- [Go 1.22+](https://golang.org/dl/)
- [Node.js 18+](https://nodejs.org/)
- [InfluxDB v2](https://docs.influxdata.com/influxdb/v2/) (local or cloud)

## Setup

### 1. Start InfluxDB

**Via Homebrew (recommended):**
```bash
brew install influxdb
brew services start influxdb

influx setup \
  --username admin \
  --password password123 \
  --org block-watch \
  --bucket rpc-quality \
  --token my-influx-token \
  --force
```

**Via Docker:**
```bash
docker compose up -d
```

**Via InfluxDB Cloud:** Sign up at [influxdb.com/cloud](https://cloud2.influxdata.com/signup), then update `influxdb.url` and `influxdb.token` in `config.yaml`.

### 2. Configure providers

Edit `config.yaml` and add your WebSocket RPC endpoints:

```yaml
providers:
  - name: "alchemy-mainnet"
    url: "wss://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY"
    chain_id: 1
  - name: "infura-mainnet"
    url: "wss://mainnet.infura.io/ws/v3/YOUR_API_KEY"
    chain_id: 1
```

You can add as many providers as you like. Each needs a unique `name` and a `wss://` URL.

### 3. Start the backend

```bash
cd backend
go mod tidy        # first run only — downloads dependencies
go run ./cmd/server -config ../config.yaml
```

The server starts on `http://localhost:8080`. You should see log output as blocks arrive.

### 4. Start the frontend

In a separate terminal:

```bash
cd frontend
npm install        # first run only
npm run dev
```

Open [http://localhost:5173](http://localhost:5173).

---

## Configuration reference

`config.yaml`:

| Field | Default | Description |
|-------|---------|-------------|
| `server.port` | `8080` | HTTP/WebSocket server port |
| `influxdb.url` | `http://localhost:8086` | InfluxDB base URL |
| `influxdb.token` | | InfluxDB auth token |
| `influxdb.org` | `block-watch` | InfluxDB organisation |
| `influxdb.bucket` | `rpc-quality` | InfluxDB bucket for all metrics |
| `aggregator.block_window_ms` | `5000` | How long (ms) to wait for all providers to report a block before computing relative latency |
| `providers[].name` | | Display name for the provider |
| `providers[].url` | | WebSocket RPC URL (`wss://...`) |
| `providers[].chain_id` | | EVM chain ID (1 = mainnet, 8453 = Base, 84532 = Base Sepolia, etc.) |

---

## Metrics collected

| Metric | Description |
|--------|-------------|
| **Receipt latency** | Time between the block's on-chain timestamp and when your node received the `newHead` event |
| **Relative latency** | Per block, how many ms behind the fastest provider each provider was |
| **Missed blocks** | Gaps in received block numbers (e.g. block 100 then 102 = block 101 missed) |
| **Connection health** | Whether the provider is connected, reconnection count, uptime % |

---

## Architecture

```
WSS RPC providers
      │  eth_subscribe newHeads (one goroutine per provider)
      ▼
 Subscriber goroutines
      │  chan BlockArrival
      ▼
  Aggregator (single goroutine)
  - collects arrivals per block number
  - waits block_window_ms then computes relative deltas
      │  chan AggregatedBlock
      ├──────────────────────────┐
      ▼                          ▼
 InfluxDB writes           WebSocket Hub
 (all 4 measurements)    (live push to browser)

 REST API  ←──── Flux queries ────  InfluxDB
    ▲
    │
 React frontend (http://localhost:5173)
```

## API endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/providers` | All providers and live connection state |
| `GET` | `/api/v1/providers/{name}/stats?from=&to=` | Latency percentiles, histogram, missed block count |
| `GET` | `/api/v1/blocks/relative?from=&to=&limit=` | Per-block relative arrival times across providers |
| `GET` | `/api/v1/blocks/missed?from=&to=` | Missed block events |
| `GET` | `/api/v1/health` | Backend and InfluxDB liveness |
| `WS`  | `/ws` | Live stream of block arrivals, provider status changes, missed blocks |
