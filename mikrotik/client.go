package mikrotik

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const requestTimeout = 10 * time.Second

type Client struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

func NewClient(baseURL, username, password string) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		http:     &http.Client{Timeout: requestTimeout},
	}
}

type User struct {
	ID       string `json:".id"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Profile  string `json:"profile"`
	Disabled string `json:"disabled"`
}

type ActiveUser struct {
	ID         string `json:".id"`
	Server     string `json:"server"`
	User       string `json:"user"`
	Address    string `json:"address"`
	MacAddress string `json:"mac-address"`
	LoginBy    string `json:"login-by"`
	Uptime     string `json:"uptime"`
	BytesIn    string `json:"bytes-in"`
	BytesOut   string `json:"bytes-out"`
}

type CreateUser struct {
	Server   string `json:"server"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Profile  string `json:"profile"`
	Disabled string `json:"disabled"`
}

type UpdateUser struct {
	Name     *string `json:"name,omitempty"`
	Password *string `json:"password,omitempty"`
	Profile  *string `json:"profile,omitempty"`
	Disabled *string `json:"disabled,omitempty"`
}

func (u UpdateUser) Empty() bool {
	return u.Name == nil && u.Password == nil && u.Profile == nil && u.Disabled == nil
}

type Error struct {
	Status  int
	Message string
	Err     error
}

func (e *Error) Error() string {
	switch {
	case e.Err != nil:
		return fmt.Sprintf("mikrotik: %v", e.Err)
	case e.Message != "":
		return fmt.Sprintf("mikrotik: %s (status %d)", e.Message, e.Status)
	default:
		return fmt.Sprintf("mikrotik: unexpected status %d", e.Status)
	}
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (e *Error) Friendly() string {
	if e.Err != nil && e.Status == 0 {
		return "Tidak dapat menghubungi MikroTik. Periksa koneksi dan konfigurasi server."
	}
	if e.Message != "" {
		return "MikroTik: " + e.Message
	}
	if e.Status != 0 {
		return fmt.Sprintf("MikroTik mengembalikan status %d.", e.Status)
	}

	return "Terjadi kesalahan saat menghubungi MikroTik."
}

func (c *Client) ActiveUsers(ctx context.Context) ([]ActiveUser, error) {
	res, err := c.do(ctx, http.MethodGet, "/ip/hotspot/active", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if err := c.ensureSuccess(res); err != nil {
		return nil, err
	}

	var users []ActiveUser
	if err := json.NewDecoder(res.Body).Decode(&users); err != nil {
		return nil, &Error{Err: err}
	}

	return users, nil
}

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	res, err := c.do(ctx, http.MethodGet, "/ip/hotspot/user", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if err := c.ensureSuccess(res); err != nil {
		return nil, err
	}

	var users []User
	if err := json.NewDecoder(res.Body).Decode(&users); err != nil {
		return nil, &Error{Err: err}
	}

	return users, nil
}

func (c *Client) CreateUser(ctx context.Context, in CreateUser) (*User, error) {
	res, err := c.do(ctx, http.MethodPut, "/ip/hotspot/user", in)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if err := c.ensureSuccess(res); err != nil {
		return nil, err
	}

	var user User
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return nil, &Error{Err: err}
	}
	if user.ID == "" {
		return nil, &Error{Message: "MikroTik tidak mengembalikan .id user."}
	}

	return &user, nil
}

func (c *Client) UpdateUser(ctx context.Context, id string, in UpdateUser) (*User, error) {
	res, err := c.do(ctx, http.MethodPatch, "/ip/hotspot/user/"+id, in)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if err := c.ensureSuccess(res); err != nil {
		return nil, err
	}

	var user User
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return nil, &Error{Err: err}
	}

	return &user, nil
}

func (c *Client) DeleteUser(ctx context.Context, id string) error {
	res, err := c.do(ctx, http.MethodDelete, "/ip/hotspot/user/"+id, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil
	}

	return c.ensureSuccess(res)
}

func (c *Client) do(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	if c.baseURL == "" {
		return nil, &Error{Message: "MIKROTIK_BASE_URL belum diatur di .env."}
	}

	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, &Error{Err: err}
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+"/rest"+path, body)
	if err != nil {
		return nil, &Error{Err: err}
	}
	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, &Error{Err: err}
	}

	return res, nil
}

func (c *Client) ensureSuccess(res *http.Response) error {
	if res.StatusCode >= http.StatusOK && res.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	return &Error{Status: res.StatusCode, Message: errorMessage(res)}
}

func errorMessage(res *http.Response) string {
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || len(data) == 0 {
		return res.Status
	}

	message := strings.TrimSpace(string(data))
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &body) == nil && body.Message != "" {
		return body.Message
	}

	return message
}
