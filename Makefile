.PHONY: up cluster argocd app local verify-rollback down

CLUSTER ?= rollback-lab
TAG ?= 0.1.0
FAULT ?= 0
K = kubectl --context kind-$(CLUSTER)

# Pinned: these manifests get cluster-admin.
ROLLOUTS_VERSION = v1.11.0
ROLLOUTS_SHA256 = 8ba1b15e22b4d1a38b12893af295fa803a925ac456aac8dda97f7149fdddcffc
# argo-cd v3.6.7
ARGOCD_COMMIT = 803c55c4f03d8800ec228b9c24dd302c23df2ec1

up: cluster argocd

cluster:
	# kind switches the current kubectl context, so put the old one back.
	kind get clusters | grep -qx $(CLUSTER) || { prev=$$(kubectl config current-context 2>/dev/null); \
	  kind create cluster --name $(CLUSTER) && { [ -z "$$prev" ] || kubectl config use-context "$$prev"; }; }
	$(K) create namespace argo-rollouts --dry-run=client -o yaml | $(K) apply -f -
	# Private directory, so nothing can swap the file between the check and the apply.
	dir=$$(mktemp -d) && \
	  curl -fsSL -o $$dir/install.yaml https://github.com/argoproj/argo-rollouts/releases/download/$(ROLLOUTS_VERSION)/install.yaml && \
	  echo "$(ROLLOUTS_SHA256)  $$dir/install.yaml" | shasum -a 256 -c - && \
	  $(K) apply -n argo-rollouts --server-side -f $$dir/install.yaml && \
	  rm -r $$dir
	$(K) apply -f platform/prometheus.yaml
	$(K) -n argo-rollouts rollout status deploy/argo-rollouts --timeout=180s
	$(K) -n monitoring rollout status deploy/prometheus --timeout=180s

argocd:
	$(K) create namespace argocd --dry-run=client -o yaml | $(K) apply -f -
	$(K) apply -n argocd --server-side -f https://raw.githubusercontent.com/argoproj/argo-cd/$(ARGOCD_COMMIT)/manifests/install.yaml
	$(K) -n argocd patch configmap argocd-cm --type merge -p '{"data":{"timeout.reconciliation":"30s"}}'
	$(K) -n argocd rollout restart statefulset/argocd-application-controller
	$(K) -n argocd rollout status statefulset/argocd-application-controller --timeout=300s

# GitOps path: make app REPO=https://github.com/<you>/rollback-lab
app:
	test -n "$(REPO)"
	sed 's|REPO_URL|$(REPO)|' platform/application.yaml | $(K) apply -f -

# Canary without GitHub or Argo CD: make local TAG=0.2.0 FAULT=0.5
local:
	docker build -t rollback-lab:$(TAG) --build-arg VERSION=$(TAG) app
	kind load docker-image rollback-lab:$(TAG) --name $(CLUSTER)
	helm upgrade --install app deploy --kube-context kind-$(CLUSTER) \
	  --set image.repository=rollback-lab --set-string image.tag=$(TAG) --set faultRate=$(FAULT)

verify-rollback:
	sh scripts/verify-rollback.sh kind-$(CLUSTER)

down:
	kind delete cluster --name $(CLUSTER)
