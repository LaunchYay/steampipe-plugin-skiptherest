package skiptherest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

const (
	version = "0.0.1"
	// The largest answer of the API today is well under 1 MB.
	maxAnswer = 8 << 20
	// The API counts by the minute, so four waits are enough to reach the next one.
	maxWaits = 4
)

// apiURL and waitTime are variables for the tests.
var (
	apiURL   = "https://skiptherest.com/api"
	waitTime = 20 * time.Second
)

var client = &http.Client{Timeout: 30 * time.Second}

// apiError is an answer of the API that isn't the one that was asked for.
type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("Skip The Rest answered %d: %s", e.Status, e.Message)
}

// get asks the API and reads its answer into out. When the API has had enough questions for a minute it waits for the
// next one here, because Steampipe can't retry a list that already has rows.
func get(ctx context.Context, path string, query url.Values, out any) error {
	for wait := 0; ; wait++ {
		err := ask(ctx, path, query, out)
		var answered *apiError
		if wait == maxWaits || !errors.As(err, &answered) || answered.Status != http.StatusTooManyRequests {
			return err
		}
		plugin.Logger(ctx).Warn("skiptherest.get", "waiting", waitTime, "path", path)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitTime):
		}
	}
}

func ask(ctx context.Context, path string, query url.Values, out any) error {
	address := apiURL + "/" + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "steampipe-plugin-skiptherest/"+version)

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		var answer struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &answer) != nil || answer.Error == "" {
			answer.Error = http.StatusText(response.StatusCode)
		}
		return &apiError{Status: response.StatusCode, Message: answer.Error}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("reading the answer of %s: %w", path, err)
	}
	return nil
}

// shouldRetry says which errors go away by themselves.
func shouldRetry(ctx context.Context, _ *plugin.QueryData, _ *plugin.HydrateData, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	var answered *apiError
	if errors.As(err, &answered) {
		return answered.Status == http.StatusTooManyRequests || answered.Status >= 500
	}
	var failed *url.Error
	return errors.As(err, &failed)
}

// isNotFound says whether the API doesn't have what was asked for.
func isNotFound(err error) bool {
	var answered *apiError
	return errors.As(err, &answered) && answered.Status == http.StatusNotFound
}
