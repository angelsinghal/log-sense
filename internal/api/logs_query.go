package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/search"
)

var (
	errInvalidStatusCode = errors.New("status_code must be an integer")
	errInvalidFrom       = errors.New("from must be a valid RFC3339 timestamp")
	errInvalidTo         = errors.New("to must be a valid RFC3339 timestamp")
)

func parseLogFilterQuery(c *gin.Context) (search.LogFilterQuery, error) {
	filter := search.LogFilterQuery{
		ServiceName: c.Query("service_name"),
		Level:       c.Query("level"),
		Query:       c.Query("q"),
	}

	if raw := c.Query("status_code"); raw != "" {
		code, err := strconv.Atoi(raw)
		if err != nil {
			return filter, errInvalidStatusCode
		}
		filter.StatusCode = &code
	}

	if raw := c.Query("from"); raw != "" {
		parsed, err := parseSearchTime(raw)
		if err != nil {
			return filter, errInvalidFrom
		}
		filter.From = &parsed
	}
	if raw := c.Query("to"); raw != "" {
		parsed, err := parseSearchTime(raw)
		if err != nil {
			return filter, errInvalidTo
		}
		filter.To = &parsed
	}

	return filter, nil
}

func writeLogFilterParseError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, errInvalidStatusCode):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return true
	case errors.Is(err, errInvalidFrom):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return true
	case errors.Is(err, errInvalidTo):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return true
	default:
		return false
	}
}

func parseSearchTime(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	return time.Parse(time.RFC3339Nano, raw)
}
