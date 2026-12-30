---
title: k8s-cleaner - Kubernetes Controller that identifies, removes, or updates stale/orphaned or unhealthy resources
description: Common mistakes when writing a Cleaner and how to avoid them
tags:
    - Kubernetes
    - Controller
    - Kubernetes Resources
    - Identify
    - Update
    - Remove
authors:
    - Gianluca Mardente
---

## Common Mistakes

These are the mistakes that are easiest to make when writing a Cleaner. None of them is reported as an error: the Cleaner is accepted, and does something other than what was intended. Each one below was reproduced on a cluster.

### 1. A wildcard in the minute field runs the Cleaner every minute

`"* 0 * * *"` looks like "at midnight". The five fields are minute, hour, day of month, month and day of week, and the first one is a `*`. The Cleaner therefore runs every minute from 00:00 to 00:59, which is 60 times a day.

A Cleaner scheduled with `"* 14 * * *"` during the 14:00 hour was queued by the controller at 14:43, 14:44 and 14:45, and so on until 15:00.

Set the minute explicitly:

| Schedule | Runs |
|---|---|
| `"0 0 * * *"` | once a day, at midnight |
| `"0 * * * *"` | once an hour, on the hour |
| `"*/15 * * * *"` | every 15 minutes |
| `"0 8 * * 1-5"` | at 8AM, Monday to Friday |
| `"@every 1h30m"` | every hour and a half |

`kubectl get cleaner` shows the schedule, when the Cleaner last ran, and when it runs next, so a schedule that runs more often than intended is easy to spot:

```text
NAME         ACTION   SCHEDULE     LAST RUN   NEXT RUN               AGE
my-cleaner   Scan     * 14 * * *   25s        2026-12-30T13:46:00Z   2m54s
```

The time in `NEXT RUN` is UTC.

### 2. A Cleaner without an action deletes

If `action` is not set, it defaults to `Delete`:

```bash
$ kubectl get cleaner my-cleaner -o jsonpath='{.spec.action}'
Delete
```

Always set `action` explicitly. Start with `Scan`: the Cleaner evaluates its criteria and reports every match, but changes nothing. The `ACTION` column of `kubectl get cleaner` shows what each Cleaner is set to. See [Dry Run](features/dryrun/dryrun.md) and, once you switch to `Delete` or `Transform`, [Blast Radius Limit](features/blast_radius_limit/blast_radius_limit.md) and [Rollback](features/rollback/rollback.md).

### 3. A Transform runs again on its own output

A Cleaner with action `Transform` selects resources every time it runs. If the resource it just updated still matches the selection, the next run transforms it again, on the result of the first run.

The scheduled scaling example used to show this. It stores the current number of replicas in the annotation `previous-replicas`, then sets the replicas to zero. Run a second time, it stored the new number of replicas, which is zero, over the first one. A Deployment that started with 3 replicas ended with `replicas: 0` and `previous-replicas: "0"`, and the scale up in the morning restored nothing.

Select only the resources that still need the change. In this example, skip the resources that are already scaled down:

```lua
if hasPauseAnnotation(resource) and resource.spec.replicas ~= 0 then
  table.insert(resourceToPause, {resource = resource})
end
```

With this condition the Cleaner was run every minute, on purpose, and `previous-replicas` stayed at `"3"`. The example in this repository, [pause.yaml](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-automated-operations/scheduled-scaling), has this condition.

A good test for a transform: run it twice. The second run should change nothing.

### 4. Check a Cleaner before it runs for real

Set `action: Scan` and look at what would match, in the [Report](../reports/k8s-cleaner_reports.md) or in a [notification](../notifications/notifications.md). To check a Lua script against the resources you expect to match, and not match, without a cluster, follow the [validation instructions](https://github.com/gianlucam76/k8s-cleaner/tree/main/internal/controller/executor/validate_aggregatedselection).
