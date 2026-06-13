package flinksrv

import (
	"net/http"
	"sort"
	"strconv"

	"github.com/gin-gonic/gin"
)

// StatsResponse is the JSON response for the /api/v1/stats endpoint.
type StatsResponse struct {
	Window      string              `json:"window"`
	HourBuckets []HourBucketSummary `json:"hour_buckets,omitempty"`
	DayBuckets  []DayBucketSummary  `json:"day_buckets,omitempty"`
	ConnectRate float64             `json:"connect_rate_pct"`
	AvgDuration float64             `json:"avg_duration_sec"`
	FailRate    float64             `json:"fail_rate_pct"`
}

// HourBucketSummary is a single hour bucket for JSON output.
type HourBucketSummary struct {
	Hour        string  `json:"hour"`
	TotalCalls  int     `json:"total_calls"`
	Connected   int     `json:"connected"`
	Failed      int     `json:"failed"`
	AvgDuration float64 `json:"avg_duration_sec"`
	ConnectRate float64 `json:"connect_rate_pct"`
}

// DayBucketSummary is a single day bucket for JSON output.
type DayBucketSummary struct {
	Day         string  `json:"day"`
	TotalCalls  int     `json:"total_calls"`
	Connected   int     `json:"connected"`
	Failed      int     `json:"failed"`
	AvgDuration float64 `json:"avg_duration_sec"`
	ConnectRate float64 `json:"connect_rate_pct"`
}

// registerQueryRoutes adds the query endpoints to a gin router group.
func registerQueryRoutes(rg *gin.RouterGroup, agg *Aggregator) {
	rg.GET("/stats", statsHandler(agg))
	rg.GET("/hot-extensions", hotExtensionsHandler(agg))
	rg.GET("/hot-outside-lines", hotOutsideLinesHandler(agg))
	rg.GET("/abnormal", abnormalHandler(agg))
	rg.GET("/failed-calls", failedCallsHandler(agg))
}

func statsHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		window := c.DefaultQuery("window", "hour")

		resp := StatsResponse{
			Window: window,
		}

		// Overall stats across all buckets
		var totalAll, connectedAll, failedAll int
		var durAll float64

		if window == "hour" || window == "all" {
			hours := agg.AllHourStats()
			summaries := make([]HourBucketSummary, 0, len(hours))
			for k, v := range hours {
				summaries = append(summaries, HourBucketSummary{
					Hour:        k,
					TotalCalls:  v.TotalCalls,
					Connected:   v.Connected,
					Failed:      v.Failed,
					AvgDuration: RoundTo(AvgDuration(v), 2),
					ConnectRate: RoundTo(ConnectRate(v), 1),
				})
				totalAll += v.TotalCalls
				connectedAll += v.Connected
				failedAll += v.Failed
				durAll += v.TotalDurSec
			}
			sort.Slice(summaries, func(i, j int) bool { return summaries[i].Hour < summaries[j].Hour })
			resp.HourBuckets = summaries
		}

		if window == "day" || window == "all" {
			days := agg.AllDayStats()
			summaries := make([]DayBucketSummary, 0, len(days))
			for k, v := range days {
				summaries = append(summaries, DayBucketSummary{
					Day:         k,
					TotalCalls:  v.TotalCalls,
					Connected:   v.Connected,
					Failed:      v.Failed,
					AvgDuration: RoundTo(AvgDuration(v), 2),
					ConnectRate: RoundTo(ConnectRate(v), 1),
				})
				if window == "day" {
					totalAll += v.TotalCalls
					connectedAll += v.Connected
					failedAll += v.Failed
					durAll += v.TotalDurSec
				}
			}
			sort.Slice(summaries, func(i, j int) bool { return summaries[i].Day < summaries[j].Day })
			resp.DayBuckets = summaries
		}

		overall := &CallStats{TotalCalls: totalAll, Connected: connectedAll, Failed: failedAll, TotalDurSec: durAll}
		resp.ConnectRate = RoundTo(ConnectRate(overall), 1)
		resp.AvgDuration = RoundTo(AvgDuration(overall), 2)
		resp.FailRate = RoundTo(FailRate(overall), 1)

		c.JSON(http.StatusOK, resp)
	}
}

func hotExtensionsHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		n := 10
		if nStr := c.Query("n"); nStr != "" {
			if parsed, err := strconv.Atoi(nStr); err == nil && parsed > 0 {
				n = parsed
			}
		}
		top := agg.TopExtensions(n)
		c.JSON(http.StatusOK, gin.H{"top_extensions": top})
	}
}

func hotOutsideLinesHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		n := 10
		if nStr := c.Query("n"); nStr != "" {
			if parsed, err := strconv.Atoi(nStr); err == nil && parsed > 0 {
				n = parsed
			}
		}
		top := agg.TopOutsideLines(n)
		c.JSON(http.StatusOK, gin.H{"top_outside_lines": top})
	}
}

func failedCallsHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"failed_calls": agg.FailedCalls()})
	}
}

func abnormalHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		items := agg.AbnormalNumbers()
		sorted := AbnormalByFailCount(items)
		c.JSON(http.StatusOK, gin.H{"abnormal_numbers": sorted})
	}
}
