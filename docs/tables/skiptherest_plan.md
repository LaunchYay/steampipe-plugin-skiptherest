---
title: "Steampipe Table: skiptherest_plan - Query Software Plans using SQL"
description: "Allows users to query the plans of online software as their makers print them, with the page and the day behind each one."
---

# Table: skiptherest_plan - Query Software Plans using SQL

A plan is what the maker of a tool sells: a name, a price, and what is in it. Skip The Rest keeps them as the maker prints them, with the page they stand on.

## Table Usage Guide

The `skiptherest_plan` table has one row per plan. Use it to look up the plans of a tool, or to compare entry prices within a kind of software.

**Important Notes**
- Give `tool` or `kind` in the `where` clause. Without them the table asks the API for every tool, which takes a few minutes.
- `amount` is null when a price comes on request or depends on use. `price` says it in words.

## Examples

### The plans of one tool
See every plan with its price and its source.

```sql+postgres
select
  name,
  price,
  source_url,
  source_last_seen
from
  skiptherest_plan
where
  tool = 'clockify';
```

```sql+sqlite
select
  name,
  price,
  source_url,
  source_last_seen
from
  skiptherest_plan
where
  tool = 'clockify';
```

### Plans that are free
Find the free plans within a kind of software, and what is in them.

```sql+postgres
select
  tool_name,
  name,
  includes
from
  skiptherest_plan
where
  kind = 'booking-appointments'
  and amount::numeric = 0
  and not is_add_on;
```

```sql+sqlite
select
  tool_name,
  name,
  includes
from
  skiptherest_plan
where
  kind = 'booking-appointments'
  and cast(amount as numeric) = 0
  and not is_add_on;
```

### Plans that charge per person
List the monthly plans whose price grows with the team.

```sql+postgres
select
  tool_name,
  name,
  amount,
  currency
from
  skiptherest_plan
where
  kind = 'hours'
  and per = 'month'
  and per_person
order by
  amount::numeric;
```

```sql+sqlite
select
  tool_name,
  name,
  amount,
  currency
from
  skiptherest_plan
where
  kind = 'hours'
  and per = 'month'
  and per_person
order by
  cast(amount as numeric);
```

### Plans with a minimum number of people
Find plans that a very small team pays too much for.

```sql+postgres
select
  tool_name,
  name,
  minimum_people,
  price
from
  skiptherest_plan
where
  kind = 'small-crm'
  and minimum_people > 1;
```

```sql+sqlite
select
  tool_name,
  name,
  minimum_people,
  price
from
  skiptherest_plan
where
  kind = 'small-crm'
  and minimum_people > 1;
```
