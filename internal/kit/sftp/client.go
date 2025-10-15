package sftp

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Client struct {
	baseURL string
	port    int32
	apiKey  string

	httpClient *http.Client
}

func NewClient(baseURL string, port int32, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		port:    port,
		apiKey:  apiKey,

		httpClient: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
	}
}

func (c *Client) request(ctx context.Context, method, path string, body io.Reader, header http.Header, response any) error {
	path = fmt.Sprintf("%s:%d/api/v2%s", c.baseURL, c.port, path)
	req, err := http.NewRequestWithContext(ctx, method, path, body)
	if err != nil {
		return err
	}
	req.Header = header
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	if req.Header.Get("Authorization") == "" {
		req.Header.Set("X-SFTPGO-API-KEY", c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("sftp http request failed, status: %d, body: %s", resp.StatusCode, bodyBytes)
	}

	if response != nil {
		err = json.Unmarshal(bodyBytes, &response)
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, header http.Header, response any) error {
	return c.request(ctx, http.MethodGet, c.joinPathQuery(path, query), nil, header, response)
}

func (c *Client) post(ctx context.Context, path string, query url.Values, body io.Reader, header http.Header, response any) error {
	return c.request(ctx, http.MethodPost, c.joinPathQuery(path, query), body, header, response)
}

func (c *Client) put(ctx context.Context, path string, query url.Values, body io.Reader, header http.Header, response any) error {
	return c.request(ctx, http.MethodPut, c.joinPathQuery(path, query), body, header, response)
}

func (c *Client) delete(ctx context.Context, path string, query url.Values, header http.Header, response any) error {
	return c.request(ctx, http.MethodDelete, c.joinPathQuery(path, query), nil, header, response)
}

func (c *Client) joinPathQuery(path string, query url.Values) string {
	if len(query) > 0 {
		path = fmt.Sprintf("%s?%s", path, query.Encode())
	}
	return path
}
