# Skip The Rest Plugin for Steampipe

Use SQL to query what online software costs for a team, its plans and its price changes from [Skip The Rest](https://skiptherest.com).

- Documentation: [Table definitions & examples](docs/tables)
- Get involved: [Issues](https://github.com/LaunchYay/steampipe-plugin-skiptherest/issues)

## Quick start

The plugin isn't on the Steampipe Hub yet, so build it as described under [Developing](#developing). No key or account is needed.

Run a query:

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

## Tables

| Table | One row per |
|---|---|
| [skiptherest_cost](docs/tables/skiptherest_cost.md) | tool, with its cost for a number of people |
| [skiptherest_plan](docs/tables/skiptherest_plan.md) | plan of a tool, as its maker prints it |
| [skiptherest_tool](docs/tables/skiptherest_tool.md) | tool, with a verdict, limits and alternatives |
| [skiptherest_kind](docs/tables/skiptherest_kind.md) | kind of software |
| [skiptherest_change](docs/tables/skiptherest_change.md) | change of a price, plan or limit |

Every price keeps the page of its maker and the day it was last seen there. Amounts are in the currency of the maker and aren't converted.

## Developing

Prerequisites:

- [Steampipe](https://steampipe.io/downloads)
- [Golang](https://golang.org/doc/install)

Clone:

```sh
git clone https://github.com/LaunchYay/steampipe-plugin-skiptherest.git
cd steampipe-plugin-skiptherest
```

Build, which installs the new version to your `~/.steampipe/plugins` directory:

```sh
make
```

Configure the plugin:

```sh
cp config/* ~/.steampipe/config
```

Try it:

```sh
steampipe query
> .inspect skiptherest
```

`python3 tests/examples.py` runs every Postgres example of the documentation against the live API. The workflow in this repository does the same after each change.

## Who makes this

The team of Skip The Rest, with the help of an AI agent. Apache 2.0 licence.
