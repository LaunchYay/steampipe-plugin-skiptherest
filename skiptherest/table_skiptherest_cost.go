package skiptherest

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

type cost struct {
	Name  string `json:"name"`
	Page  string `json:"page"`
	Case  string `json:"for"`
	Costs price  `json:"costs"`
	// The tool and the kind as the query names them, because Steampipe holds each row against the query.
	Tool string `json:"-"`
	Kind string `json:"-"`
}

type price struct {
	Says        string      `json:"says"`
	PerMonth    json.Number `json:"a_month"`
	PerYear     json.Number `json:"a_year"`
	Once        json.Number `json:"once"`
	Currency    string      `json:"currency"`
	Plan        string      `json:"plan"`
	Calculation string      `json:"how"`
	YearUpfront any         `json:"a_year_at_once"`
	Sources     []any       `json:"seen_at"`
}

func tableCost(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "skiptherest_cost",
		Description: "What each tool costs for a given number of people, which plan that takes and how the amount is made up.",
		List: &plugin.ListConfig{
			ParentHydrate: listToolRefs,
			Hydrate:       listCosts,
			KeyColumns:    plugin.OptionalColumns([]string{"tool", "kind", "people", "pay"}),
			IgnoreConfig:  &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: ignoreNotFound},
		},
		Columns: []*plugin.Column{
			{Name: "tool", Type: proto.ColumnType_STRING, Description: "The identifier of the tool."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the tool."},
			{Name: "kind", Type: proto.ColumnType_STRING, Description: "The kind of software that the price is worked out for."},
			{Name: "people", Type: proto.ColumnType_INT, Transform: transform.FromQual("people"), Description: "The number of people that use it. Without it the price is for the usual case of the kind."},
			{Name: "pay", Type: proto.ColumnType_STRING, Transform: transform.FromQual("pay"), Description: "How to pay: year for whatever costs least over a year, month for only what can be stopped any month. Without it the price is by the month."},
			{Name: "case_description", Type: proto.ColumnType_STRING, Transform: transform.FromField("Case"), Description: "The case that the price is for, in words."},
			{Name: "price", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.Says"), Description: "The price in words. Also free, on request or not known."},
			{Name: "per_month", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.PerMonth").Transform(amountText), Description: "The cost per month. Null when it isn't known."},
			{Name: "per_year", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.PerYear").Transform(amountText), Description: "The cost of twelve months. Null when it isn't known."},
			{Name: "once", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.Once").Transform(amountText), Description: "The amount of what is paid once."},
			{Name: "currency", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.Currency").NullIfZero(), Description: "The currency that the maker charges in. Nothing is converted."},
			{Name: "plan", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.Plan").NullIfZero(), Description: "The plan that this case needs."},
			{Name: "calculation", Type: proto.ColumnType_STRING, Transform: transform.FromField("Costs.Calculation").NullIfZero(), Description: "How the amount is made up, or why it isn't known."},
			{Name: "year_upfront", Type: proto.ColumnType_JSON, Transform: transform.FromField("Costs.YearUpfront"), Description: "What it costs when a year is paid at once, where that is cheaper."},
			{Name: "sources", Type: proto.ColumnType_JSON, Transform: transform.FromField("Costs.Sources"), Description: "The pages of the maker that the price rests on, their words and the day they were last seen."},
			{Name: "page", Type: proto.ColumnType_STRING, Description: "The page of this price on Skip The Rest."},
			{Name: "title", Type: proto.ColumnType_STRING, Transform: transform.FromField("Name"), Description: "Title of the resource."},
		},
	}
}

func listCosts(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (any, error) {
	ref := h.Item.(toolRef)
	query := url.Values{"tool": {ref.Tool}}
	if ref.Kind != "" {
		query.Set("kind", ref.Kind)
	}
	if qual := d.EqualsQuals["people"]; qual != nil {
		query.Set("people", strconv.FormatInt(qual.GetInt64Value(), 10))
	}
	if pay := d.EqualsQualString("pay"); pay != "" {
		query.Set("pay", pay)
	}
	answer := cost{Tool: ref.Tool, Kind: ref.Kind}
	if err := get(ctx, "cost", query, &answer); err != nil {
		plugin.Logger(ctx).Error("skiptherest_cost.listCosts", "api_error", err, "tool", ref.Tool)
		return nil, err
	}
	d.StreamListItem(ctx, answer)
	return nil, nil
}

// amountText keeps an amount as the API wrote it, so that it isn't rounded. Free is 0, and null is not known.
func amountText(_ context.Context, d *transform.TransformData) (any, error) {
	number, ok := d.Value.(json.Number)
	if !ok || number == "" {
		return nil, nil
	}
	return number.String(), nil
}
