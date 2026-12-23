package doubaovoice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/service"
	"github.com/google/uuid"
)

func postJSON(baseURL, apiKey, proxy, path string, payload any) (int, []byte, error) {
	base := strings.TrimRight(baseURL, "/")
	if base == "" {
		base = DefaultBase
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(http.MethodPost, base+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", apiKey)
	req.Header.Set("X-Api-Request-Id", uuid.NewString())

	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, respBody, nil
}

func CloneVoice(baseURL, apiKey, proxy string, payload any) (int, []byte, error) {
	return postJSON(baseURL, apiKey, proxy, "/api/v3/tts/voice_clone", payload)
}

func QueryVoice(baseURL, apiKey, proxy string, payload any) (int, []byte, error) {
	return postJSON(baseURL, apiKey, proxy, "/api/v3/tts/get_voice", payload)
}

func UpstreamError(status int, body []byte) error {
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = fmt.Sprintf("upstream status %d", status)
	}
	return fmt.Errorf("%s", msg)
}
