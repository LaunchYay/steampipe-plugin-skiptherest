package skiptherest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/hashicorp/go-hclog"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/context_key"
)

func testContext() context.Context {
	return context.WithValue(context.Background(), context_key.Logger, hclog.NewNullLogger())
}

func serve(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	oldURL, oldWait := apiURL, waitTime
	apiURL, waitTime = server.URL, time.Millisecond
	t.Cleanup(func() {
		server.Close()
		apiURL, waitTime = oldURL, oldWait
	})
}

func TestGetWaitsWhenTheAPIHasHadEnough(t *testing.T) {
	asked := 0
	serve(t, func(w http.ResponseWriter, _ *http.Request) {
		asked++
		if asked < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"name":"Toggl","costs":{"a_month":12.10}}`))
	})
	var answer cost
	if err := get(testContext(), "cost", url.Values{"tool": {"toggl"}}, &answer); err != nil {
		t.Fatal(err)
	}
	if asked != 3 || answer.Costs.PerMonth.String() != "12.10" {
		t.Errorf("asked %d times, got %q", asked, answer.Costs.PerMonth)
	}
}

func TestGetGivesUpAfterAFewWaits(t *testing.T) {
	asked := 0
	serve(t, func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.WriteHeader(http.StatusTooManyRequests)
	})
	err := get(testContext(), "kinds", nil, &struct{}{})
	var answered *apiError
	if !errors.As(err, &answered) || answered.Status != http.StatusTooManyRequests || asked != maxWaits+1 {
		t.Errorf("asked %d times, got %v", asked, err)
	}
}

func TestGetPassesOnWhatTheAPISays(t *testing.T) {
	serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"We don't have that one."}`))
	})
	err := get(testContext(), "tool", url.Values{"tool": {"x"}}, &struct{}{})
	if !isNotFound(err) || err.Error() != "Skip The Rest answered 404: We don't have that one." {
		t.Errorf("got %v", err)
	}
}
