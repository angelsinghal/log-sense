package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	HTTPRequestsTotal   atomic.Uint64
	HTTP5xxTotal        atomic.Uint64
	IngestEventsTotal   atomic.Uint64
	WorkerCyclesTotal   atomic.Uint64
	WorkerPanicsTotal   atomic.Uint64
	RedisReconnectsTotal atomic.Uint64
	OpenSearchRetriesTotal atomic.Uint64
)

var (
	labeledMu sync.Mutex
	labeled   = map[string]*atomic.Uint64{}
)

func IncLabeled(name string, labels map[string]string) {
	key := formatKey(name, labels)
	labeledMu.Lock()
	counter, ok := labeled[key]
	if !ok {
		counter = &atomic.Uint64{}
		labeled[key] = counter
	}
	labeledMu.Unlock()
	counter.Add(1)
}

func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# HELP logsense_http_requests_total Total HTTP requests handled\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_http_requests_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_http_requests_total %d\n", HTTPRequestsTotal.Load())

		_, _ = fmt.Fprintf(w, "# HELP logsense_http_5xx_total Total HTTP 5xx responses\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_http_5xx_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_http_5xx_total %d\n", HTTP5xxTotal.Load())

		_, _ = fmt.Fprintf(w, "# HELP logsense_ingest_events_total Total log events accepted for ingest\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_ingest_events_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_ingest_events_total %d\n", IngestEventsTotal.Load())

		_, _ = fmt.Fprintf(w, "# HELP logsense_worker_cycles_total Total worker processing cycles\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_worker_cycles_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_worker_cycles_total %d\n", WorkerCyclesTotal.Load())

		_, _ = fmt.Fprintf(w, "# HELP logsense_worker_panics_total Total recovered worker panics\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_worker_panics_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_worker_panics_total %d\n", WorkerPanicsTotal.Load())

		_, _ = fmt.Fprintf(w, "# HELP logsense_redis_reconnects_total Total Redis reconnect attempts\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_redis_reconnects_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_redis_reconnects_total %d\n", RedisReconnectsTotal.Load())

		_, _ = fmt.Fprintf(w, "# HELP logsense_opensearch_retries_total Total OpenSearch retry attempts\n")
		_, _ = fmt.Fprintf(w, "# TYPE logsense_opensearch_retries_total counter\n")
		_, _ = fmt.Fprintf(w, "logsense_opensearch_retries_total %d\n", OpenSearchRetriesTotal.Load())

		labeledMu.Lock()
		keys := make([]string, 0, len(labeled))
		for key := range labeled {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			_, _ = fmt.Fprintf(w, "%s %d\n", key, labeled[key].Load())
		}
		labeledMu.Unlock()
	})
}

func formatKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	parts := make([]string, 0, len(labels))
	for k, v := range labels {
		parts = append(parts, fmt.Sprintf(`%s="%s"`, k, escapeLabel(v)))
	}
	sort.Strings(parts)
	return fmt.Sprintf("%s{%s}", name, strings.Join(parts, ","))
}

func escapeLabel(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}
