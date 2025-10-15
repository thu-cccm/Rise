package one_api

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
)

const OneApiConfig = "ONE_API_CONFIG"

type OneApiClient struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

func NewOneApiClient(baseURL string, token string) *OneApiClient {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 跳过证书验证
		},
	}
	return &OneApiClient{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Transport: tr},
		Token:      token,
	}
}

func (c *OneApiClient) sendRequest(method, endpoint string, body interface{}, token string) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("JSON序列化失败: %v", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, c.BaseURL+endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d，响应: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

type LogRequest struct {
	P              int    `json:"p"`
	Type           int    `json:"type"`
	Username       string `json:"username"`
	TokenName      string `json:"token_name"`
	ModelName      string `json:"model_name"`
	StartTimestamp int64  `json:"start_timestamp"`
	EndTimestamp   int64  `json:"end_timestamp"`
	Channel        string `json:"channel"`
}

type LogResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    []LogData `json:"data"`
}

type LogData struct {
	Id                int64  `json:"id"`
	UserId            int64  `json:"user_id"`
	CreatedAt         int64  `json:"created_at"`
	Type              int64  `json:"type"`
	Content           string `json:"content"`
	Username          string `json:"username"`
	TokenName         string `json:"token_name"`
	ModelName         string `json:"model_name"`
	Quota             int64  `json:"quota"`
	PromptTokens      int64  `json:"prompt_tokens"`
	CompletionTokens  int64  `json:"completion_tokens"`
	Channel           int64  `json:"channel"`
	RequestId         string `json:"request_id"`
	ElapsedTime       int64  `json:"elapsed_time"`
	IsStream          bool   `json:"is_stream"`
	SystemPromptReset bool   `json:"system_prompt_reset"`
}

func (c *OneApiClient) FetchLog(req LogRequest) ([]LogData, error) {
	endpoint := fmt.Sprintf("/api/log/?p=%d&type=%d&username=%s&token_name=%s&model_name=%s&start_timestamp=%d&end_timestamp=%d&channel=%s",
		req.P, req.Type, req.Username, req.TokenName, req.ModelName, req.StartTimestamp, req.EndTimestamp, req.Channel)
	body, err := c.sendRequest("GET", endpoint, nil, c.Token)
	if err != nil {
		return nil, err
	}

	var resp LogResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v，响应内容: %s", err, string(body))
	}

	if !resp.Success {
		return nil, fmt.Errorf("获取计量信息失败: %s", resp.Message)
	}

	return resp.Data, nil
}
