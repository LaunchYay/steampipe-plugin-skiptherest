---
title: "Steampipe Table: skiptherest_cost - Query What Software Costs using SQL"
description: "Allows users to query what online software costs for a given number of people, with the plan that takes and the source of the price."
---

# Table: skiptherest_cost - Query What Software Costs using SQL

Skip The Rest works out what a tool costs for a team: which plan it needs, how the amount is made up, and what a year at once saves. Each price keeps the page of the maker that it rests on.

## Table Usage Guide

The `skiptherest_cost` table has one row per tool, for the number of people in the query. Use it to compare the tools of one kind at your own team size, or to see what a tool will cost once the team grows.

**Important Notes**
- Give `kind` or `tool` in the `where` clause. Without them the table asks the API for every tool, which takes a few minutes.
- `people` is the number of people that use the tool. Without it the price is for the usual case of that kind, which `case_description` names.
- `pay` can be `year`, for whatever costs least over a year, or `month`, for only what can be stopped any month.
- Amounts are in the currency of the maker. Look at `currency` before you compare them.

## Examples

### What each time tracker costs for eight people
Compare the tools of one kind at your own team size.

```sql+postgres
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
  per_month::numeric nulls last;
```

```sql+sqlite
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
  cast(per_month as numeric) nulls last;
```

### What one tool costs, and how the amount is made up
See which plan a team needs and where the price was read.

```sql+postgres
select
  name,
  plan,
  price,
  calculation,
  sources
from
  skiptherest_cost
where
  tool = 'toggl'
  and people = 12;
```

```sql+sqlite
select
  name,
  plan,
  price,
  calculation,
  sources
from
  skiptherest_cost
where
  tool = 'toggl'
  and people = 12;
```

### Tools that are free for five people
Find the tools of a kind that cost nothing at your size.

```sql+postgres
select
  name,
  plan,
  page
from
  skiptherest_cost
where
  kind = 'newsletters'
  and people = 5
  and per_month::numeric = 0;
```

```sql+sqlite
select
  name,
  plan,
  page
from
  skiptherest_cost
where
  kind = 'newsletters'
  and people = 5
  and cast(per_month as numeric) = 0;
```

### What a year at once saves
List where paying for a year is cheaper than twelve months.

```sql+postgres
select
  name,
  price,
  year_upfront ->> 'says' as year_upfront,
  (year_upfront ->> 'saves_a_year')::numeric as saves_a_year,
  currency
from
  skiptherest_cost
where
  kind = 'small-crm'
  and people = 6
  and year_upfront is not null
order by
  saves_a_year desc;
```

```sql+sqlite
select
  name,
  price,
  json_extract(year_upfront, '$.says') as year_upfront,
  cast(json_extract(year_upfront, '$.saves_a_year') as numeric) as saves_a_year,
  currency
from
  skiptherest_cost
where
  kind = 'small-crm'
  and people = 6
  and year_upfront is not null
order by
  saves_a_year desc;
```
