package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"system-demo/gateway/internal/model"
)

type UserSvcClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewUserSvcClient(baseURL string) *UserSvcClient {
	return &UserSvcClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *UserSvcClient) Login(ctx context.Context, email, password string) (model.User, int, error) {
	body, err := json.Marshal(loginRequest{Email: email, Password: password})
	if err != nil {
		return model.User{}, http.StatusInternalServerError, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/login", bytes.NewReader(body))
	if err != nil {
		return model.User{}, http.StatusInternalServerError, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return model.User{}, http.StatusBadGateway, err
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.User{}, http.StatusBadGateway, err
	}

	if resp.StatusCode != http.StatusOK {
		var errReply model.ErrorReply
		if json.Unmarshal(payload, &errReply) == nil && errReply.Message != "" {
			return model.User{}, resp.StatusCode, fmt.Errorf("%s", errReply.Message)
		}
		return model.User{}, resp.StatusCode, fmt.Errorf("user-svc login failed")
	}

	var reply model.UserReply
	if err := json.Unmarshal(payload, &reply); err != nil {
		return model.User{}, http.StatusBadGateway, err
	}

	return reply.Data, http.StatusOK, nil
}

func (c *UserSvcClient) GetUserByID(ctx context.Context, id string) (model.User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/users/"+id, nil)
	if err != nil {
		return model.User{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return model.User{}, err
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.User{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return model.User{}, fmt.Errorf("user-svc get user: status %d", resp.StatusCode)
	}

	var reply model.UserReply
	if err := json.Unmarshal(payload, &reply); err != nil {
		return model.User{}, err
	}

	return reply.Data, nil
}
