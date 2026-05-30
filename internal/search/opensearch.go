package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/angelsinghal/logsense/internal/metrics"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/retry"
)

const defaultIndexName = "log_events"

type OpenSearch struct {
	client     *opensearch.Client
	indexName  string
	logger     *slog.Logger
	maxRetries int
}

func NewOpenSearch(addresses []string, indexName string, logger *slog.Logger) (*OpenSearch, error) {
	if len(addresses) == 0 {
		return nil, fmt.Errorf("opensearch addresses are required")
	}
	if strings.TrimSpace(indexName) == "" {
		indexName = defaultIndexName
	}
	if logger == nil {
		logger = slog.Default()
	}

	client, err := opensearch.NewClient(opensearch.Config{
		Addresses: addresses,
	})
	if err != nil {
		return nil, fmt.Errorf("create opensearch client: %w", err)
	}

	return &OpenSearch{
		client:     client,
		indexName:  indexName,
		logger:     logger,
		maxRetries: 3,
	}, nil
}

func (o *OpenSearch) Enabled() bool {
	return o != nil && o.client != nil
}

func (o *OpenSearch) withRetry(ctx context.Context, operation string, fn func() error) error {
	return retry.Do(ctx, retry.Config{
		MaxAttempts: o.maxRetries,
		BaseDelay:   300 * time.Millisecond,
		MaxDelay:    5 * time.Second,
		OnRetry: func(attempt int, err error) {
			metrics.OpenSearchRetriesTotal.Add(1)
			o.logger.Warn("opensearch operation retry",
				"operation", operation,
				"attempt", attempt,
				"error", err,
			)
		},
	}, operation, fn)
}

func (o *OpenSearch) EnsureIndex(ctx context.Context) error {
	return o.withRetry(ctx, "ensure_index", func() error {
		return o.ensureIndex(ctx)
	})
}

func (o *OpenSearch) ensureIndex(ctx context.Context) error {
	existsRes, err := o.client.Indices.Exists(
		[]string{o.indexName},
		o.client.Indices.Exists.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("check index exists: %w", err)
	}
	existsRes.Body.Close()

	if existsRes.StatusCode == 200 {
		return nil
	}

	mapping := map[string]any{
		"mappings": map[string]any{
			"properties": map[string]any{
				"id":           map[string]string{"type": "keyword"},
				"organization_id": map[string]string{"type": "keyword"},
				"service_name": map[string]string{"type": "keyword"},
				"level":        map[string]string{"type": "keyword"},
				"message":      map[string]string{"type": "text"},
				"latency_ms":   map[string]string{"type": "double"},
				"status_code":  map[string]string{"type": "integer"},
				"timestamp":    map[string]string{"type": "date"},
			},
		},
	}
	body, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("marshal index mapping: %w", err)
	}

	createRes, err := o.client.Indices.Create(
		o.indexName,
		o.client.Indices.Create.WithContext(ctx),
		o.client.Indices.Create.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return fmt.Errorf("create index: %w", err)
	}
	defer createRes.Body.Close()

	if createRes.IsError() {
		raw, _ := io.ReadAll(createRes.Body)
		return fmt.Errorf("create index returned %s: %s", createRes.Status(), strings.TrimSpace(string(raw)))
	}

	o.logger.Info("opensearch index ready", "index", o.indexName)
	return nil
}

func (o *OpenSearch) IndexEvents(ctx context.Context, events []models.LogEvent) error {
	if len(events) == 0 {
		return nil
	}
	return o.withRetry(ctx, "bulk_index", func() error {
		return o.indexEvents(ctx, events)
	})
}

func (o *OpenSearch) indexEvents(ctx context.Context, events []models.LogEvent) error {
	var buf bytes.Buffer
	for _, event := range events {
		meta := map[string]any{
			"index": map[string]any{
				"_index": o.indexName,
				"_id":    event.ID,
			},
		}
		if err := json.NewEncoder(&buf).Encode(meta); err != nil {
			return fmt.Errorf("encode bulk meta: %w", err)
		}
		doc := toIndexedLogEvent(event)
		if err := json.NewEncoder(&buf).Encode(doc); err != nil {
			return fmt.Errorf("encode bulk doc: %w", err)
		}
	}

	res, err := o.client.Bulk(
		bytes.NewReader(buf.Bytes()),
		o.client.Bulk.WithContext(ctx),
		o.client.Bulk.WithRefresh("false"),
	)
	if err != nil {
		return fmt.Errorf("bulk index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		raw, _ := io.ReadAll(res.Body)
		return fmt.Errorf("bulk index returned %s: %s", res.Status(), strings.TrimSpace(string(raw)))
	}

	var bulkResp struct {
		Errors bool `json:"errors"`
		Items  []map[string]struct {
			Index struct {
				Error map[string]any `json:"error"`
			} `json:"index"`
		} `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&bulkResp); err == nil && bulkResp.Errors {
		return fmt.Errorf("bulk index completed with item errors")
	}

	return nil
}

func (o *OpenSearch) Search(ctx context.Context, query LogSearchQuery) (LogSearchResult, error) {
	var result LogSearchResult
	err := o.withRetry(ctx, "search", func() error {
		var err error
		result, err = o.search(ctx, query)
		return err
	})
	return result, err
}

func (o *OpenSearch) search(ctx context.Context, query LogSearchQuery) (LogSearchResult, error) {
	query.Normalize()

	body, err := json.Marshal(buildSearchBody(query))
	if err != nil {
		return LogSearchResult{}, fmt.Errorf("marshal search query: %w", err)
	}

	res, err := o.client.Search(
		o.client.Search.WithContext(ctx),
		o.client.Search.WithIndex(o.indexName),
		o.client.Search.WithBody(bytes.NewReader(body)),
		o.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return LogSearchResult{}, fmt.Errorf("search opensearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		raw, _ := io.ReadAll(res.Body)
		return LogSearchResult{}, fmt.Errorf("search returned %s: %s", res.Status(), strings.TrimSpace(string(raw)))
	}

	var parsed opensearchSearchResponse
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return LogSearchResult{}, fmt.Errorf("decode search response: %w", err)
	}

	items := make([]models.LogEvent, 0, len(parsed.Hits.Hits))
	for _, hit := range parsed.Hits.Hits {
		items = append(items, documentToLogEvent(hit.Source))
	}

	return LogSearchResult{
		Items:    items,
		Total:    parsed.Hits.Total.Value,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

func (o *OpenSearch) Ping(ctx context.Context) error {
	return o.withRetry(ctx, "ping", func() error {
		res, err := o.client.Ping(o.client.Ping.WithContext(ctx))
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.IsError() {
			return fmt.Errorf("opensearch ping: %s", res.Status())
		}
		return nil
	})
}

func (o *OpenSearch) Analytics(ctx context.Context, filter LogFilterQuery) (LogAnalyticsResult, error) {
	var result LogAnalyticsResult
	err := o.withRetry(ctx, "analytics", func() error {
		var err error
		result, err = o.analytics(ctx, filter)
		return err
	})
	return result, err
}

func (o *OpenSearch) analytics(ctx context.Context, filter LogFilterQuery) (LogAnalyticsResult, error) {
	from, to := analyticsTimeRange(filter)
	interval := chooseHistogramInterval(from, to)

	body, err := json.Marshal(buildAnalyticsBody(filter, from, to, interval))
	if err != nil {
		return LogAnalyticsResult{}, fmt.Errorf("marshal analytics query: %w", err)
	}

	res, err := o.client.Search(
		o.client.Search.WithContext(ctx),
		o.client.Search.WithIndex(o.indexName),
		o.client.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return LogAnalyticsResult{}, fmt.Errorf("analytics search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		raw, _ := io.ReadAll(res.Body)
		return LogAnalyticsResult{}, fmt.Errorf("analytics returned %s: %s", res.Status(), strings.TrimSpace(string(raw)))
	}

	var parsed opensearchAnalyticsResponse
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return LogAnalyticsResult{}, fmt.Errorf("decode analytics response: %w", err)
	}

	volume := make([]VolumeBucket, 0, len(parsed.Aggregations.VolumeOverTime.Buckets))
	for _, bucket := range parsed.Aggregations.VolumeOverTime.Buckets {
		ts, err := time.Parse(time.RFC3339, bucket.KeyAsString)
		if err != nil {
			ts = time.Unix(0, int64(bucket.Key)).UTC()
		}
		volume = append(volume, VolumeBucket{
			Timestamp: ts,
			Count:     bucket.DocCount,
		})
	}

	levels := make([]LevelBucket, 0, len(parsed.Aggregations.ByLevel.Buckets))
	for _, bucket := range parsed.Aggregations.ByLevel.Buckets {
		levels = append(levels, LevelBucket{
			Level: bucket.Key,
			Count: bucket.DocCount,
		})
	}

	return LogAnalyticsResult{
		Volume:      volume,
		LevelCounts: levels,
		Total:       parsed.Hits.Total.Value,
		Interval:    interval,
	}, nil
}

func buildSearchBody(query LogSearchQuery) map[string]any {
	return map[string]any{
		"from": query.Offset(),
		"size": query.PageSize,
		"sort": []map[string]any{
			{"timestamp": map[string]string{"order": "desc"}},
		},
		"query": buildQueryClause(LogFilterQuery{
			OrganizationID: query.OrganizationID,
			ServiceName: query.ServiceName,
			Level:       query.Level,
			StatusCode:  query.StatusCode,
			From:        query.From,
			To:          query.To,
			Query:       query.Query,
		}),
	}
}

func buildAnalyticsBody(filter LogFilterQuery, from, to time.Time, interval string) map[string]any {
	filterWithRange := filter
	if filterWithRange.From == nil {
		filterWithRange.From = &from
	}
	if filterWithRange.To == nil {
		filterWithRange.To = &to
	}

	return map[string]any{
		"size":  0,
		"query": buildQueryClause(filterWithRange),
		"aggs": map[string]any{
			"volume_over_time": map[string]any{
				"date_histogram": map[string]any{
					"field":          "timestamp",
					"fixed_interval": interval,
					"min_doc_count":  0,
					"extended_bounds": map[string]any{
						"min": from.UTC().Format(time.RFC3339),
						"max": to.UTC().Format(time.RFC3339),
					},
				},
			},
			"by_level": map[string]any{
				"terms": map[string]any{
					"field": "level",
					"size":  10,
				},
			},
		},
	}
}

func buildQueryClause(filter LogFilterQuery) map[string]any {
	filters := make([]map[string]any, 0, 5)

	if filter.ServiceName != "" {
		filters = append(filters, map[string]any{
			"term": map[string]any{"service_name": filter.ServiceName},
		})
	}
	if filter.OrganizationID != "" {
		filters = append(filters, organizationIDFilter(filter.OrganizationID))
	}
	if filter.Level != "" {
		filters = append(filters, map[string]any{
			"term": map[string]any{"level": strings.ToLower(filter.Level)},
		})
	}
	if filter.StatusCode != nil {
		filters = append(filters, map[string]any{
			"term": map[string]any{"status_code": *filter.StatusCode},
		})
	}
	if filter.From != nil || filter.To != nil {
		rangeFilter := map[string]any{}
		if filter.From != nil {
			rangeFilter["gte"] = filter.From.UTC().Format(time.RFC3339)
		}
		if filter.To != nil {
			rangeFilter["lte"] = filter.To.UTC().Format(time.RFC3339)
		}
		filters = append(filters, map[string]any{
			"range": map[string]any{"timestamp": rangeFilter},
		})
	}

	boolQuery := map[string]any{}
	if len(filters) > 0 {
		boolQuery["filter"] = filters
	}

	if strings.TrimSpace(filter.Query) != "" {
		boolQuery["must"] = []map[string]any{
			{
				"multi_match": map[string]any{
					"query":  strings.TrimSpace(filter.Query),
					"fields": []string{"message^2", "service_name"},
					"type":   "best_fields",
				},
			},
		}
	}

	if len(boolQuery) == 0 {
		return map[string]any{"match_all": map[string]any{}}
	}
	return map[string]any{"bool": boolQuery}
}

// organizationIDFilter matches tenant ID across index mappings: keyword fields use
// organization_id; legacy dynamic mappings use text with an organization_id.keyword subfield.
func organizationIDFilter(organizationID string) map[string]any {
	return map[string]any{
		"bool": map[string]any{
			"should": []map[string]any{
				{"term": map[string]any{"organization_id": organizationID}},
				{"term": map[string]any{"organization_id.keyword": organizationID}},
			},
			"minimum_should_match": 1,
		},
	}
}

func analyticsTimeRange(filter LogFilterQuery) (time.Time, time.Time) {
	to := time.Now().UTC()
	if filter.To != nil {
		to = filter.To.UTC()
	}
	from := to.Add(-24 * time.Hour)
	if filter.From != nil {
		from = filter.From.UTC()
	}
	return from, to
}

func chooseHistogramInterval(from, to time.Time) string {
	span := to.Sub(from)
	switch {
	case span <= time.Hour:
		return "1m"
	case span <= 24*time.Hour:
		return "15m"
	case span <= 7*24*time.Hour:
		return "1h"
	default:
		return "1d"
	}
}

type opensearchAnalyticsResponse struct {
	Hits struct {
		Total struct {
			Value int64 `json:"value"`
		} `json:"total"`
	} `json:"hits"`
	Aggregations struct {
		VolumeOverTime struct {
			Buckets []struct {
				Key         float64 `json:"key"`
				KeyAsString string  `json:"key_as_string"`
				DocCount    int64   `json:"doc_count"`
			} `json:"buckets"`
		} `json:"volume_over_time"`
		ByLevel struct {
			Buckets []struct {
				Key      string `json:"key"`
				DocCount int64  `json:"doc_count"`
			} `json:"buckets"`
		} `json:"by_level"`
	} `json:"aggregations"`
}

type indexedLogEvent struct {
	ID          string    `json:"id"`
	OrganizationID string `json:"organization_id"`
	ServiceName string    `json:"service_name"`
	Level       string    `json:"level"`
	Message     string    `json:"message"`
	LatencyMs   float64   `json:"latency_ms"`
	StatusCode  int       `json:"status_code"`
	Timestamp   time.Time `json:"timestamp"`
}

func toIndexedLogEvent(event models.LogEvent) indexedLogEvent {
	return indexedLogEvent{
		ID:             event.ID,
		OrganizationID: event.OrganizationID,
		ServiceName:    event.ServiceName,
		Level:          string(event.Level),
		Message:        event.Message,
		LatencyMs:      event.LatencyMs,
		StatusCode:     event.StatusCode,
		Timestamp:      event.Timestamp.UTC(),
	}
}

func documentToLogEvent(doc indexedLogEvent) models.LogEvent {
	return models.LogEvent{
		ID:             doc.ID,
		OrganizationID: doc.OrganizationID,
		ServiceName:    doc.ServiceName,
		Level:          models.LogLevel(doc.Level),
		Message:        doc.Message,
		LatencyMs:      doc.LatencyMs,
		StatusCode:     doc.StatusCode,
		Timestamp:      doc.Timestamp,
	}
}

type opensearchSearchResponse struct {
	Hits struct {
		Total struct {
			Value int64 `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source indexedLogEvent `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

func ParseAddresses(raw string) []string {
	parts := strings.Split(raw, ",")
	addresses := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			addresses = append(addresses, trimmed)
		}
	}
	return addresses
}
