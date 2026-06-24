package app

import (
	"context"
	"fmt"
	"github.com/zinianly-aide/pbx-agent/internal/checkpoint"
	"github.com/zinianly-aide/pbx-agent/internal/config"
	"github.com/zinianly-aide/pbx-agent/internal/failedevents"
	"github.com/zinianly-aide/pbx-agent/internal/flinksrv"
	"github.com/zinianly-aide/pbx-agent/internal/logbuf"
	"github.com/zinianly-aide/pbx-agent/internal/metrics"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
	"github.com/zinianly-aide/pbx-agent/internal/sink"
	"github.com/zinianly-aide/pbx-agent/internal/tail"
	"github.com/zinianly-aide/pbx-agent/internal/web"
	"time"
)

type App struct {
	Config       config.Config
	Metrics      *metrics.Metrics
	Logs         *logbuf.Buffer
	Checkpoint   *checkpoint.Store
	FailedEvents *failedevents.Queue
	sinks        *sink.Multi
	fluentParser *parser.FluentBitParser
}

func New(c config.Config) *App {
	a := &App{Config: c, Metrics: metrics.New(), Logs: logbuf.New(100), Checkpoint: checkpoint.New(c.Checkpoint.File)}
	if c.Outputs.FailedEvents.Enabled {
		a.FailedEvents = failedevents.New(c.Outputs.FailedEvents.File, c.Outputs.FailedEvents.Max)
	}
	return a
}
func (a *App) initSinks() {
	ss := []sink.Sink{}
	if a.Config.Outputs.RabbitMQ.Enabled {
		r := sink.NewReconnectingRabbitMQ(a.Config.Outputs.RabbitMQ.URL, a.Config.Outputs.RabbitMQ.Exchange, a.Config.Outputs.RabbitMQ.RoutingKey, a.Config.Outputs.RabbitMQ.Confirm, a.Config.Outputs.RabbitMQ.Retry)
		ss = append(ss, r)
	}
	if a.Config.Outputs.Elasticsearch.Enabled {
		ss = append(ss, sink.NewElasticsearch(a.Config.Outputs.Elasticsearch.Addresses, a.Config.Outputs.Elasticsearch.Retry))
	}
	if a.Config.Outputs.Flink.Enabled {
		ss = append(ss, &sink.FlinkHTTP{URL: a.Config.Outputs.Flink.URL, Retry: a.Config.Outputs.Flink.Retry})
	}
	a.sinks = sink.NewMulti(ss...)
}
func (a *App) Run(ctx context.Context) error {
	if err := a.initParser(); err != nil {
		return err
	}
	a.initSinks()
	defer a.sinks.Close()
	go func() { _ = a.Metrics.Serve(a.Config.Metrics.Addr) }()
	ws := &web.Server{Checkpoint: a.Checkpoint, Logs: a.Logs, Status: a, FailedEvents: a.FailedEvents, Retryer: a}
	go func() { _ = ws.Run(a.Config.Web.Addr) }()

	// Start flinksrv if enabled
	if a.Config.FlinkSrv.Enabled {
		agg := flinksrv.NewAggregator()
		fsrv := flinksrv.NewServer(a.Config.FlinkSrv.Addr, agg)
		go func() { _ = fsrv.Run(ctx) }()
		if a.Config.FlinkSrv.RabbitMQ && a.Config.Outputs.RabbitMQ.Enabled {
			flinksrv.StartRabbitMQConsumer(ctx, a.Config.Outputs.RabbitMQ.URL, a.Config.Outputs.RabbitMQ.Exchange, a.Config.Outputs.RabbitMQ.RoutingKey, agg)
		}
		a.log("flinksrv started on " + a.Config.FlinkSrv.Addr)
	}

	t := &tail.Tailer{Pattern: a.Config.Input.Path, Store: a.Checkpoint, PollInterval: a.Config.Input.PollInterval, RecordSeparator: a.Config.Input.RecordSeparator}
	return t.Run(ctx, a.handle)
}

func (a *App) initParser() error {
	if a.Config.Input.ParserFile == "" && a.Config.Input.Parser == "" {
		return nil
	}
	if a.Config.Input.ParserFile == "" || a.Config.Input.Parser == "" {
		return fmt.Errorf("input.parser_file and input.parser must be configured together")
	}
	p, err := parser.LoadFluentBitParser(a.Config.Input.ParserFile, a.Config.Input.Parser)
	if err != nil {
		return err
	}
	a.fluentParser = p
	return nil
}
func (a *App) handle(filename string, offset int64, data string) error {
	var recs []parser.PBXRecord
	var errs []error
	if a.fluentParser != nil {
		recs, errs = a.fluentParser.ParseDelimitedStream(data, a.Config.Input.RecordSeparator, time.Local)
	} else {
		recs, errs = parser.ParseDelimitedStream(data, a.Config.Input.RecordSeparator, time.Local)
	}
	for range errs {
		a.Metrics.ParseErrors.Inc()
	}
	for _, e := range errs {
		a.log(e.Error())
	}
	for _, r := range recs {
		a.Metrics.Records.Inc()
		results := a.sinks.PublishResults(context.Background(), r)
		for _, result := range results {
			if result.Err != nil {
				a.Metrics.SinkFailures.WithLabelValues(result.Name).Inc()
				continue
			}
			a.Metrics.SinkSuccess.WithLabelValues(result.Name).Inc()
			switch result.Name {
			case "rabbitmq":
				a.Metrics.RabbitPublish.Inc()
			case "elasticsearch":
				a.Metrics.ESPublish.Inc()
			}
		}
		if err := sink.ResultsError(results); err != nil {
			a.Metrics.FailedPublish.Inc()
			if a.FailedEvents != nil {
				if qErr := a.FailedEvents.Enqueue(r, err.Error()); qErr != nil {
					a.log(fmt.Sprintf("failed to queue event %s: %v", r.EventID, qErr))
				}
			}
			a.log(fmt.Sprintf("publish error %s: %v", r.EventID, err))
		} else {
			a.log(fmt.Sprintf("published %s %s:%d", r.EventID, filename, offset))
		}
	}
	return nil
}
func (a *App) RetryFailed(ctx context.Context) (int, int, error) {
	if a.FailedEvents == nil {
		return 0, 0, nil
	}
	if a.sinks == nil {
		a.initSinks()
	}
	return a.FailedEvents.RetryAll(ctx, func(ctx context.Context, r parser.PBXRecord) error {
		return a.sinks.Publish(ctx, r)
	})
}

func (a *App) log(s string) { a.Logs.Add(time.Now().Format(time.RFC3339) + " " + s) }
func (a *App) Status() map[string]any {
	failedCount := 0
	if a.FailedEvents != nil {
		if n, err := a.FailedEvents.Len(); err == nil {
			failedCount = n
		}
	}
	return map[string]any{
		"rate":          "see metrics",
		"success":       "see metrics",
		"rabbitmq":      a.Config.Outputs.RabbitMQ.Enabled,
		"elasticsearch": a.Config.Outputs.Elasticsearch.Enabled,
		"failed_events": failedCount,
		"flinksrv":      a.Config.FlinkSrv.Enabled,
	}
}
