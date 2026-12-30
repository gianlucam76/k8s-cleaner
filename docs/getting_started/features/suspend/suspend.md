---
title: k8s-cleaner - Kubernetes Controller that identifies, removes, or updates stale/orphaned or unhealthy resources
description: Suspend a Cleaner and protect single resources with the skip annotation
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

## Suspend a Cleaner

`suspend: true` stops a Cleaner without deleting it. Its configuration, schedule and history stay in place, so it can be resumed later with a single change.

While a Cleaner is suspended:

- No scheduled run starts.
- On-demand runs requested from the dashboard are refused, and "trigger all" skips it.
- Runs that were already waiting in the queue are dropped when a worker picks them up.
- This holds for every `action`, `Scan` included: no Report update and no notification is produced.

A run that is already executing is not interrupted.

When `suspend` is set back to `false` the Cleaner waits for its next scheduled time. Runs missed while it was suspended are not replayed, however long it was suspended.

!!! example ""

    ```yaml
    ---
    apiVersion: apps.projectsveltos.io/v1alpha1
    kind: Cleaner
    metadata:
      name: unused-configmaps
    spec:
      schedule: "0 * * * *"
      action: Delete
      suspend: true
      resourcePolicySet:
        resourceSelectors:
        - namespace: test
          kind: ConfigMap
          group: ""
          version: v1
          evaluate: |
            function evaluate()
              hs = {}
              hs.matching = true
              return hs
            end
    ```

To suspend or resume an existing Cleaner:

```bash
kubectl patch cleaner unused-configmaps --type=merge -p '{"spec":{"suspend":true}}'
kubectl patch cleaner unused-configmaps --type=merge -p '{"spec":{"suspend":false}}'
```

`kubectl get cleaners` shows a `Suspend` column, and `status.nextScheduleTime` is empty while the Cleaner is suspended.

## Protect a Single Resource with an Annotation

Annotate a resource with `k8s-cleaner.projectsveltos.io/skip: "true"` and no Cleaner will touch it:

```bash
kubectl annotate configmap my-config -n test k8s-cleaner.projectsveltos.io/skip=true
```

The resource is excluded before the `evaluate` Lua function runs, so it is never deleted or transformed, and it does not appear in Reports or notifications either. This holds for every `action`: a `Scan` that is used as a dry run of a `Delete` shows exactly what the real run would remove.

Only the value `"true"` opts a resource out. Remove the annotation, or set any other value, to make it eligible again.

Cleaners are cluster-scoped and are written by cluster administrators. Anyone who can annotate a resource can therefore exclude it from cleanup, including from a Cleaner they do not own.
