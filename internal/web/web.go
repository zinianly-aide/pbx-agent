package web

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zinianly-aide/pbx-agent/internal/checkpoint"
	"github.com/zinianly-aide/pbx-agent/internal/logbuf"
)

type StatusProvider interface{ Status() map[string]any }
type Server struct {
	Checkpoint *checkpoint.Store
	Logs       *logbuf.Buffer
	Status     StatusProvider
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.GET("/", s.dashboard)
	r.GET("/logs", s.logs)
	r.GET("/checkpoint", s.checkpoint)
	r.POST("/checkpoint", s.updateCheckpoint)
	return r
}
func (s *Server) Run(addr string) error { return s.Router().Run(addr) }
func page(c *gin.Context, title, body string) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html><html><head><title>`+title+`</title><link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.3/dist/css/bootstrap.min.css" rel="stylesheet"><script src="https://unpkg.com/htmx.org@2.0.4"></script></head><body class="container py-4"><nav><a href="/">Dashboard</a> | <a href="/logs">Log Viewer</a> | <a href="/checkpoint">Checkpoint</a></nav><hr>`+body+`</body></html>`))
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
func to(v any) string {
	return fmt.Sprint(v)
}
