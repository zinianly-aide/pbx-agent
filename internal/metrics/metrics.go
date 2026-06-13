package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
)

type Metrics struct {
	Records       prometheus.Counter
	ParseErrors   prometheus.Counter
	RabbitPublish prometheus.Counter
	ESPublish     prometheus.Counter
	FailedPublish prometheus.Counter
	registry      *prometheus.Registry
}

func New() *Metrics {
	r := prometheus.NewRegistry()
	m := &Metrics{
		Records:       prometheus.NewCounter(prometheus.CounterOpts{Name: "pbx_records_total", Help: "PBX records parsed"}),
		ParseErrors:   prometheus.NewCounter(prometheus.CounterOpts{Name: "pbx_parse_errors_total", Help: "PBX parse errors"}),
		RabbitPublish: prometheus.NewCounter(prometheus.CounterOpts{Name: "pbx_rabbitmq_publish_total", Help: "PBX RabbitMQ published"}),
		ESPublish:     prometheus.NewCounter(prometheus.CounterOpts{Name: "pbx_es_publish_total", Help: "PBX Elasticsearch published"}),
		FailedPublish: prometheus.NewCounter(prometheus.CounterOpts{Name: "pbx_failed_publish_total", Help: "PBX publish failures queued"}),
		registry:      r,
	}
	r.MustRegister(m.Records, m.ParseErrors, m.RabbitPublish, m.ESPublish, m.FailedPublish)
	return m
}
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}
func (m *Metrics) Serve(addr string) error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", m.Handler())
	return http.ListenAndServe(addr, mux)
}
