---
title: "Steampipe Table: skiptherest_change - Query Software Price Changes using SQL"
description: "Allows users to query what changed at online software: prices, plans, limits and tools that stopped."
---

# Table: skiptherest_change - Query Software Price Changes using SQL

Makers change their prices and plans. Skip The Rest keeps what it was and what it became, with the page that shows it.

## Table Usage Guide

The `skiptherest_change` table has one row per change, the newest first. Use it to watch the tools that you pay for.

**Important Notes**
- Without a condition on `changed_on` the table has the last 30 days.

## Examples

### Changes of the last 30 days
See what changed lately.

```sql+postgres
select
  changed_on,
  name,
  type,
  description
from
  skiptherest_change;
```

```sql+sqlite
select
  changed_on,
  name,
  type,
  description
from
  skiptherest_change;
```

### Prices that went up since a day
Find price rises within a longer period.

```sql+postgres
select
  changed_on,
  name,
  old_value,
  new_value,
  source_url
from
  skiptherest_change
where
  changed_on >= '2026-10-01'
  and type = 'price'
  and went_up;
```

```sql+sqlite
select
  changed_on,
  name,
  old_value,
  new_value,
  source_url
from
  skiptherest_change
where
  changed_on >= '2026-10-01'
  and type = 'price'
  and went_up;
```

### What changed at one tool
Follow a tool that you use.

```sql+postgres
select
  changed_on,
  type,
  description
from
  skiptherest_change
where
  tool = 'toggl'
  and changed_on >= '2026-01-01';
```

```sql+sqlite
select
  changed_on,
  type,
  description
from
  skiptherest_change
where
  tool = 'toggl'
  and changed_on >= '2026-01-01';
```

### Changes by type
Count what kind of changes there were.

```sql+postgres
select
  type,
  count(*)
from
  skiptherest_change
where
  changed_on >= '2026-01-01'
group by
  type;
```

```sql+sqlite
select
  type,
  count(*)
from
  skiptherest_change
where
  changed_on >= '2026-01-01'
group by
  type;
```
