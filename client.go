package facturama

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

const (
	defaultTimeout = 100 * time.Second

	unauthorizedMessage = "No esta autorizado para realizar esta petición, verifique su usuario y contraseña y que su suscripción se encuentre activa"
)

// ErrTimeout is returned (wrapped) when a request exceeds the configured timeout.
var ErrTimeout = errors.New("facturama: request timed out")

// Error is returned for every non-successful HTTP response of the API.
// It mirrors the .NET SDK's FacturamaException and ModelException.
type Error struct {
	// StatusCode is the HTTP status code of the response.
	StatusCode int
	// Message is the human readable message (the API "Message" for 400 responses).
	Message string
	// ModelState holds the field validation errors returned by the API (400).
	ModelState map[string][]string
	// Model is the decoded ModelException, when the API returned one.
	Model *models.ModelException
	// Body is the raw response body.
	Body string
}

func (e *Error) Error() string {
	return fmt.Sprintf("facturama: HTTP %d: %s", e.StatusCode, e.Message)
}

// httpClient is the transport shared by every service.
type httpClient struct {
	baseURL  string
	user     string
	password string
	http     *http.Client
}

// do sends a request. path is relative to the base URL and may already carry a
// raw query string (for example "clients?keyword=x"); query values are appended.
// A non-nil body is encoded as JSON. Responses with status >= 400 are returned
// as *Error.
func (c *httpClient) do(method, path string, query url.Values, body any) ([]byte, error) {
	target := c.baseURL + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target += sep + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("facturama: encoding request: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, target, reader)
	if err != nil {
		return nil, fmt.Errorf("facturama: building request: %w", err)
	}
	req.SetBasicAuth(c.user, c.password)
	req.Header.Set("User-Agent", c.user)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return nil, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return nil, fmt.Errorf("facturama: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("facturama: reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, newAPIError(resp.StatusCode, resp.Status, data)
	}
	return data, nil
}

func newAPIError(status int, statusText string, data []byte) *Error {
	e := &Error{StatusCode: status, Body: string(data)}
	switch status {
	case http.StatusUnauthorized:
		e.Message = unauthorizedMessage
	case http.StatusBadRequest:
		var m models.ModelException
		if err := json.Unmarshal(data, &m); err == nil && m.Message != "" {
			e.Message = m.Message
			e.Model = &m
			e.ModelState = m.Details
		} else {
			e.Message = "Bad request. Content: " + string(data)
		}
	default:
		e.Message = strings.TrimSpace(string(data))
		if e.Message == "" {
			e.Message = statusText
		}
	}
	return e
}

// decode unmarshals a JSON response body into T. An empty body yields the zero value.
func decode[T any](data []byte) (T, error) {
	var v T
	if len(bytes.TrimSpace(data)) == 0 {
		return v, nil
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("facturama: decoding response: %w; content: %s", err, data)
	}
	return v, nil
}

// call performs a request and decodes the JSON response into T.
func call[T any](c *httpClient, method, path string, query url.Values, body any) (T, error) {
	var zero T
	data, err := c.do(method, path, query, body)
	if err != nil {
		return zero, err
	}
	return decode[T](data)
}

// searchWrapped calls endpoints that answer with {"Data": [...]} and returns the
// Data array decoded as []*T (the .NET SDK's List2 methods).
func searchWrapped[T any](c *httpClient, resource, rawQuery string) ([]*T, error) {
	wrapper, err := call[models.JsonResponse](c, http.MethodGet, resource+"?"+rawQuery, nil, nil)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(wrapper.Data)
	if err != nil {
		return nil, fmt.Errorf("facturama: re-encoding %s data: %w", resource, err)
	}
	return decode[[]*T](payload)
}
