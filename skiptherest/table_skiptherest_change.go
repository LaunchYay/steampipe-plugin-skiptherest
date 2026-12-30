package skiptherest

import (
	"context"
	"net/url"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

type change struct {
	ChangedOn   string `json:"day"`
	Tool        string `json:"tool"`
	Name        string `json:"name"`
	Type        string `json:"what"`
	Description string `json:"says"`
	OldValue    string `json:"was"`
	NewValue    string `json:"now"`
	WentUp      *bool  `json:"dearer"`
	SourceURL   string `json:"page"`
}

func tableChange(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "skiptherest_change",
		Description: "What changed at the tools: prices that went up or down, plans that came or went, and tools that stopped.",
		List: &plugin.ListConfig{
			Hydrate: listChanges,
			KeyColumns: []*plugin.KeyColumn{
				{Name: "changed_on", Require: plugin.Optional, Operators: []string{">", ">=", "="}},
				{Name: "tool", Require: plugin.Optional},
			},
			IgnoreConfig: &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: ignoreNotFound},
		},
		Columns: []*plugin.Column{
			{Name: "changed_on", Type: proto.ColumnType_TIMESTAMP, Description: "The day the change was seen. Without a condition on it the table has the last 30 days."},
			{Name: "tool", Type: proto.ColumnType_STRING, Description: "The identifier of the tool."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the tool."},
			{Name: "type", Type: proto.ColumnType_STRING, Description: "What changed: price, plan, limit, point, closed or name."},
			{Name: "description", Type: proto.ColumnType_STRING, Description: "The change in words."},
			{Name: "old_value", Type: proto.ColumnType_STRING, Description: "What it was."},
			{Name: "new_value", Type: proto.ColumnType_STRING, Description: "What it is now."},
			{Name: "went_up", Type: proto.ColumnType_BOOL, Transform: transform.FromField("WentUp"), Description: "Whether a price went up. Null when it isn't about a price."},
			{Name: "source_url", Type: proto.ColumnType_STRING, Transform: transform.FromField("SourceURL").NullIfZero(), Description: "The page of the maker that shows it."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Description"), Description: "Title of the resource."},
		},
	}
}

func listChanges(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	query := url.Values{}
	if since := firstDay(d); since != "" {
		query.Set("since", since)
	}
	asked := d.EqualsQualString("tool")
	if asked != "" {
		query.Set("tool", asked)
	}
	var answer struct {
		Changes []change `json:"changes"`
	}
	if err := get(ctx, "changed", query, &answer); err != nil {
		plugin.Logger(ctx).Error("skiptherest_change.listChanges", "api_error", err)
		return nil, err
	}
	for _, c := range answer.Changes {
		if asked != "" {
			// The tool as the query names it, because Steampipe holds each row against the query.
			c.Tool = asked
		}
		d.StreamListItem(ctx, c)
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}

// firstDay is the first day that the query needs changes of, or empty when it names none.
func firstDay(d *plugin.QueryData) string {
	quals := d.Quals["changed_on"]
	if quals == nil {
		return ""
	}
	var first time.Time
	for _, qual := range quals.Quals {
		stamp := qual.Value.GetTimestampValue()
		if stamp != nil && stamp.AsTime().After(first) {
			first = stamp.AsTime()
		}
	}
	if first.IsZero() {
		return ""
	}
	return first.UTC().Format(time.DateOnly)
}
