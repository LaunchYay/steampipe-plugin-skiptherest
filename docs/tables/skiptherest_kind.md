---
title: "Steampipe Table: skiptherest_kind - Query Kinds of Software using SQL"
description: "Allows users to query the kinds of software that Skip The Rest compares, and what is compared in each."
---

# Table: skiptherest_kind - Query Kinds of Software using SQL

A kind is a group of tools that do the same job, such as time tracking or sending invoices.

## Table Usage Guide

The `skiptherest_kind` table has one row per kind. Use it to find the value for `kind` in the other tables, and to see what is compared in a kind.

## Examples

### List all kinds
Find the identifier to use in the other tables.

```sql+postgres
select
  kind,
  name,
  tool_count
from
  skiptherest_kind
order by
  name;
```

```sql+sqlite
select
  kind,
  name,
  tool_count
from
  skiptherest_kind
order by
  name;
```

### What is compared in a kind
See each point and what a yes means exactly.

```sql+postgres
select
  p ->> 'name' as point,
  p ->> 'means' as meaning
from
  skiptherest_kind,
  jsonb_array_elements(points) as p
where
  kind = 'hours';
```

```sql+sqlite
select
  json_extract(p.value, '$.name') as point,
  json_extract(p.value, '$.means') as meaning
from
  skiptherest_kind,
  json_each(points) as p
where
  kind = 'hours';
```

### The case behind the default prices
See for which team prices are worked out when a query names no number of people.

```sql+postgres
select
  name,
  usual_case
from
  skiptherest_kind;
```

```sql+sqlite
select
  name,
  usual_case
from
  skiptherest_kind;
```

### The kinds with the most tools
See where there is the most to choose from.

```sql+postgres
select
  name,
  tool_count,
  page
from
  skiptherest_kind
order by
  tool_count desc
limit 3;
```

```sql+sqlite
select
  name,
  tool_count,
  page
from
  skiptherest_kind
order by
  tool_count desc
limit 3;
```
