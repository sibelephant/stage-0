package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"stage-0/internal/models"
)

// CatFactService handles interactions with the Cat Facts API
type CatFactService struct {
	client  *http.Client
	baseURL string
}

// NewCatFactService creates a new CatFactService instance
func NewCatFactService() *CatFactService {
	return &CatFactService{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		baseURL: "https://catfact.ninja/fact",
	}
}

// FetchCatFact retrieves a random cat fact from the Cat Facts API
func (s *CatFactService) FetchCatFact() (string, error) {
	resp, err := s.client.Get(s.baseURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch cat fact: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("cat facts API returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	var catFactResp models.CatFactResponse
	if err := json.Unmarshal(body, &catFactResp); err != nil {
		return "", fmt.Errorf("failed to parse cat fact response: %w", err)
	}

	return catFactResp.Fact, nil
}
