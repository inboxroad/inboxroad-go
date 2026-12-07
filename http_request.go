package inboxroad

import (
	"fmt" //nolint:goimports,gofumpt,gci
	"net/url"
	"strings"

	"github.com/go-resty/resty/v2"
)

type HTTPRequestInterface interface {
	SetBody(body string) HTTPRequestInterface
	GetBody() string
	Get(url string) (HTTPResponseInterface, error)
	Post(url string) (HTTPResponseInterface, error)
}

type HTTPRequest struct {
	httpClient *resty.Client
	body       string
}

func (h *HTTPRequest) SetBody(body string) HTTPRequestInterface {
	h.body = body

	return h
}

func (h *HTTPRequest) GetBody() string {
	return h.body
}

func (h *HTTPRequest) Get(url string) (HTTPResponseInterface, error) {
	url, err := h.resolveAPIPath(url)
	if err != nil {
		return nil, err
	}

	response, err := h.httpClient.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("unable to make the http request: %w", err)
	}

	return NewHTTPResponse().
		SetIsSuccess(response.IsSuccess()).
		SetBody(response.String()).
		SetStatusCode(response.StatusCode()), nil
}

func (h *HTTPRequest) Post(url string) (HTTPResponseInterface, error) {
	url, err := h.resolveAPIPath(url)
	if err != nil {
		return nil, err
	}

	response, err := h.httpClient.R().SetBody(h.body).Post(url)
	if err != nil {
		return nil, fmt.Errorf("unable to make the http request: %w", err)
	}

	return NewHTTPResponse().
		SetIsSuccess(response.IsSuccess()).
		SetBody(response.String()).
		SetStatusCode(response.StatusCode()), nil
}

func (h *HTTPRequest) resolveAPIPath(path string) (string, error) {
	if !strings.HasPrefix(path, "/api/v2/") {
		return path, nil
	}

	base, err := url.Parse(h.httpClient.HostURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return "", fmt.Errorf("invalid Inboxroad API host URL")
	}
	ref, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("invalid Inboxroad API path: %w", err)
	}
	return base.ResolveReference(ref).String(), nil
}
