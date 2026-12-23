# Cron Expression Reference

The OCF Scheduler uses `cron expression` notation for all schedules. Expressions are parsed by the [go-cron](https://github.com/netresearch/go-cron) library, which supports standard cron syntax, optional seconds and year fields, extended day-of-month/day-of-week syntax, descriptor shortcuts, and timezone prefixes.

This page describes the current scheduler, and an older one can differ. To see how your scheduler reads an expression, and when it runs next, use `cf validate-schedule "EXPRESSION"`.

## Standard Cron Fields

By default an expression has 5 fields:

```
minute hour day-of-month(DOM) month day-of-week(DOW)
```

| Field | Required | Range | Named Values |
|---|---|---|---|
| Minute | Yes | `0-59` | None |
| Hour | Yes | `0-23` | None |
| Day of Month | Yes | `1-31` | None |
| Month | Yes | `1-12` | `JAN`-`DEC` (case-insensitive) |
| Day of Week | Yes | `0-7` (0 and 7 both represent Sunday) | `SUN`-`SAT` (case-insensitive) |

When both day-of-month and day-of-week are restricted, a day must match **both**. `0 4 1 * MON` runs at 4:00 AM only on a 1st of the month that falls on a Monday. Use `*` or `?` in one of the two fields to match on the other alone.

### Optional Seconds and Year Fields

Two more fields can be added around the default five:

```
second minute hour day-of-month month day-of-week          (6 fields)
second minute hour day-of-month month day-of-week year     (7 fields)
```

| Field | Range |
|---|---|
| Second | `0-59` |
| Year | `100` and above, e.g. `2027` or `2027-2030` |

With 6 fields the first field is seconds, unless the last field is a value of 100 or more, in which case it is a year: `30 0 9 * * *` runs at 9:00:30 AM daily, while `0 9 * * * 2027` runs at 9:00 AM daily during 2027.

### Operators

Operators can be used within any field to define schedules beyond a single fixed value.

| Syntax | Meaning | Example |
|---|---|---|
| `*` | Every value in the field's range | `* * * * *` — every minute |
| `N` | A specific value | `30 * * * *` — at minute 30 |
| `N-M` | An inclusive range; wraps around when N > M | `1-5` in day-of-week — Monday through Friday; `22-2` in hours — 22, 23, 0, 1, 2 |
| `N-M/S` | A range with a step | `0-30/5` in minutes — every 5 minutes from 0 to 30 |
| `*/S` | Wildcard with a step | `*/15` — every 15 units |
| `N/S` | Start at N, step by S to the field maximum | `5/10` in minutes — 5, 15, 25, 35, 45, 55 |
| `N,M,...` | A list of values | `1,15` in day-of-month — 1st and 15th |

### Examples

```
*/5 * ? * *            Every 5 minutes
30 14 * * *            2:30 PM daily
0 0 1 * *              Midnight on the 1st of every month
0 9 * * MON-FRI        9:00 AM on weekdays
30 */2 * * *           Minute 30 of every 2nd hour
0 0 1,15 * *           Midnight on the 1st and 15th of every month
0 8 * * MON,WED,FRI    8:00 AM on Monday, Wednesday, and Friday
0 22-6 * * *           Every hour from 10 PM to 6 AM (overnight)
0 0 * OCT-MAR *        Midnight daily during October through March
0-30/10 9 * * *        Minutes 0, 10, 20, 30 of 9 AM
0 9 L * *              9:00 AM on the last day of every month
0 9 15W * *            9:00 AM on the nearest weekday to the 15th
0 17 LW * *            5:00 PM on the last weekday of every month
0 10 * * FRI#1         10:00 AM on the first Friday of every month
0 12 * * THU#L         Noon on the last Thursday of every month
```

### Spreading runs with `H`

`H` lets the scheduler pick the value, so that jobs with the same expression do not all start at once. The value comes from the job or call: it stays the same from run to run, and another job usually gets another value.

| Syntax | Meaning | Example |
|---|---|---|
| `H` | One value from the field's range | `H * * * *` — once an hour, at a picked minute |
| `H(N-M)` | One value from N to M | `H H(1-5) * * *` — once a day, between 1:00 and 5:59 AM |
| `H/S` | Every S units from a picked start | `H/15 * * * *` — every 15 minutes, for example at 4, 19, 34, 49 |
| `H(N-M)/S` | The same, from N to M | `H(0-29)/10 * * * *` — 3 times in the first half of every hour |

`H/1` runs at every value, like `*`; use `H` alone for a single value. `H` must be a capital letter, its range takes numbers and not names, and it does not work in the year field. In the day-of-month field, `H` can pick 29, 30, or 31, and the job then skips the shorter months; use `H(1-28)` to run every month.

`cf validate-schedule job JOB-NAME "EXPRESSION"` shows the values that a job would get.

## Extended Day-of-Month Syntax

Extended operators are available in the day-of-month field for expressing relative and weekday-aware dates.

| Syntax | Meaning | Example |
|---|---|---|
| `?` | Same as `*` (wildcard) | `0 0 ? * MON` — midnight every Monday |
| `L` | Last day of the month | `0 0 L * *` — midnight on the last day |
| `L-N` | Nth day from the end of the month (N: 1-30) | `0 0 L-3 * *` — 3rd to last day |
| `NW` | Nearest weekday to the Nth day | `0 0 15W * *` — nearest weekday to the 15th |
| `LW` | Last weekday of the month | `0 0 LW * *` — last weekday |

These can be combined with commas and standard values: `1,15,L` means the 1st, 15th, and last day of the month.

## Extended Day-of-Week Syntax

Extended operators are available in the day-of-week field for expressing specific occurrences of a weekday within a month.

| Syntax | Meaning | Example |
|---|---|---|
| `?` | Same as `*` (wildcard) | `0 0 1 * ?` — midnight on the 1st of every month |
| `DOW#N` | Nth occurrence of a weekday in the month (N: 1-5) | `FRI#3` — 3rd Friday |
| `DOW#L` | Last occurrence of a weekday in the month | `FRI#L` — last Friday |
| `DOWL` | Same as `DOW#L` | `5L` or `FRIL` — last Friday |

These can be combined with commas and standard values: `MON,FRI#3,SUN#L` means every Monday, the 3rd Friday, and the last Sunday.

## Descriptor Shortcuts

Predefined schedules can be specified with an `@` prefix instead of writing out cron fields.

| Descriptor | Equivalent | Meaning |
|---|---|---|
| `@yearly` | `0 0 1 1 *` | Midnight, January 1st |
| `@annually` | `0 0 1 1 *` | Same as `@yearly` |
| `@monthly` | `0 0 1 * *` | Midnight, 1st of every month |
| `@weekly` | `0 0 * * 0` | Midnight every Sunday |
| `@daily` | `0 0 * * *` | Midnight every day |
| `@midnight` | `0 0 * * *` | Same as `@daily` |
| `@hourly` | `0 * * * *` | Start of every hour |
| `@every <duration>` | N/A | Fixed interval (e.g. `@every 1h30m`, `@every 5m`, `@every 30s`) |
| `@every_aligned <duration>` | N/A | Fixed interval that keeps its times when the scheduler restarts |

Both `@every` descriptors accept a Go duration string of at least one second: `s` (seconds), `m` (minutes), `h` (hours), and combinations such as `1h30m`. A scheduler can be set up to refuse schedules that run more often than a minimum interval.

`@every` counts from the moment the scheduler loads the schedule, so a restart moves its times. `@every_aligned` counts from midnight UTC on January 1, 1970: `@every_aligned 10m` always runs at 0, 10, 20, 30, 40, and 50 minutes past the hour.

## Several Schedules for One Job or Call

A job or call can have more than one schedule. When two of them are due at the same moment, it runs once, and the run appears in the history of only one of them.

## Timezone Support

By default, schedules are evaluated in the scheduler server's local timezone. There are two ways to specify a different timezone.

### Using the `--timezone` flag

The `schedule-job` and `schedule-call` commands accept a `--timezone` (`-t`) flag:

```
cf schedule-job my-job --timezone America/New_York "0 9 * * *"
cf schedule-call my-call -t Europe/Berlin "30 14 * * MON-FRI"
```

This is the recommended approach as it keeps the cron expression and timezone clearly separated.

### Prefixing the cron expression with an environment variable

Alternatively, the cron expression can be prefixed with a `TZ=` or `CRON_TZ=` environment variable, the same way a shell command can be prefixed with a variable assignment:

```
CRON_TZ=America/New_York 0 9 * * *
TZ=Europe/Berlin 30 14 * * MON-FRI
```

Both `CRON_TZ=` and `TZ=` are supported and behave identically.

> **Do not combine both methods.** If you use the `--timezone` flag, do not also include a `TZ=` or `CRON_TZ=` prefix in the expression. The flag works by prepending `CRON_TZ=` to the expression, so using both produces an expression with two timezone prefixes, which the scheduler rejects.

### Listing available timezones

Run `cf scheduler-time-zones` (alias: `stz`) to retrieve the list of supported timezones from the scheduler. The output includes each timezone's name, whether it observes daylight saving time (DST), any aliases, and which timezone the server itself is using.

The timezone value must be a valid [IANA timezone name](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones).

### Daylight saving time

The scheduler handles DST transitions automatically.

**Spring forward** (clocks skip an hour): a time in the skipped hour runs one hour later. A 2:30 AM job runs at 3:30 AM. If a schedule has several times in the skipped hour, they become one run, at the first of them: `*/30 2 * * *` runs once that day, at 3:00 AM. If the schedule also has a run at that later time, the job runs once then.

**Fall back** (clocks repeat an hour): a time in the repeated hour runs once, the first time the clock shows it. A 1:30 AM job runs once. The exception is a schedule that also runs at the same minute of the hour before or after, which runs both times: `0 * * * *` runs at 1:00 AM twice, and `30 1,2 * * *` runs at 1:30 AM twice.

`cf validate-schedule` warns about clock changes in the next 12 months that affect a schedule. It gives no warning when the hour field is `*`.

To avoid surprises around DST transitions, schedule time-sensitive jobs outside the typical 1:00–3:00 AM transition window, or use a timezone that does not observe DST (e.g. `UTC`, `America/Phoenix`).
