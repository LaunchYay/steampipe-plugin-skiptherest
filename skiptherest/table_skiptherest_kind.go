package skiptherest

import (
	"context"
	"net/url"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

type kind struct {
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"is"`
	ToolCount   int64  `json:"tools"`
	Page        string `json:"page"`
	// These come only when one kind is asked for.
	UsualCase string    `json:"most_have"`
	Points    []any     `json:"points"`
	All       []toolRef `json:"all"`
}

func tableKind(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "skiptherest_kind",
		Description: "The kinds of software that Skip The Rest compares, such as time tracking or invoicing.",
		List:        &plugin.ListConfig{Hydrate: listKinds},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("kind"),
			Hydrate:    getKind,
		},
		Columns: []*plugin.Column{
			{Name: "kind", Type: proto.ColumnType_STRING, Description: "The identifier of the kind, as used in the other tables."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the kind."},
			{Name: "description", Type: proto.ColumnType_STRING, Description: "What this kind of software does."},
			{Name: "tool_count", Type: proto.ColumnType_INT, Description: "The number of tools of this kind."},
			{Name: "usual_case", Type: proto.ColumnType_STRING, Hydrate: getKind, Description: "The case that prices are worked out for when no number of people is given."},
			{Name: "points", Type: proto.ColumnType_JSON, Hydrate: getKind, Description: "What is compared in this kind, and what each point means."},
			{Name: "page", Type: proto.ColumnType_STRING, Description: "The page of this kind on Skip The Rest."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Name"), Description: "Title of the resource."},
		},
	}
}

func listKinds(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	kinds, err := fetchKinds(ctx, "")
	if err != nil {
		plugin.Logger(ctx).Error("skiptherest_kind.listKinds", "api_error", err)
		return nil, err
	}
	for _, k := range kinds {
		d.StreamListItem(ctx, k)
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}

func getKind(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (any, error) {
	name := d.EqualsQualString("kind")
	if h.Item != nil {
		name = h.Item.(kind).Kind
	}
	if name == "" {
		return nil, nil
	}
	kinds, err := fetchKinds(ctx, name)
	if err != nil {
		plugin.Logger(ctx).Error("skiptherest_kind.getKind", "api_error", err, "kind", name)
		return nil, err
	}
	if len(kinds) == 0 {
		return nil, nil
	}
	return kinds[0], nil
}

func fetchKinds(ctx context.Context, name string) ([]kind, error) {
	query := url.Values{}
	if name != "" {
		query.Set("kind", name)
	}
	var answer struct {
		Kinds []kind `json:"kinds"`
	}
	err := get(ctx, "kinds", query, &answer)
	return answer.Kinds, err
}
