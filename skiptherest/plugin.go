package skiptherest

import (
	"context"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
	"github.com/turbot/steampipe-plugin-sdk/v6/rate_limiter"
)

// Plugin returns the plugin and its tables.
func Plugin(ctx context.Context) *plugin.Plugin {
	return &plugin.Plugin{
		Name:             "steampipe-plugin-skiptherest",
		DefaultTransform: transform.FromGo().NullIfZero(),
		// The API takes 120 requests a minute.
		RateLimiters: []*rate_limiter.Definition{
			{
				Name:           "skiptherest_api",
				FillRate:       2,
				BucketSize:     20,
				MaxConcurrency: 5,
				Scope:          []string{"connection"},
			},
		},
		DefaultRetryConfig: &plugin.RetryConfig{
			ShouldRetryErrorFunc: shouldRetry,
			MaxAttempts:          6,
			BackoffAlgorithm:     "Exponential",
			RetryInterval:        int64(time.Second / time.Millisecond),
			CappedDuration:       int64(30 * time.Second / time.Millisecond),
		},
		TableMap: map[string]*plugin.Table{
			"skiptherest_change": tableChange(ctx),
			"skiptherest_cost":   tableCost(ctx),
			"skiptherest_kind":   tableKind(ctx),
			"skiptherest_plan":   tablePlan(ctx),
			"skiptherest_tool":   tableTool(ctx),
		},
	}
}
