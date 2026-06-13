package web

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zinianly-aide/pbx-agent/internal/checkpoint"
	"github.com/zinianly-aide/pbx-agent/internal/failedevents"
	"github.com/zinianly-aide/pbx-agent/internal/logbuf"
	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

// FailedQueue is the interface the web UI needs for failed events.
type FailedQueue interface {
	List() ([]failedevents.Event, error)
	Clear() error
	Len() (int, error)
	RetryAll(ctx context.Context, publishFn func(context.Context, parser.PBXRecord) error) (int, int, error)
}

type StatusProvider interface{ Status() map[string]any }
type FailedRetryer interface {
	RetryFailed(ctx context.Context) (int, int, error)
}
type Server struct {
	Checkpoint   *checkpoint.Store
	Logs         *logbuf.Buffer
	Status       StatusProvider
	FailedEvents FailedQueue
	Retryer      FailedRetryer
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.GET("/", s.dashboard)
	r.GET("/logs", s.logs)
	r.GET("/checkpoint", s.checkpoint)
	r.POST("/checkpoint", s.updateCheckpoint)
	r.GET("/failed", s.failedEvents)
	r.POST("/failed/retry", s.retryFailed)
	r.POST("/failed/clear", s.clearFailed)
	return r
}
func (s *Server) Run(addr string) error { return s.Router().Run(addr) }
func page(c *gin.Context, title, body string) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html><html><head><title>`+title+`</title><link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.3/dist/css/bootstrap.min.css" rel="stylesheet"><script src="https://unpkg.com/htmx.org@2.0.4"></script></head><body class="container py-4"><nav><a href="/">Dashboard</a> | <a href="/logs">Log Viewer</a> | <a href="/checkpoint">Checkpoint</a> | <a href="/failed">Failed Events</a></nav><hr>`+body+`</body></html>`))
}
func (s *Server) dashboard(c *gin.Context) {
	st := map[string]any{"rate": "n/a", "success": "n/a", "rabbitmq": "configured", "elasticsearch": "configured"}
	if s.Status != nil {
		st = s.Status.Status()
	}
	page(c, "PBX Dashboard", `<h1>PBX Agent Dashboard</h1><div class="row"><div class="col card p-3">Rate: `+to(st["rate"])+`</div><div class="col card p-3">Success: `+to(st["success"])+`</div><div class="col card p-3">RabbitMQ: `+to(st["rabbitmq"])+`</div><div class="col card p-3">ES: `+to(st["elasticsearch"])+`</div></div>`)
}
func (s *Server) logs(c *gin.Context) {
	body := "<h1>Recent Logs</h1><pre>"
	if s.Logs != nil {
		for _, l := range s.Logs.Items() {
			body += l + "\n"
		}
	}
	page(c, "Logs", body+"</pre>")
}
func (s *Server) checkpoint(c *gin.Context) {
	st, _ := s.Checkpoint.Load()
	page(c, "Checkpoint", `<h1>Checkpoint Manager</h1><form method="post"><label>File</label><input class="form-control" name="filename" value="`+st.Filename+`"><label>Offset</label><input class="form-control" name="offset" value="`+strconv.FormatInt(st.Offset, 10)+`"><button class="btn btn-primary mt-2">Update</button></form>`)
}
func (s *Server) updateCheckpoint(c *gin.Context) {
	off, _ := strconv.ParseInt(c.PostForm("offset"), 10, 64)
	_ = s.Checkpoint.Save(checkpoint.State{Filename: c.PostForm("filename"), Offset: off})
	c.Redirect(http.StatusSeeOther, "/checkpoint")
}
func (s *Server) failedEvents(c *gin.Context) {
	body := "<h1>Failed Events</h1>"
	if s.FailedEvents == nil {
		body += "<p>Failed events queue not configured.</p>"
		page(c, "Failed Events", body)
		return
	}
	events, err := s.FailedEvents.List()
	if err != nil {
		body += "<div class='alert alert-danger'>Error: " + err.Error() + "</div>"
		page(c, "Failed Events", body)
		return
	}
	if len(events) == 0 {
		body += "<p>No failed events.</p>"
	} else {
		body += `<form action="/failed/retry" method="post" style="display:inline"><button class="btn btn-warning mb-2">Retry All</button></form> `
		body += `<form action="/failed/clear" method="post" style="display:inline"><button class="btn btn-danger mb-2">Clear All</button></form>`
		body += "<table class='table table-sm'><thead><tr><th>Event ID</th><th>Call Type</th><th>Caller</th><th>Callee</th><th>Error</th><th>Time</th></tr></thead><tbody>"
		for _, e := range events {
			ts := e.Timestamp.Format("2006-01-02 15:04:05")
			body += "<tr><td><code>" + esc(e.ID) + "</code></td><td>" + esc(e.Record.CallType) + "</td><td>" + esc(e.Record.Caller) + "</td><td>" + esc(e.Record.Callee) + "</td><td>" + esc(e.Error) + "</td><td>" + esc(ts) + "</td></tr>"
		}
		body += "</tbody></table>"
	}
	page(c, "Failed Events", body)
}

func (s *Server) retryFailed(c *gin.Context) {
	if s.FailedEvents == nil || s.Retryer == nil {
		c.Redirect(http.StatusSeeOther, "/failed")
		return
	}
	ok, fail, err := s.Retryer.RetryFailed(context.Background())
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/failed?retry_error=1")
		return
	}
	_ = ok
	_ = fail
	c.Redirect(http.StatusSeeOther, "/failed")
}

func (s *Server) clearFailed(c *gin.Context) {
	if s.FailedEvents != nil {
		_ = s.FailedEvents.Clear()
	}
	c.Redirect(http.StatusSeeOther, "/failed")
}

func esc(s string) string {
	// Minimal HTML escaping for table content
	var out []byte
	for _, r := range s {
		switch r {
		case '<':
			out = append(out, "&lt;"...)
		case '>':
			out = append(out, "&gt;"...)
		case '&':
			out = append(out, "&amp;"...)
		case '"':
			out = append(out, "&#34;"...)
		default:
			out = append(out, string(r)...)
		}
	}
	return string(out)
}

func to(v any) string {
	return fmt.Sprint(v)
}
