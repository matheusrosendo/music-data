package spotify

import (
	"curator-finder/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	token        string
	clientID     string
	clientSecret string
	httpClient   *http.Client
}

func NewClient(clientID, clientSecret string) (*Client, error) {
	token, err := authenticate(clientID, clientSecret)
	if err != nil {
		return nil, err
	}

	return &Client{
		token:        token,
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   &http.Client{},
	}, nil
}

func (c *Client) refreshToken() error {
	fmt.Println("\n🔄 Token expired, refreshing authentication...")
	token, err := authenticate(c.clientID, c.clientSecret)
	if err != nil {
		return err
	}
	c.token = token
	fmt.Println("✓ Token refreshed successfully")
	return nil
}

func (c *Client) GetToken() string {
	return c.token
}

func authenticate(clientID, clientSecret string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)

	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get token: %s", string(body))
	}

	var tokenResp models.TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	if err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

func (c *Client) makeRequest(requestURL string) (*http.Response, []byte, error) {
	maxAuthRetries := 1
	authRetries := 0

	for {
		req, err := http.NewRequest("GET", requestURL, nil)
		if err != nil {
			return nil, nil, err
		}

		req.Header.Set("Authorization", "Bearer "+c.token)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, nil, err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, nil, err
		}

		if resp.StatusCode == 401 {
			if authRetries < maxAuthRetries {
				authRetries++
				if err := c.refreshToken(); err != nil {
					return nil, nil, fmt.Errorf("failed to refresh token: %w", err)
				}
				continue
			}
			return nil, nil, fmt.Errorf("authentication failed after token refresh: %s", string(body))
		}

		if resp.StatusCode == 429 {
			retryAfter := resp.Header.Get("Retry-After")
			seconds := parseRetryAfter(retryAfter)

			if seconds > 0 {
				minutes := seconds / 60
				fmt.Printf("\n⏸ Rate limit hit - waiting %d minutes (Retry-After: %d seconds)\n", minutes, seconds)
				showDotProgress(seconds)
				authRetries = 0
				continue
			}
			return nil, nil, fmt.Errorf("rate limit hit but no valid Retry-After header")
		}

		return resp, body, nil
	}
}

func parseRetryAfter(retryAfter string) int {
	if retryAfter == "" {
		return 0
	}

	seconds, err := strconv.Atoi(retryAfter)
	if err != nil {
		return 0
	}

	return seconds
}

func showDotProgress(totalSeconds int) {
	minutes := totalSeconds / 60
	fmt.Print("Waiting: ")

	for i := 0; i < minutes; i++ {
		time.Sleep(1 * time.Minute)
		fmt.Print(".")
	}

	remainingSeconds := totalSeconds % 60
	if remainingSeconds > 0 {
		time.Sleep(time.Duration(remainingSeconds) * time.Second)
	}

	fmt.Println(" Done!")
}
