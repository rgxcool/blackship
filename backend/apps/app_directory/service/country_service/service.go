package countryservice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"centralize-directory/packages/pkg/infrastructure/config"
)

const (
	allCountriesPath = "/api/country/get-all-countries"
	pageLimit        = 100
	cacheDuration    = 6 * time.Hour
	requestTimeout   = 20 * time.Second
)

// Country contains the country-service data needed by directory clients.
type Country struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ISO2           string `json:"iso2"`
	ISO3           string `json:"iso3"`
	PhoneCode      string `json:"phonecode"`
	Currency       string `json:"currency"`
	CurrencyName   string `json:"currency_name"`
	CurrencySymbol string `json:"currency_symbol"`
	Capital        string `json:"capital"`
	Region         string `json:"region"`
	Nationality    string `json:"nationality"`
}

type upstreamResponse struct {
	Success    bool      `json:"success"`
	Data       []Country `json:"data"`
	Pagination struct {
		HasNext bool `json:"hasNext"`
	} `json:"pagination"`
}

// Service loads and caches the country-service catalog. A single background
// goroutine refreshes the cache on demand, coalescing concurrent requests.
type Service struct {
	baseURL    string
	client     *http.Client
	mu         sync.Mutex
	countries  []Country
	fetchedAt  time.Time
	refreshing chan struct{}
	refreshErr error
}

func NewService(cfg *config.Config) *Service {
	return newService(cfg.CountryServiceURL, &http.Client{Timeout: requestTimeout})
}

func newService(baseURL string, client *http.Client) *Service {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://country.dev.asterconsult.app"
	}
	return &Service{baseURL: strings.TrimRight(baseURL, "/"), client: client}
}

// List returns a cached country catalog, refreshing it from the country
// service when the cache is empty or has expired.
func (s *Service) List(ctx context.Context) ([]Country, error) {
	s.mu.Lock()
	if len(s.countries) > 0 && time.Since(s.fetchedAt) < cacheDuration {
		countries := append([]Country(nil), s.countries...)
		s.mu.Unlock()
		return countries, nil
	}

	done := s.refreshing
	if done == nil {
		done = make(chan struct{})
		s.refreshing = done
		go s.refresh(done)
	}
	s.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.countries) > 0 {
		return append([]Country(nil), s.countries...), nil
	}
	if s.refreshErr != nil {
		return nil, s.refreshErr
	}
	return nil, fmt.Errorf("country service returned no countries")
}

func (s *Service) refresh(done chan struct{}) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	countries, err := s.fetchAll(ctx)
	s.mu.Lock()
	if err == nil {
		s.countries = countries
		s.fetchedAt = time.Now()
	}
	s.refreshErr = err
	s.refreshing = nil
	close(done)
	s.mu.Unlock()
}

func (s *Service) fetchAll(ctx context.Context) ([]Country, error) {
	endpoint, err := url.JoinPath(s.baseURL, allCountriesPath)
	if err != nil {
		return nil, fmt.Errorf("build country-service URL: %w", err)
	}

	countries := make([]Country, 0, pageLimit)
	for page := 1; ; page++ {
		requestURL, err := url.Parse(endpoint)
		if err != nil {
			return nil, fmt.Errorf("parse country-service URL: %w", err)
		}
		query := requestURL.Query()
		query.Set("page", strconv.Itoa(page))
		query.Set("limit", strconv.Itoa(pageLimit))
		requestURL.RawQuery = query.Encode()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("create country-service request: %w", err)
		}
		res, err := s.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request country service: %w", err)
		}
		var payload upstreamResponse
		decodeErr := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&payload)
		closeErr := res.Body.Close()
		if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("country service returned HTTP %d", res.StatusCode)
		}
		if decodeErr != nil {
			return nil, fmt.Errorf("decode country-service response: %w", decodeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close country-service response: %w", closeErr)
		}
		if !payload.Success {
			return nil, fmt.Errorf("country service returned an unsuccessful response")
		}
		if len(payload.Data) == 0 && payload.Pagination.HasNext {
			return nil, fmt.Errorf("country service returned an empty page with more results")
		}
		countries = append(countries, payload.Data...)
		if !payload.Pagination.HasNext {
			break
		}
	}
	if len(countries) == 0 {
		return nil, fmt.Errorf("country service returned no countries")
	}
	return countries, nil
}
