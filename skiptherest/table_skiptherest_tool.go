package skiptherest

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// toolRef is a tool as the lists have it.
type toolRef struct {
	Tool string `json:"tool"`
	Name string `json:"name"`
	Page string `json:"page"`
	// Kind is the kind that the tool was listed under, not a part of the answer.
	Kind string `json:"-"`
}

type tool struct {
	Tool         string   `json:"tool"`
	Name         string   `json:"name"`
	Page         string   `json:"page"`
	Description  string   `json:"is"`
	Kinds        []string `json:"kinds"`
	Maker        string   `json:"maker"`
	Website      string   `json:"site"`
	Verdict      string   `json:"verdict"`
	TakeItIf     []string `json:"take_it_if"`
	LeaveItIf    []string `json:"leave_it_if"`
	Limits       []string `json:"limits"`
	BeforeYouPay []string `json:"before_you_pay"`
	Points       []any    `json:"points"`
	Alternatives []any    `json:"instead"`
	CheckedOn    string   `json:"checked"`
	StoppedOn    string   `json:"stopped"`
	Plans        []plan   `json:"plans"`
}

type plan struct {
	Name           string      `json:"name"`
	Price          string      `json:"costs"`
	Amount         json.Number `json:"amount"`
	Currency       string      `json:"currency"`
	Per            string      `json:"per"`
	PerPerson      bool        `json:"each_person"`
	MinimumPeople  int64       `json:"least_people"`
	IsAddOn        bool        `json:"beside_a_plan"`
	Includes       []string    `json:"holds"`
	Note           string      `json:"note"`
	SourceURL      string      `json:"page"`
	SourceText     string      `json:"words"`
	SourceLastSeen string      `json:"seen"`
}

func tableTool(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "skiptherest_tool",
		Description: "Online software for small teams, with a verdict, its limits and what to take instead.",
		List: &plugin.ListConfig{
			Hydrate:    listTools,
			KeyColumns: plugin.OptionalColumns([]string{"kind"}),
		},
		Get: &plugin.GetConfig{
			KeyColumns:   plugin.SingleColumn("tool"),
			Hydrate:      getTool,
			IgnoreConfig: &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: ignoreNotFound},
		},
		Columns: []*plugin.Column{
			{Name: "tool", Type: proto.ColumnType_STRING, Description: "The identifier of the tool."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the tool."},
			{Name: "kind", Type: proto.ColumnType_STRING, Hydrate: getTool, Transform: transform.From(toolKind), Description: "The kind of software that the tool was listed under, or its first one."},
			{Name: "description", Type: proto.ColumnType_STRING, Hydrate: getTool, Description: "What the tool is, in one line."},
			{Name: "maker", Type: proto.ColumnType_STRING, Hydrate: getTool, Description: "Who makes the tool."},
			{Name: "website", Type: proto.ColumnType_STRING, Hydrate: getTool, Description: "The website of the tool."},
			{Name: "verdict", Type: proto.ColumnType_STRING, Hydrate: getTool, Description: "The verdict of Skip The Rest."},
			{Name: "checked_on", Type: proto.ColumnType_TIMESTAMP, Hydrate: getTool, Description: "The day of the oldest fact about the tool."},
			{Name: "stopped_on", Type: proto.ColumnType_TIMESTAMP, Hydrate: getTool, Description: "The day the tool stopped, if it did."},
			{Name: "kinds", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "All kinds of software that the tool belongs to."},
			{Name: "take_it_if", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "When the tool is a good choice."},
			{Name: "leave_it_if", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "When it isn't."},
			{Name: "limits", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "What the plans leave out or cap."},
			{Name: "before_you_pay", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "What to know before paying, such as refunds."},
			{Name: "points", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "What the tool has, each with the page of its maker that shows it."},
			{Name: "alternatives", Type: proto.ColumnType_JSON, Hydrate: getTool, Description: "What to take instead, and what each does better."},
			{Name: "page", Type: proto.ColumnType_STRING, Description: "The page of this tool on Skip The Rest."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Name"), Description: "Title of the resource."},
		},
	}
}

func listTools(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	return nil, streamTools(ctx, d, d.EqualsQualString("kind"))
}

// listToolRefs is the parent of the tables with rows per tool. It asks nothing when the query names the tool.
func listToolRefs(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	if name := d.EqualsQualString("tool"); name != "" {
		d.StreamListItem(ctx, toolRef{Tool: name, Kind: d.EqualsQualString("kind")})
		return nil, nil
	}
	return nil, streamTools(ctx, d, d.EqualsQualString("kind"))
}

func streamTools(ctx context.Context, d *plugin.QueryData, only string) error {
	names := []string{only}
	if only == "" {
		kinds, err := fetchKinds(ctx, "")
		if err != nil {
			plugin.Logger(ctx).Error("skiptherest_tool.streamTools", "api_error", err)
			return err
		}
		names = nil
		for _, k := range kinds {
			names = append(names, k.Kind)
		}
	}
	seen := map[string]bool{}
	for _, name := range names {
		kinds, err := fetchKinds(ctx, name)
		if err != nil {
			plugin.Logger(ctx).Error("skiptherest_tool.streamTools", "api_error", err, "kind", name)
			return err
		}
		for _, k := range kinds {
			for _, ref := range k.All {
				// A tool of two kinds is one row, unless the query is about one of them.
				if seen[ref.Tool] {
					continue
				}
				seen[ref.Tool] = true
				ref.Kind = k.Kind
				d.StreamListItem(ctx, ref)
				if d.RowsRemaining(ctx) == 0 {
					return nil
				}
			}
		}
	}
	return nil
}

func getTool(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (any, error) {
	name := d.EqualsQualString("tool")
	if ref, ok := h.Item.(toolRef); ok {
		name = ref.Tool
	}
	if name == "" {
		return nil, nil
	}
	found, err := fetchTool(ctx, name)
	if err != nil {
		plugin.Logger(ctx).Error("skiptherest_tool.getTool", "api_error", err, "tool", name)
		return nil, err
	}
	return *found, nil
}

func fetchTool(ctx context.Context, name string) (*tool, error) {
	var answer tool
	if err := get(ctx, "tool", url.Values{"tool": {name}}, &answer); err != nil {
		return nil, err
	}
	return &answer, nil
}

func ignoreNotFound(_ context.Context, _ *plugin.QueryData, _ *plugin.HydrateData, err error) bool {
	return isNotFound(err)
}

func toolKind(_ context.Context, d *transform.TransformData) (any, error) {
	if ref, ok := d.HydrateItem.(toolRef); ok && ref.Kind != "" {
		return ref.Kind, nil
	}
	if ref, ok := d.HydrateResults["listTools"].(toolRef); ok && ref.Kind != "" {
		return ref.Kind, nil
	}
	if found, ok := d.HydrateItem.(tool); ok && len(found.Kinds) > 0 {
		return found.Kinds[0], nil
	}
	return nil, nil
}
