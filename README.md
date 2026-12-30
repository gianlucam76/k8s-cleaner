
[![CI](https://github.com/gianlucam76/k8s-cleaner/actions/workflows/main.yaml/badge.svg)](https://github.com/gianlucam76/k8s-cleaner/actions)
[![CodeQL](https://github.com/gianlucam76/k8s-cleaner/actions/workflows/codeql.yaml/badge.svg)](https://github.com/gianlucam76/k8s-cleaner/actions/workflows/codeql.yaml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/gianlucam76/k8s-cleaner/badge)](https://scorecard.dev/viewer/?uri=github.com/gianlucam76/k8s-cleaner)
[![Docker Pulls](https://img.shields.io/docker/pulls/projectsveltos/k8s-cleaner.svg)](https://store.docker.com/community/images/projectsveltos/k8s-cleaner)
[![Release](https://img.shields.io/github/v/release/gianlucam76/k8s-cleaner)](https://github.com/gianlucam76/k8s-cleaner/releases)
[![Slack](https://img.shields.io/badge/join%20slack-%23projectsveltos-brighteen)](https://join.slack.com/t/projectsveltos/shared_invite/zt-1hraownbr-W8NTs6LTimxLPB8Erj8Q6Q)
[![Website](https://img.shields.io/badge/website-projectsveltos.io-blue)](https://website.projectsveltos.io)
[![Twitter Follow](https://img.shields.io/twitter/follow/projectsveltos?style=social)](https://twitter.com/projectsveltos)
[![License](https://img.shields.io/badge/license-Apache-blue.svg)](LICENSE)
<!-- ALL-CONTRIBUTORS-BADGE:START - Do not remove or modify this section -->
[![All Contributors](https://img.shields.io/badge/all_contributors-6-orange.svg?style=flat-square)](#contributors-)
<!-- ALL-CONTRIBUTORS-BADGE:END -->

<img src="https://raw.githubusercontent.com/gianlucam76/k8s-cleaner/main/assets/logo.png" width="200">

The Kubernetes controller __Cleaner__ identifies, removes, or updates stale/orphaned or unhealthy resources to maintain a clean and efficient Kubernetes cluster. It is designed to handle any Kubernetes resource types (including your own custom resources) and provides sophisticated filtering capabilities, including label-based selection and custom Lua-based criteria.
__Cleaner__ can also be used to identify unhealthy resources.

k8s-cleaner keeps you in the loop with handy notifications through:

1. <img src="assets/slack_logo.png" alt="Slack" width="30" />  [__Slack__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#slack-notifications-example)
1. <img src="assets/webex_logo.png" alt="Webex" width="30" />  [__Webex__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#webex-notifications-example)
1. <img src="assets/discord_logo.png" alt="Discord" width="30" />  [__Discord__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#discord-notifications-example)
1. <img src="assets/teams_logo.svg" alt="Teams" width="30" />  [__Teams__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#teams-notifications-example)
1. <img src="assets/telegram_logo.png" alt="Telegram" width="30" />  [__Telegram__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#telegram-notifications-example)
1. <img src="assets/smtp_logo.png" alt="SMTP" width="30" />  [__SMTP__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#smtp-notifications-example)
1.  [__Kubernetes Event__](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications#kubernetes-event-notifications-example)
1.  [__Reports__](https://gianlucam76.github.io/k8s-cleaner/reports/k8s-cleaner_reports)

Each notification contains list of all resources successfully deleted (or modified) by k8s-cleaner. Choose what works best for you!

Currently k8s-cleaner has rich set of working examples to **identify** and **list** **unused**:

- [ConfigMaps](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/configmaps)/[Secrets](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/secrets)
- [ClusterRoles](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/clusterroles)/[Roles](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/roles)
- [ServiceAccounts](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/service-accounts)
- [PersistentVolumes](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/persistent-volumes)/[PersistentVolumeClaims](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/persistent-volume-claims)
- [Deployments](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/deployments)/[StatefulSets](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/stateful-sets)
- [Identify resources based on annotation indicating the maximum lifespan or the expiration date](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/time_based_delete)
- More

There are also examples to identify unhealthy resources:

  - [Pods Mounting Secrets with Old Content](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unhealthy-resources/pod-with-outdated-secrets): Detect pods that are not utilizing the most recent Secret data.
  - [Pods Using Expired Certificates](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unhealthy-resources/pod-with-expired-certificates): Pinpoint pods that are operating with expired security certificates.
  - [Pods with Repeated FailedMount Events](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unhealthy-resources/pod-with-failedmount-events): Identify pods stuck unable to mount a volume.
  - [Pods with an OOM in Their Previous Log](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unhealthy-resources/pod-with-oom-in-logs): Identify crash-looping pods whose last exit was an out-of-memory kill.

And examples that combine resource state with **live Prometheus metrics**:

  - [Scale Down Deployments on High Error Rate](https://github.com/gianlucam76/k8s-cleaner/tree/main/internal/controller/executor/validate_resourceselector/metrics): Scale Deployments to zero when the HTTP error rate reported by Prometheus exceeds a threshold.
  - [Restart Memory-Saturated Pods](https://gianlucam76.github.io/k8s-cleaner/getting_started/examples/metrics/metric_based_selection): Delete Pods when their memory working set exceeds 90% of the configured limit.

![k8s-cleaner in action](docs/assets/sveltos_roomba.gif)

## Safe by default

A cleanup tool is only useful if you trust it not to remove the wrong thing. Cleaner is built around that.

**Look before you act.** All but four of the examples in this repository ship with `action: Scan`. A Scan evaluates your criteria and reports every match, but changes nothing. Review the result in a [Report](https://gianlucam76.github.io/k8s-cleaner/reports/k8s-cleaner_reports), a [notification](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications) or the dashboard, and switch to `Delete` once the list is what you expect. The other four examples use `Transform` to update workloads.

**Set the action explicitly.** If `action` is omitted, it defaults to `Delete`.

**Cap the damage.** [`blastRadiusLimit`](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/blast_radius_limit/blast_radius_limit) aborts a `Delete` or `Transform` run before anything is touched when too many resources match, for example after a typo in a label filter or a bug in a Lua script. The matches are still reported, so you can see what would have happened.

**Pause it, or exempt a resource.** [`suspend: true`](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/suspend/suspend) stops a Cleaner from running without deleting it, and an annotation `k8s-cleaner.projectsveltos.io/skip: "true"` on any resource keeps every Cleaner away from it.

**Undo the last run.** With [`rollback`](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/rollback/rollback), the state of every resource is captured before it is deleted or transformed, and the most recent execution can be reverted. Only the last execution is kept.

```yaml
apiVersion: apps.projectsveltos.io/v1alpha1
kind: Cleaner
metadata:
  name: unused-configmaps
spec:
  schedule: "0 3 * * *"
  action: Delete
  blastRadiusLimit:
    maxCount: 5
  rollback:
    storage: Report
  notifications:
  - name: report
    type: CleanerReport
  resourcePolicySet:
    resourceSelectors:
    - kind: ConfigMap
      group: ""
      version: v1
      namespace: test
      labelFilters:
      - key: temporary
        operation: Equal
        value: "true"
```

### Run it with read-only access

If you are wary of what Cleaner could do, do not give it the permission to do it. Cleaner can only delete or update what its ServiceAccount is allowed to, and the Helm chart grants the controller full access by default. Set `rbac.create=false` (this also skips the chart's metrics and proxy roles, so create those if you use them) and bind the role below to the controller's ServiceAccount instead.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: k8s-cleaner-readonly
rules:
# Read every resource a Cleaner may select
- apiGroups: ["*"]
  resources: ["*"]
  verbs: ["get", "list", "watch"]
# Cleaner bookkeeping: finalizer and status
- apiGroups: ["apps.projectsveltos.io"]
  resources: ["cleaners", "cleaners/status", "cleaners/finalizers"]
  verbs: ["update", "patch"]
# Scan results
- apiGroups: ["apps.projectsveltos.io"]
  resources: ["reports"]
  verbs: ["create", "update", "patch", "delete"]
# Only needed by the Event notification type
- apiGroups: ["events.k8s.io"]
  resources: ["events"]
  verbs: ["create", "patch"]
```

Every Cleaner with `action: Scan` keeps working: it reads the selected resources and writes its own Report, and it never modifies what it finds. A Cleaner with `action: Delete` or `Transform` is refused by the API server on every resource, nothing is changed, and the `403` is shown in the Cleaner's `status.failureMessage`. Once you trust what a Cleaner selects, grant the `delete` or `update` verb on those resource kinds only.

Two details. `get`, `list` and `watch` on `*` include Secrets, so narrow `resources` to the kinds your Cleaners select if that matters to you. And `occurrenceThreshold` keeps a registry ConfigMap in the controller's namespace: without `create`, `update` and `delete` on ConfigMaps there, a Scan still reports but logs `failed to update registry` and the occurrence counters are not kept.

## Reclaim cluster spend

Resources nobody uses still show up on the bill. These examples find the objects behind it:

- [Unused PersistentVolumeClaims](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/persistent-volume-claims) and [PersistentVolumes that are not bound](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/persistent-volumes): storage you pay for by capacity, whether or not a Pod mounts it.
- [Services with no endpoints](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unhealthy-resources/services): a Service of type LoadBalancer keeps its cloud load balancer after the workload behind it is gone.
- [Nodes with no Pods scheduled](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/nodes): capacity that runs no workload.
- [Scheduled scaling](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-automated-operations/scheduled-scaling): scale labelled workloads down in the evening and back up in the morning.
- [Time-based deletion](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources/time_based_delete): remove Deployments, StatefulSets and Services once their `cleaner/ttl` annotation expires.

Cleaner does not price anything: it finds the resources, and removes them only when you tell it to. Start with `action: Scan`, read the Report, and decide from there.

## Features and Capabilities

1️⃣ [**Schedule**](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/schedule/schedule): Specify the frequency at which the k8s-cleaner should scan the cluster and identify stale resources. Utilise the Cron syntax to define recurring schedules.

2️⃣ [**DryRun**](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/dryrun/dryrun): Enable safe testing of the k8s-cleaner filtering logic without affecting actual resource configurations. Resources matching the criteria will get identified, but no changes will get applied.

3️⃣ [**Label Filtering**](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/label_filters/label_filters): Select resources based on user-defined labels, filtering out unwanted or outdated components. Refine the selection based on label key, operation (equal, different, etc.), and value.

4️⃣ **Lua-based Selection Criteria**: Leverage the [Lua](https://lua.org) scripting language to create complex and dynamic selection criteria, catering to specific resource management needs. Define custom logic to identify and handle stale resources. To validate the Cleaner configuration, have a look [here](https://github.com/gianlucam76/k8s-cleaner/tree/main/internal/controller/executor/validate_resourceselector).

5️⃣ [**Notifications**](https://gianlucam76.github.io/k8s-cleaner/notifications/notifications): Stay informed! The k8s-cleaner keeps users in the loop about every cleaned-up resource, whether removed or optimized. Get detailed notification lists and pick your preferred channel: Slack, Webex, Discord, Teams, Telegram, SMTP or reports.

6️⃣ [**Web Dashboard**](https://gianlucam76.github.io/k8s-cleaner/getting_started/install/install#web-dashboard): Visualize your cluster's health! Use the optional embedded dashboard to browse scan results via a responsive UI, inspect your Lua scripts, and trigger on-demand cleanup tasks with a single click. It can be easily enabled via Helm and supports both dark mode and read-only configurations.

7️⃣ [**Metric-based Selection**](https://gianlucam76.github.io/k8s-cleaner/getting_started/examples/metrics/metric_based_selection): Query any Prometheus-compatible endpoint before evaluating each resource. The results are exposed as a global `metrics` table in the Lua script, so you can gate resource matching on live metric values — for example, scale down Deployments only when their HTTP error rate exceeds 5%, or restart Pods only when memory saturation is reported by Prometheus.

8️⃣ [**Rollback**](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/rollback/rollback): Capture the state of every resource right before a `Delete` or `Transform` action, so the most recent execution can be reverted with a single API call, no PersistentVolume required.

9️⃣ [**Event and Log-based Selection**](https://gianlucam76.github.io/k8s-cleaner/getting_started/examples/events_logs/events_logs_selection): Fetch recent Events and, for Pods, container log tails before evaluating each resource. Exposed as `events` and `logs`/`logsByContainer` globals in the Lua script — for example, delete Pods that accumulated repeated `FailedMount` events, or ones whose previous crashed instance logged an out-of-memory error.

For a complete list of **features** with **examples**, have a look at the [link](https://gianlucam76.github.io/k8s-cleaner/getting_started/features/dryrun/dryrun).

## Benefits

💪 **Resource Removal**: Efficiently remove stale resources from your cluster, reclaiming unused resources and improving resource utilisation.

💪 **Resource Updates**: Update outdated resources to ensure they align with the latest configurations and maintain consistent functionality.

💪 **Reduced Resource Bloat**: Minimize resource bloat and maintain a clean and organized cluster, improving overall performance and stability.

By combining the **flexibility** of **scheduling**, the **accuracy** of **label filtering**, the **power** of **Lua-based criteria**, and the ability to **remove** or **update** stale resources, the k8s-cleaner empowers users to effectively manage Kubernetes environments and optimise resource usage.

## How to work with us

- 👉 For feature requests and bugs, file an [issue](https://github.com/gianlucam76/k8s-cleaner/issues).
- 👉 To get updates [⭐️ star](https://github.com/gianlucam76/k8s-cleaner/stargazers) this repository.
- 👉 Working examples can be found in the [examples](https://github.com/gianlucam76/k8s-cleaner/tree/main/examples-unused-resources) section.

[![Star History Chart](https://api.star-history.com/svg?repos=gianlucam76/k8s-cleaner&type=Date)](https://www.star-history.com/#gianlucam76/k8s-cleaner&Date)

## Getting Started Guide

- ✅  [Install](https://gianlucam76.github.io/k8s-cleaner/getting_started/install/install)
- 📖  [Complete Documentation](https://gianlucam76.github.io/k8s-cleaner/)
- 🖥️  [Web Dashboard](https://gianlucam76.github.io/k8s-cleaner/getting_started/install/install#web-dashboard)

## Install on Multiple Clusters with Sveltos

If you manage a fleet of Kubernetes clusters, [Sveltos](https://github.com/projectsveltos) simplifies the deployment and management of k8s-cleaner across your entire infrastructure. Instead of manually deploying k8s-cleaner to each cluster, Sveltos offers a centralized platform to:

- **Automate Deployment**: Easily deploy k8s-cleaner to multiple clusters with a single configuration.
- **Manage Configurations**: Centrally manage k8s-cleaner configurations and apply them consistently across all clusters.
- **Ensure Consistency**: Maintain consistent k8s-cleaner configurations and versions across your fleet.

Detailed information can be found [here](https://gianlucam76.github.io/k8s-cleaner/getting_started/install/install_on_multiple_cluster).

## Validate Cleaner Configuration

To verify the correctness of the __Cleaner__ configuration, follow the comprehensive instructions provided in the documentation: [ResourceSelector and Transform](https://github.com/gianlucam76/k8s-cleaner/blob/main/internal/controller/executor/validate_transform/README.md) and [aggregatedSelection](https://github.com/gianlucam76/k8s-cleaner/blob/main/internal/controller/executor/validate_aggregatedselection/README.md).

In essence, the Cleaner YAML file alongside the YAML files representing matching and non-matching resources need to get provided, and then by executing the simple ```make test``` command the results will appear. This will validate whether your configuration correctly identifies and manages the desired resources.

## Contribute

We encourage everyone to contribute to the example directory by adding new Cleaner configurations 💡. This will help the community benefit from different expertise and build a stronger knowledge base of the Cleaner use cases.

To add an example, simply create a new file in the example directory with a descriptive name and put your Cleaner configuration within the file. Once you've added your example, feel free to submit a pull request to share it with the community.

🤝 Together we can expand the range of Cleaner applications and make it an even more valuable tool for managing Kubernetes resources efficiently.

## Code of Conduct

This project adheres to the [CNCF Code of Conduct](https://github.com/cncf/foundation/blob/master/code-of-conduct.md)

By participating, you are expected to honor this code.

## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<table>
  <tbody>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://projectsveltos.github.io/sveltos/"><img src="https://avatars.githubusercontent.com/u/52940363?v=4?s=100" width="100px;" alt="Gianluca Mardente"/><br /><sub><b>Gianluca Mardente</b></sub></a><br /><a href="https://github.com/gianlucam76/k8s-cleaner/commits?author=gianlucam76" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://keybase.io/oliverbaehler"><img src="https://avatars.githubusercontent.com/u/26610571?v=4?s=100" width="100px;" alt="Oliver Bähler"/><br /><sub><b>Oliver Bähler</b></sub></a><br /><a href="https://github.com/gianlucam76/k8s-cleaner/commits?author=oliverbaehler" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/egrosdou01"><img src="https://avatars.githubusercontent.com/u/147995681?v=4?s=100" width="100px;" alt="Eleni Grosdouli"/><br /><sub><b>Eleni Grosdouli</b></sub></a><br /><a href="https://github.com/gianlucam76/k8s-cleaner/commits?author=egrosdou01" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/colinjlacy"><img src="https://avatars.githubusercontent.com/u/4993605?v=4?s=100" width="100px;" alt="Colin J Lacy"/><br /><sub><b>Colin J Lacy</b></sub></a><br /><a href="https://github.com/gianlucam76/k8s-cleaner/commits?author=colinjlacy" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/aminmr"><img src="https://avatars.githubusercontent.com/u/61911987?v=4?s=100" width="100px;" alt="Amin Mohammadian"/><br /><sub><b>Amin Mohammadian</b></sub></a><br /><a href="https://github.com/gianlucam76/k8s-cleaner/commits?author=aminmr" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/vtmocanu"><img src="https://avatars.githubusercontent.com/u/1106868?v=4?s=100" width="100px;" alt="Vlad Mocanu"/><br /><sub><b>Vlad Mocanu</b></sub></a><br /><a href="#ideas-vtmocanu" title="Ideas, Planning, & Feedback">🤔</a> <a href="#blog-vtmocanu" title="Blogposts">📝</a> <a href="https://github.com/gianlucam76/k8s-cleaner/commits?author=vtmocanu" title="Code">💻</a></td>
    </tr>
  </tbody>
</table>

<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->

<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->


