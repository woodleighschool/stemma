// Package api calls the administrative API that holds Munki software, packages
// and their content.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"resty.dev/v3"
)

// Config holds the destination's connection settings.
type Config struct {
	URL    string `json:"url" jsonschema:"pattern=^https://" jsonschema_description:"HTTPS origin of the administrative API, without a path, query or credentials."`
	APIKey string `json:"api_key" jsonschema:"minLength=1,writeOnly=true" jsonschema_description:"API key with Munki software and package edit access. Targets also require label view access. Supply the key through an environment reference."`
}

// Validate requires an HTTPS origin and a key that fits in a header.
func (cfg Config) Validate() error {
	parsed, err := url.Parse(cfg.URL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
		return errors.New("url must be an HTTPS origin without credentials, query or path")
	}
	if strings.TrimSpace(cfg.APIKey) == "" || strings.ContainsAny(cfg.APIKey, "\r\n\x00") {
		return errors.New("api_key is required")
	}
	return nil
}

// Client authenticates API requests with the key. Content goes to the signed
// targets the API issues, which never receive the key.
type Client struct {
	api      *resty.Client
	transfer *resty.Client
}

// New connects to the configured origin using the runner's HTTPS trust.
func New(cfg Config) *Client {
	newHTTPClient := func() *resty.Client {
		return resty.New().
			SetRedirectPolicy(resty.RedirectNoPolicy()).
			SetRetryCount(2).
			AddRetryConditions(resty.RetryConditionStatusTooManyRequests, resty.RetryConditionStatus5XX, resty.RetryConditionStatusZero).
			SetResponseBodyLimit(8 << 20)
	}
	api := newHTTPClient().SetBaseURL(strings.TrimRight(cfg.URL, "/")).SetAuthToken(cfg.APIKey).
		SetHeader("Accept", "application/json").
		AddContentTypeDecoder("json", func(reader io.Reader, value any) error {
			decoder := json.NewDecoder(reader)
			decoder.UseNumber()
			return decoder.Decode(value)
		})
	return &Client{api: api, transfer: newHTTPClient().SetResponseBodyLimit(1 << 20)}
}

// Close releases the connections of both HTTP clients.
func (c *Client) Close() error {
	return errors.Join(c.api.Close(), c.transfer.Close())
}

// apiTimeout bounds one API call with its retries. The server answers each
// attempt within two minutes.
const apiTimeout = 10 * time.Minute

func (c *Client) request(ctx context.Context, method, endpoint string, body, output any) error {
	return send(ctx, c.api.R(), method, endpoint, body, output)
}

// send executes an API request prepared by its caller, decoding a successful
// reply into output.
func send(ctx context.Context, request *resty.Request, method, endpoint string, body, output any) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	request.SetContext(ctx).SetResult(output).SetResponseForceContentType("application/json")
	if body != nil {
		request.SetHeader("Content-Type", "application/json").SetBody(body)
	}
	response, err := request.Execute(method, endpoint)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%s %s: request failed", method, endpoint)
	}
	if !response.IsStatusSuccess() {
		return StatusError{Method: method, Path: endpoint, Status: response.StatusCode()}
	}
	return nil
}

func list[T any](ctx context.Context, c *Client, endpoint string, query url.Values) ([]T, error) {
	var items []T
	// Package records include scripts and metadata. Keep pages within the
	// API client's response limit.
	query.Set("per_page", "100")
	var total int
	for page := 1; page <= 10000; page++ {
		query.Set("page", strconv.Itoa(page))
		var response struct {
			Items []T  `json:"items"`
			Count *int `json:"count"`
		}
		if err := c.request(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil, &response); err != nil {
			return nil, err
		}
		if response.Items == nil || response.Count == nil || *response.Count < len(items)+len(response.Items) {
			return nil, errors.New("invalid discovery page")
		}
		if page > 1 && *response.Count != total {
			return nil, errors.New("collection changed during discovery")
		}
		total = *response.Count
		items = append(items, response.Items...)
		if len(items) == total {
			return items, nil
		}
		if len(response.Items) == 0 {
			return nil, errors.New("incomplete discovery page")
		}
	}
	return nil, errors.New("discovery exceeds page limit")
}

// StatusError is an API reply outside the success range.
type StatusError struct {
	Method string
	Path   string
	Status int
}

// HTTPStatus remains safe to report when the request path is private.
func (err StatusError) HTTPStatus() int { return err.Status }

func (err StatusError) Error() string {
	return fmt.Sprintf("%s %s: HTTP %d", err.Method, err.Path, err.Status)
}
