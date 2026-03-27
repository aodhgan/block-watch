package metrics

import (
	"context"
	"fmt"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/query"
)

// InfluxClient wraps the InfluxDB v2 client with write and query helpers.
type InfluxClient struct {
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
	queryAPI api.QueryAPI
	org      string
	bucket   string
}

// NewInfluxClient creates a new InfluxDB client.
func NewInfluxClient(url, token, org, bucket string) *InfluxClient {
	client := influxdb2.NewClient(url, token)
	return &InfluxClient{
		client:   client,
		writeAPI: client.WriteAPIBlocking(org, bucket),
		queryAPI: client.QueryAPI(org),
		org:      org,
		bucket:   bucket,
	}
}

// Close releases resources held by the client.
func (c *InfluxClient) Close() {
	c.client.Close()
}

// Ping checks connectivity to InfluxDB. Returns nil on success.
func (c *InfluxClient) Ping(ctx context.Context) error {
	ok, err := c.client.Ping(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("influxdb ping returned false")
	}
	return nil
}

// WriteReceiptLatency writes a block_receipt_latency point.
func (c *InfluxClient) WriteReceiptLatency(provider string, chainID int, blockNumber uint64, latencyMs float64, t time.Time) error {
	p := influxdb2.NewPointWithMeasurement("block_receipt_latency").
		AddTag("provider", provider).
		AddTag("chain_id", fmt.Sprintf("%d", chainID)).
		AddField("latency_ms", latencyMs).
		AddField("block_number", int64(blockNumber)).
		SetTime(t)
	return c.writeAPI.WritePoint(context.Background(), p)
}

// WriteRelativeLatency writes a block_relative_latency point.
func (c *InfluxClient) WriteRelativeLatency(provider string, chainID int, blockNumber uint64, deltaMs float64, isFastest bool, t time.Time) error {
	fastest := "false"
	if isFastest {
		fastest = "true"
	}
	p := influxdb2.NewPointWithMeasurement("block_relative_latency").
		AddTag("provider", provider).
		AddTag("chain_id", fmt.Sprintf("%d", chainID)).
		AddTag("is_fastest", fastest).
		AddField("delta_ms", deltaMs).
		AddField("block_number", int64(blockNumber)).
		SetTime(t)
	return c.writeAPI.WritePoint(context.Background(), p)
}

// WriteBlockGap writes a block_gaps point when a missed block is detected.
func (c *InfluxClient) WriteBlockGap(provider string, chainID int, expectedBlock uint64, gapSize int64, t time.Time) error {
	p := influxdb2.NewPointWithMeasurement("block_gaps").
		AddTag("provider", provider).
		AddTag("chain_id", fmt.Sprintf("%d", chainID)).
		AddField("expected_block", int64(expectedBlock)).
		AddField("gap_size", gapSize).
		SetTime(t)
	return c.writeAPI.WritePoint(context.Background(), p)
}

// WriteProviderHealth writes a provider_health point.
func (c *InfluxClient) WriteProviderHealth(provider string, chainID int, isConnected bool, reconnectCount int, uptimePct float64, t time.Time) error {
	connected := int64(0)
	if isConnected {
		connected = 1
	}
	p := influxdb2.NewPointWithMeasurement("provider_health").
		AddTag("provider", provider).
		AddTag("chain_id", fmt.Sprintf("%d", chainID)).
		AddField("is_connected", connected).
		AddField("reconnect_count", int64(reconnectCount)).
		AddField("uptime_percent", uptimePct).
		SetTime(t)
	return c.writeAPI.WritePoint(context.Background(), p)
}

// QueryResult runs a raw Flux query and returns the result tables.
func (c *InfluxClient) QueryResult(ctx context.Context, flux string) (*api.QueryTableResult, error) {
	result, err := c.queryAPI.Query(ctx, flux)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryRows runs a Flux query and returns all rows as a slice of maps.
func (c *InfluxClient) QueryRows(ctx context.Context, flux string) ([]map[string]interface{}, error) {
	result, err := c.queryAPI.Query(ctx, flux)
	if err != nil {
		return nil, err
	}
	var rows []map[string]interface{}
	for result.Next() {
		row := make(map[string]interface{})
		for k, v := range result.Record().Values() {
			row[k] = v
		}
		row["_value"] = result.Record().Value()
		row["_time"] = result.Record().Time()
		rows = append(rows, row)
	}
	if err := result.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}

// QuerySingleFloat runs a Flux query expected to return a single float64.
func (c *InfluxClient) QuerySingleFloat(ctx context.Context, flux string) (float64, error) {
	result, err := c.queryAPI.Query(ctx, flux)
	if err != nil {
		return 0, err
	}
	if result.Next() {
		if v, ok := result.Record().Value().(float64); ok {
			return v, result.Err()
		}
	}
	return 0, result.Err()
}

// QuerySingleInt runs a Flux query expected to return a single int64.
func (c *InfluxClient) QuerySingleInt(ctx context.Context, flux string) (int64, error) {
	result, err := c.queryAPI.Query(ctx, flux)
	if err != nil {
		return 0, err
	}
	defer result.Close()
	if result.Next() {
		switch v := result.Record().Value().(type) {
		case int64:
			return v, result.Err()
		case float64:
			return int64(v), result.Err()
		}
	}
	return 0, result.Err()
}

// IterRows runs a Flux query and calls fn for each record.
func (c *InfluxClient) IterRows(ctx context.Context, flux string, fn func(*query.FluxRecord)) error {
	result, err := c.queryAPI.Query(ctx, flux)
	if err != nil {
		return err
	}
	defer result.Close()
	for result.Next() {
		fn(result.Record())
	}
	return result.Err()
}
