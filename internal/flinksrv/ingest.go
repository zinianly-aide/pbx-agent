package flinksrv

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

// registerIngestRoutes adds the ingest endpoints.
func registerIngestRoutes(rg *gin.RouterGroup, agg *Aggregator) {
	rg.POST("/ingest", ingestHandler(agg))
}

func ingestHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		var rec parser.PBXRecord
		if err := c.ShouldBindJSON(&rec); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
			return
		}
		agg.Ingest(rec)
		c.JSON(http.StatusAccepted, gin.H{"status": "ok", "event_id": rec.EventID})
	}
}

// StartRabbitMQConsumer starts a goroutine that consumes PBX records from RabbitMQ.
// It processes messages from the pbx.cdr topic exchange, deserializes them as
// PBXRecord JSON, and feeds them into the aggregator.
func StartRabbitMQConsumer(ctx context.Context, url, exchange, routingKey string, agg *Aggregator) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
			if err := consumeRabbitMQ(ctx, url, exchange, routingKey, agg); err != nil {
				log.Printf("flinksrv rabbitmq consumer error: %v (reconnecting in 5s)", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
				}
			}
		}
	}()
}

func consumeRabbitMQ(ctx context.Context, url, exchange, routingKey string, agg *Aggregator) error {
	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}

	q, err := ch.QueueDeclare("", false, false, true, false, nil)
	if err != nil {
		return err
	}

	if err := ch.QueueBind(q.Name, routingKey, exchange, false, nil); err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				return nil
			}
			var rec parser.PBXRecord
			if err := json.Unmarshal(msg.Body, &rec); err != nil {
				log.Printf("flinksrv: bad message: %v", err)
				continue
			}
			agg.Ingest(rec)
		}
	}
}
