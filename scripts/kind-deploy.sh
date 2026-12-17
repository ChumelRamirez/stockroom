#!/usr/bin/env bash
# Builds the three images, loads them into a kind cluster and installs the Helm chart.
# Usage: ./scripts/kind-deploy.sh [cluster-name]   (default: dev)
set -euo pipefail
CLUSTER="${1:-dev}"
cd "$(dirname "$0")/.."

for svc in inventory:inventory-service orders:orders-service web:web; do
  name="${svc%%:*}"; dir="${svc##*:}"
  echo "==> building local/stockroom-$name:dev"
  docker build -t "local/stockroom-$name:dev" "$dir"
  # kind nodes run their own containerd and can't see your Docker images,
  # so copy each image into the cluster.
  kind load docker-image "local/stockroom-$name:dev" --name "$CLUSTER"
done

helm upgrade --install stockroom deploy/helm/stockroom \
  -f deploy/helm/stockroom/values-kind.yaml \
  --kube-context "kind-$CLUSTER" --wait --timeout 5m

# pullPolicy is Never and the tag is always "dev", so force new pods to pick up rebuilt images.
kubectl --context "kind-$CLUSTER" rollout restart deployment -l app.kubernetes.io/instance=stockroom
echo
echo "Done. Run: kubectl port-forward svc/stockroom-web 8080:80   then open http://localhost:8080"
