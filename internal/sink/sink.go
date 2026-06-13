package sink

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

type Sink interface {
	Publish(context.Context, parser.PBXRecord) error
	Name() string
	Close() error
}
type Multi struct{ sinks []Sink }

func NewMulti(s ...Sink) *Multi { return &Multi{sinks: s} }
func (m *Multi) Publish(ctx context.Context, r parser.PBXRecord) error {
	var errs []string
	for _, s := range m.sinks {
		if s == nil {
			continue
		}
		if err := s.Publish(ctx, r); err != nil {
			errs = append(errs, s.Name()+": "+err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}
func (m *Multi) Close() error {
	for _, s := range m.sinks {
		_ = s.Close()
	}
	return nil
}

type RabbitMQ struct {
	ch                     *amqp.Channel
	conn                   *amqp.Connection
	url, exchange, routing string
	retry                  int
	confirms               bool
}

// NewRabbitMQ creates a RabbitMQ sink. If dial fails, returns error.
func NewRabbitMQ(url, exchange, routing string, confirms bool, retry int) (*RabbitMQ, error) {
	r := &RabbitMQ{url: url, exchange: exchange, routing: routing, retry: retry, confirms: confirms}
	if err := r.dial(); err != nil {
		return nil, err
	}
	return r, nil
}

// NewReconnectingRabbitMQ creates a RabbitMQ sink that tolerates broker outages at startup.
// Publish will attempt to connect/reconnect before sending.
func NewReconnectingRabbitMQ(url, exchange, routing string, confirms bool, retry int) *RabbitMQ {
	return &RabbitMQ{url: url, exchange: exchange, routing: routing, retry: retry, confirms: confirms}
}

// dial connects (or reconnects) to RabbitMQ: dial, open channel, declare exchange.
func (r *RabbitMQ) dial() error {
	conn, err := amqp.Dial(r.url)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}
	if r.confirms {
		_ = ch.Confirm(false)
	}
	if err := ch.ExchangeDeclare(r.exchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return err
	}
	r.conn = conn
	r.ch = ch
	return nil
}

func (r *RabbitMQ) Name() string { return "rabbitmq" }
func (r *RabbitMQ) Publish(ctx context.Context, rec parser.PBXRecord) error {
	b, _ := rec.JSON()
	var err error
	attempts := r.retry + 1
	for i := 0; i < attempts; i++ {
		if r.ch == nil || r.conn == nil {
			// Connection lost — try reconnecting once
			if dErr := r.dial(); dErr != nil {
				err = fmt.Errorf("rabbitmq reconnect failed: %w", dErr)
				time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
				continue
			}
		}
		err = r.ch.PublishWithContext(ctx, r.exchange, r.routing, false, false, amqp.Publishing{ContentType: "application/json", Body: b, DeliveryMode: amqp.Persistent})
		if err == nil {
			return nil
		}
		// If it's a connection-level error, mark for reconnect on next attempt
		if isConnError(err) {
			_ = r.Close()
			r.ch = nil
			r.conn = nil
		}
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	return err
}
func (r *RabbitMQ) Close() error {
	if r.ch != nil {
		_ = r.ch.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}

// isConnError returns true if err indicates a closed/broken AMQP connection.
func isConnError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	// amqp-go Client.publish reports "channel/connection is not open"
	// on closed connections.
	return strings.Contains(s, "not open") || strings.Contains(s, "closed")
}

type Elasticsearch struct {
	endpoint string
	client   *http.Client
	retry    int
}

func NewElasticsearch(addrs []string, retry int) *Elasticsearch {
	ep := "http://localhost:9200"
	if len(addrs) > 0 {
		ep = strings.TrimRight(addrs[0], "/")
	}
	return &Elasticsearch{endpoint: ep, client: http.DefaultClient, retry: retry}
}
func (e *Elasticsearch) Name() string { return "elasticsearch" }
func (e *Elasticsearch) Publish(ctx context.Context, rec parser.PBXRecord) error {
	index := "pbx-cdr-" + rec.EventTime.Format("2006.01.02")
	meta := map[string]any{"index": map[string]any{"_index": index, "_id": rec.EventID}}
	mb, _ := json.Marshal(meta)
	rb, _ := json.Marshal(rec)
	body := append(append(mb, '\n'), append(rb, '\n')...)
	url := e.endpoint + "/_bulk"
	var last error
	for i := 0; i < e.retry+1; i++ {
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/x-ndjson")
		resp, err := e.client.Do(req)
		if err == nil && resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		if err != nil {
			last = err
		} else {
			last = fmt.Errorf("status %s", resp.Status)
		}
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	return last
}
func (e *Elasticsearch) Close() error { return nil }

type FlinkHTTP struct {
	URL    string
	Client *http.Client
	Retry  int
}

func (f *FlinkHTTP) Name() string { return "flink" }
func (f *FlinkHTTP) Publish(ctx context.Context, rec parser.PBXRecord) error {
	b, _ := json.Marshal(rec)
	c := f.Client
	if c == nil {
		c = http.DefaultClient
	}
	var last error
	for i := 0; i < f.Retry+1; i++ {
		req, _ := http.NewRequestWithContext(ctx, "POST", f.URL, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.Do(req)
		if err == nil && resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		if err == nil && resp.StatusCode/100 == 2 {
			return nil
		}
		if err != nil {
			last = err
		} else {
			last = fmt.Errorf("status %s", resp.Status)
		}
	}
	return last
}
func (f *FlinkHTTP) Close() error { return nil }
