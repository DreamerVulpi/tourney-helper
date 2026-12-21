package challonge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dreamervulpi/tourney-helper/internal/entity/challonge"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
)

const defaultBaseURL = "https://api.challonge.com/v2.1"

var knownLocales = map[string]bool{
	"ru": true, "en": true, "es": true, "fr": true, "de": true,
	"ja": true, "ko": true, "zh": true, "pt": true, "it": true,
}

type RequestLimiter interface {
	Wait(ctx context.Context, operation entityRateLimiter.Operation) error
	Release(operation entityRateLimiter.Operation)
}

type Client struct {
	httpClient *http.Client
	token      string
	baseURL    string
	Metrics    *metrics.Collector
	Limiter    RequestLimiter
}

type APIError struct {
	Status     int
	Detail     string
	RetryAfter time.Duration
	RawBody    []byte
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}

	detail := e.Detail
	if e.Status == http.StatusNotFound {
		detail += " (resource is not available for the authorized Challonge account; API v2.1 user scope includes only owned tournaments)"
	}
	if e.RetryAfter > 0 {
		return fmt.Sprintf("challonge API error %d: %s (retry after %s)", e.Status, detail, e.RetryAfter)
	}
	return fmt.Sprintf("challonge API error %d: %s", e.Status, detail)
}

func (e *APIError) IsRateLimit() bool {
	return e != nil && e.Status == http.StatusTooManyRequests
}

func (e *APIError) RetryAfterDuration() time.Duration {
	if e == nil {
		return 0
	}
	return e.RetryAfter
}

func ParseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(value); err == nil {
		if delay := time.Until(when); delay > 0 {
			return delay
		}
	}
	return 0
}

func NewClient(clt *http.Client, token string) *Client {
	return &Client{
		httpClient: clt,
		token:      token,
		baseURL:    defaultBaseURL,
	}
}

func (c *Client) SetBaseURL(url string) {
	c.baseURL = strings.TrimRight(url, "/")
}

func ExtractSlug(input string) string {
	value := strings.TrimSpace(input)
	if value == "" {
		return ""
	}

	raw := value
	if !strings.Contains(raw, "://") {
		if !strings.Contains(raw, "challonge.com") {
			return value
		}
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return value
	}

	parts := make([]string, 0)
	for _, part := range strings.Split(u.Path, "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) > 0 && knownLocales[strings.ToLower(parts[0])] {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return value
	}

	slug := parts[0]
	hostParts := strings.Split(strings.ToLower(u.Host), ".")
	if len(hostParts) > 2 && hostParts[0] != "www" {
		return fmt.Sprintf("%s-%s", hostParts[0], slug)
	}
	return slug
}

// Execute query for get raw data
func (c *Client) RunQuery(ctx context.Context, path string, pathParams ...any) ([]byte, error) {
	return c.RunQueryWithQuery(ctx, path, nil, pathParams...)
}

func (c *Client) RunQueryWithQuery(ctx context.Context, path string, query url.Values, pathParams ...any) ([]byte, error) {
	fullPath := fmt.Sprintf(path, pathParams...)
	endpoint := fmt.Sprintf("%s/%s", c.baseURL, strings.TrimPrefix(fullPath, "/"))
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	if c.Limiter != nil {
		operation := entityRateLimiter.Operation{
			Type:     entityRateLimiter.OperationRequest,
			Priority: entityRateLimiter.PriorityHigh,
			Cost:     1,
		}
		if err := c.Limiter.Wait(ctx, operation); err != nil {
			return nil, err
		}
		defer c.Limiter.Release(operation)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("challonge | http request creation failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/vnd.api+json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization-Type", "v2")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	start := time.Now()
	res, err := c.httpClient.Do(req)
	if err != nil {
		if c.Metrics != nil {
			c.Metrics.RecordAPIRequest(err, time.Since(start))
		}
		return nil, fmt.Errorf("challonge | HTTP request failed: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck

	data, err := io.ReadAll(res.Body)
	if c.Metrics != nil {
		c.Metrics.RecordAPIRequest(err, time.Since(start))
	}
	if err != nil {
		return nil, fmt.Errorf("challonge | read response: %w", err)
	}

	logger.Log(entityLogger.Debug, fmt.Sprintf("challonge | %s -> %d", endpoint, res.StatusCode))

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, NewAPIError(res.StatusCode, data, ParseRetryAfter(res.Header.Get("Retry-After")))
	}

	return data, nil
}

func NewAPIError(status int, data []byte, retryAfter time.Duration) *APIError {
	detail := ""
	var list []challonge.ErrorModel
	if err := json.Unmarshal(data, &list); err == nil && len(list) > 0 {
		detail = list[0].Detail
	}

	if detail == "" {
		var envelope challonge.ErrorResponse
		if err := json.Unmarshal(data, &envelope); err == nil && len(envelope.Errors) > 0 {
			detail = envelope.Errors[0].Detail
		}
	}

	if detail == "" {
		var single struct {
			Errors *challonge.ErrorModel `json:"errors"`
		}
		if err := json.Unmarshal(data, &single); err == nil && single.Errors != nil {
			detail = single.Errors.Detail
		}
	}

	if detail == "" {
		detail = strings.TrimSpace(string(data))
	}

	return &APIError{
		Status:     status,
		Detail:     detail,
		RetryAfter: retryAfter,
		RawBody:    data,
	}
}

// Execute query for get data from challonge according T type
func GetData[T any](c *Client, ctx context.Context, path string, pathParams ...any) (*T, error) {
	return GetDataWithQuery[T](c, ctx, path, nil, pathParams...)
}

func GetDataWithQuery[T any](c *Client, ctx context.Context, path string, query url.Values, pathParams ...any) (*T, error) {
	rawData, err := c.RunQueryWithQuery(ctx, path, query, pathParams...)
	if err != nil {
		return nil, err
	}

	var results T
	if err := json.Unmarshal(rawData, &results); err != nil {
		return nil, fmt.Errorf("challonge | JSON unmarshal: %w", err)
	}

	return &results, nil
}
