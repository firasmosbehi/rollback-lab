# Passes when the latest release was aborted and the previous version holds every replica.
set -eu
ctx=$1
r() { kubectl --context "$ctx" get rollout app -o jsonpath="{$1}"; }

i=0
until [ "$(r .status.abort)" = true ]; do
  i=$((i + 5))
  [ $i -le 300 ] || { echo "FAIL: not aborted after 5 minutes (phase $(r .status.phase))"; exit 1; }
  sleep 5
done

stable=$(r .status.stableRS)
want=$(r .spec.replicas)
[ "$stable" != "$(r .status.currentPodHash)" ] || { echo "FAIL: stable is the new version"; exit 1; }
kubectl --context "$ctx" wait --for=jsonpath='{.status.readyReplicas}'="$want" "rs/app-$stable" --timeout=120s >/dev/null
echo "PASS: release aborted; previous version $stable has $want/$want pods"
