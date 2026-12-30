---
organization: LaunchYay
category: ["saas"]
icon_url: "/images/plugins/launchyay/skiptherest.svg"
brand_color: "#08090B"
display_name: "Skip The Rest"
short_name: "skiptherest"
description: "Steampipe plugin to query what online software costs for a team, its plans and price changes from Skip The Rest."
og_description: "Query software prices from Skip The Rest with SQL! Open source CLI. No DB required."
og_image: "/images/plugins/launchyay/skiptherest-social-graphic.png"
engines: ["steampipe", "sqlite", "postgres", "export"]
---

# Skip The Rest + Steampipe

[Skip The Rest](https://skiptherest.com) is a directory of online software for small teams. It works out what each tool costs for a given number of people, and keeps the maker's page and the day behind every price.

[Steampipe](https://steampipe.io) is an open-source zero-ETL engine to instantly query cloud APIs using SQL.

For example, what do time trackers cost for eight people?

```sql
select
  name,
  plan,
  per_month,
  currency
from
  skiptherest_cost
where
  kind = 'hours'
  and people = 8
order by
  per_month::numeric nulls last
limit 5;
```

## Documentation

- **[Table definitions & examples →](/plugins/launchyay/skiptherest/tables)**

## Get started

### Install

Download and install the latest Skip The Rest plugin:

```bash
steampipe plugin install launchyay/skiptherest
```

### Credentials

The [Skip The Rest API](https://skiptherest.com/api) is free and needs no key or account. It takes 120 requests a minute, and the plugin stays under that by itself.

### Configuration

Installing the latest skiptherest plugin will create a config file (`~/.steampipe/config/skiptherest.spc`) with a single connection named `skiptherest`:

```hcl
connection "skiptherest" {
  plugin = "launchyay/skiptherest"

  # The Skip The Rest API is public, so there is nothing to configure.
}
```

## Good to know

- Prices are in the currency that the maker charges in. Nothing is converted, so look at `currency` before you compare or add amounts.
- An amount is null when the maker doesn't print one. `price` and `calculation` say why.
- Prices change. `source_last_seen`, and `seen` in `sources`, is the day a price was last seen on the maker's page.

## Multiple Connections

The API gives everybody the same answers, so one connection is enough. If you do need more, you can combine them with an [aggregator](https://steampipe.io/docs/managing/connections#using-aggregators).
