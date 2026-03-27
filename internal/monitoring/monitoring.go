package monitoring

import (
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

type Snapshot struct {
	StartedAt        time.Time         `json:"started_at"`
	UptimeSeconds    int64             `json:"uptime_seconds"`
	TotalRequests    uint64            `json:"total_requests"`
	LastRequestAt    string            `json:"last_request_at,omitempty"`
	Goroutines       int               `json:"goroutines"`
	RequestsByRoute  map[string]uint64 `json:"requests_by_route"`
	RequestsByStatus map[string]uint64 `json:"requests_by_status"`
}

type collector struct {
	startedAt     time.Time
	totalRequests atomic.Uint64
	lastRequestAt atomic.Int64
	mu            sync.Mutex
	byRoute       map[string]uint64
	byStatus      map[string]uint64
}

var metrics = newCollector()

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		metrics.record(c.Request.Method, routeName(c), c.Writer.Status())
	}
}

func Reset() {
	metrics = newCollector()
}

func Current() Snapshot {
	return metrics.snapshot()
}

func newCollector() *collector {
	return &collector{
		startedAt: time.Now().UTC(),
		byRoute:   make(map[string]uint64),
		byStatus:  make(map[string]uint64),
	}
}

func (c *collector) record(method string, route string, status int) {
	c.totalRequests.Add(1)
	c.lastRequestAt.Store(time.Now().UTC().Unix())

	c.mu.Lock()
	defer c.mu.Unlock()

	c.byRoute[method+" "+route]++
	c.byStatus[strconv.Itoa(status)]++
}

func (c *collector) snapshot() Snapshot {
	c.mu.Lock()
	byRoute := make(map[string]uint64, len(c.byRoute))
	for key, value := range c.byRoute {
		byRoute[key] = value
	}

	byStatus := make(map[string]uint64, len(c.byStatus))
	for key, value := range c.byStatus {
		byStatus[key] = value
	}
	c.mu.Unlock()

	lastRequestAt := ""
	lastRequestUnix := c.lastRequestAt.Load()
	if lastRequestUnix > 0 {
		lastRequestAt = time.Unix(lastRequestUnix, 0).UTC().Format(time.RFC3339)
	}

	return Snapshot{
		StartedAt:        c.startedAt,
		UptimeSeconds:    int64(time.Since(c.startedAt).Seconds()),
		TotalRequests:    c.totalRequests.Load(),
		LastRequestAt:    lastRequestAt,
		Goroutines:       runtime.NumGoroutine(),
		RequestsByRoute:  byRoute,
		RequestsByStatus: byStatus,
	}
}

func routeName(c *gin.Context) string {
	if fullPath := c.FullPath(); fullPath != "" {
		return fullPath
	}
	return c.Request.URL.Path
}
