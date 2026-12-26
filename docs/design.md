# Design

## Goal

Show automated versioning, canary delivery and automatic rollback in a form anyone can run on a laptop.

- A Git tag `vX.Y.Z` is the only place a version is chosen.
- Argo CD deploys what Git says; Argo Rollouts shifts to it gradually.
- A release that is "ready" but returns errors is aborted without anyone acting.

Out of scope: cloud hosting, several environments, service mesh or ingress, real business logic.

## Approaches considered

| Approach | Trade-off |
|---|---|
| Helm rollback plus smoke test | Smallest, but no gradual traffic shift |
| Argo Rollouts with Prometheus analysis | Metric driven, but CI pushes to the cluster |
| **Rollouts plus Argo CD (chosen)** | Closest to GitOps practice, with the most parts |

## Choices

| Part | Choice | Why |
|---|---|---|
| App | Go, standard library only; `FAULT_RATE` makes `/` fail | No dependencies to maintain |
| Health check | Stays green when faulty | The interesting failure is one Kubernetes cannot see |
| Release | CI publishes the chart to a `deploy` branch | Nothing reaches the cluster before a tag |
| Traffic split | Weight by pod count, 5 replicas | No mesh or ingress needed |
| Analysis | Canary pods only, error ratio at most 5% | Stable pods would hide the errors |
| No traffic | Counts as failure | Silence is not proof of health |
| Load | One new connection per request | Keep-alive would pin traffic to old pods |

## Limit

An abort restores traffic, not Git. The `deploy` branch still names the bad version, and Argo CD shows Degraded until that commit is reverted. Reverting stays a manual step.

The first install has no previous version, so no analysis runs on it.
