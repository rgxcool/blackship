package country

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestListFetchesAllPagesAndCachesResults(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != allCountriesPath {
			t.Errorf("path = %q, want %q", r.URL.Path, allCountriesPath)
		}
		if r.URL.Query().Get("limit") != strconv.Itoa(pageLimit) {
			t.Errorf("limit = %q, want %d", r.URL.Query().Get("limit"), pageLimit)
		}
		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil {
			t.Errorf("invalid page: %v", err)
			return
		}
		if page == 1 {
			_, _ = fmt.Fprint(w, `{"success":true,"data":[{"id":1,"name":"Canada","iso2":"CA","iso3":"CAN"}],"pagination":{"hasNext":true}}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"success":true,"data":[{"id":2,"name":"Japan","iso2":"JP","iso3":"JPN"}],"pagination":{"hasNext":false}}`)
	}))
	defer server.Close()

	service := newService(server.URL, server.Client())
	got, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 2 || got[0].Name != "Canada" || got[1].Name != "Japan" {
		t.Fatalf("List() = %#v, want both pages", got)
	}

	if _, err := service.List(context.Background()); err != nil {
		t.Fatalf("cached List() error = %v", err)
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("upstream request count = %d, want 2 (one per page)", got)
	}
}

func TestListCoalescesConcurrentRefreshes(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		time.Sleep(25 * time.Millisecond)
		_, _ = fmt.Fprint(w, `{"success":true,"data":[{"id":1,"name":"Canada","iso2":"CA","iso3":"CAN"}],"pagination":{"hasNext":false}}`)
	}))
	defer server.Close()

	service := newService(server.URL, server.Client())
	const callers = 12
	var wait sync.WaitGroup
	wait.Add(callers)
	for range callers {
		go func() {
			defer wait.Done()
			if _, err := service.List(context.Background()); err != nil {
				t.Errorf("List() error = %v", err)
			}
		}()
	}
	wait.Wait()
	if got := requests.Load(); got != 1 {
		t.Fatalf("upstream request count = %d, want 1", got)
	}
}

func TestFilterCountriesMatchesISOAndCountryName(t *testing.T) {
	countries := []Country{
		{ID: 1, Name: "Canada", ISO2: "CA", ISO3: "CAN"},
		{ID: 2, Name: "Japan", ISO2: "JP", ISO3: "JPN"},
	}
	response := filterCountries(countries, &listInput{Page: 1, Limit: 10, Query: "can", ISO3: "CAN"})
	if response.Pagination.Total != 1 || len(response.Data) != 1 || response.Data[0].Name != "Canada" {
		t.Fatalf("filtered response = %#v, want Canada", response)
	}
}
