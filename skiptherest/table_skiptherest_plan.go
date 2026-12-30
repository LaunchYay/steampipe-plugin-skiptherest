package skiptherest

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

type planRow struct {
	plan
	Tool     string
	ToolName string
	Kind     string
}

func tablePlan(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "skiptherest_plan",
		Description: "The plans of each tool as its maker prints them, with the page and the day they were last seen.",
		List: &plugin.ListConfig{
			ParentHydrate: listToolRefs,
			Hydrate:       listPlans,
			KeyColumns:    plugin.OptionalColumns([]string{"tool", "kind"}),
			IgnoreConfig:  &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: ignoreNotFound},
		},
		Columns: []*plugin.Column{
			{Name: "tool", Type: proto.ColumnType_STRING, Description: "The identifier of the tool."},
			{Name: "tool_name", Type: proto.ColumnType_STRING, Description: "The name of the tool."},
			{Name: "kind", Type: proto.ColumnType_STRING, Description: "The kind of software that the tool was listed under, or its first one."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the plan."},
			{Name: "price", Type: proto.ColumnType_STRING, Description: "The price in words."},
			{Name: "amount", Type: proto.ColumnType_STRING, Transform: transform.FromField("Amount").Transform(amountText), Description: "The amount. Null when the price comes on request or depends on use."},
			{Name: "currency", Type: proto.ColumnType_STRING, Description: "The currency that the maker charges in. Nothing is converted."},
			{Name: "per", Type: proto.ColumnType_STRING, Description: "What the amount is for: month, year or once."},
			{Name: "per_person", Type: proto.ColumnType_BOOL, Transform: transform.FromField("PerPerson"), Description: "Whether the amount is for each person."},
			{Name: "minimum_people", Type: proto.ColumnType_INT, Description: "The fewest people that the plan is sold for."},
			{Name: "is_add_on", Type: proto.ColumnType_BOOL, Transform: transform.FromField("IsAddOn"), Description: "Whether it is bought beside a plan."},
			{Name: "includes", Type: proto.ColumnType_JSON, Description: "How much is in the plan."},
			{Name: "note", Type: proto.ColumnType_STRING, Description: "What else there is to know about the plan."},
			{Name: "source_url", Type: proto.ColumnType_STRING, Transform: transform.FromField("SourceURL").NullIfZero(), Description: "The page of the maker that shows the plan."},
			{Name: "source_text", Type: proto.ColumnType_STRING, Description: "The words on that page."},
			{Name: "source_last_seen", Type: proto.ColumnType_TIMESTAMP, Description: "The day those words were last seen there."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Name"), Description: "Title of the resource."},
		},
	}
}

func listPlans(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (any, error) {
	ref := h.Item.(toolRef)
	found, err := fetchTool(ctx, ref.Tool)
	if err != nil {
		plugin.Logger(ctx).Error("skiptherest_plan.listPlans", "api_error", err, "tool", ref.Tool)
		return nil, err
	}
	if ref.Kind == "" && len(found.Kinds) > 0 {
		ref.Kind = found.Kinds[0]
	}
	for _, p := range found.Plans {
		// The tool as the query names it, because Steampipe holds each row against the query.
		d.StreamListItem(ctx, planRow{plan: p, Tool: ref.Tool, ToolName: found.Name, Kind: ref.Kind})
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}
