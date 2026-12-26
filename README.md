# rollback-lab

A Git tag sets the version, Argo CD deploys it, Argo Rollouts shifts traffic gradually, and a release that is "ready" but returns errors is aborted.

```mermaid
flowchart LR
  tag[git tag vX.Y.Z] --> ci[GitHub Actions]
  ci --> img[GHCR image]
  ci --> br[deploy branch] --> argocd[Argo CD] --> canary[Rollout 20% / 60% / 100%]
  canary --> prom[Prometheus error ratio]
  prom -->|above 5%| abort[abort, keep old version]
```

## Try it locally (no GitHub needed)

Needs Docker, kind, kubectl and Helm.

```bash
make cluster
make local TAG=0.1.0             # first install, no analysis
make local TAG=0.2.0             # good release: promotes in about 3 minutes
make local TAG=0.3.0 FAULT=0.5   # once 0.2.0 is Healthy: aborts
make verify-rollback
```

## GitOps path (from your fork, Actions enabled)

1. Push a tag `v0.1.0`, then make the GHCR package public once.
2. `make up`, then `make app REPO=https://github.com/<you>/rollback-lab`.
3. Release by tagging `vX.Y.Z` on main. To break one, set `faultRate: 0.5` in `deploy/values.yaml`, commit and tag. Set it back afterwards.

## The limit

An abort restores traffic, not Git. The `deploy` branch still names the bad version and Argo CD shows Degraded until you `git revert` there.
