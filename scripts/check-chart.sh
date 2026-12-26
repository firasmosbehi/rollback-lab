set -e
helm lint deploy
helm template app deploy
test -f platform/prometheus.yaml
test -f platform/application.yaml
