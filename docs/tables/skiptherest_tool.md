---
title: "Steampipe Table: skiptherest_tool - Query Software Tools using SQL"
description: "Allows users to query online software for small teams, with a verdict, limits and alternatives."
---

# Table: skiptherest_tool - Query Software Tools using SQL

A tool is one piece of online software, such as a time tracker or a CRM. Skip The Rest says who it suits, what its plans leave out, and what to take instead.

## Table Usage Guide

The `skiptherest_tool` table has one row per tool. Use it to look up a tool, or to list the tools of one kind of software.

**Important Notes**
- A tool that belongs to more than one kind is one row. `kinds` has all of them.

## Examples

### The tools of one kind
List the tools you can choose from.

```sql+postgres
select
  name,
  description,
  website
from
  skiptherest_tool
where
  kind = 'signing-contracts';
```

```sql+sqlite
select
  name,
  description,
  website
from
  skiptherest_tool
where
  kind = 'signing-contracts';
```

### The verdict on one tool
Read who should take a tool and who should not.

```sql+postgres
select
  name,
  verdict,
  take_it_if,
  leave_it_if
from
  skiptherest_tool
where
  tool = 'toggl';
```

```sql+sqlite
select
  name,
  verdict,
  take_it_if,
  leave_it_if
from
  skiptherest_tool
where
  tool = 'toggl';
```

### What to take instead
List the alternatives to a tool, and what each does better.

```sql+postgres
select
  t.name,
  a ->> 'name' as alternative,
  a ->> 'better' as does_better
from
  skiptherest_tool as t,
  jsonb_array_elements(t.alternatives) as a
where
  t.tool = 'clockify';
```

```sql+sqlite
select
  t.name,
  json_extract(a.value, '$.name') as alternative,
  json_extract(a.value, '$.better') as does_better
from
  skiptherest_tool as t,
  json_each(t.alternatives) as a
where
  t.tool = 'clockify';
```

### What the plans of a tool leave out
Read the limits before you choose.

```sql+postgres
select
  name,
  limits,
  before_you_pay
from
  skiptherest_tool
where
  tool = 'clockify';
```

```sql+sqlite
select
  name,
  limits,
  before_you_pay
from
  skiptherest_tool
where
  tool = 'clockify';
```
