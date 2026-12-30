#!/usr/bin/env bash
# Installs the catalog's applications before anything is published, the way
# Cozystack would, and checks that they work.
#
#   sandbox-e2e.sh stand       makes an empty cluster a stand for the rest: a
#                              helm-controller, and the cluster's own
#                              kubeconfig as that of a tenant's cluster. Only
#                              for a cluster of your own, such as kind
#   sandbox-e2e.sh artifacts   the charts, as ExternalArtifacts of the namespace
#   sandbox-e2e.sh app         Assnetes with its 1C demo, by way of HelmReleases
#   sandbox-e2e.sh bukhops     a ledger, from the first operation to a reversal
#   sandbox-e2e.sh site        handbook and labs, from _output/site
#   sandbox-e2e.sh workbench   the workbench: ordered and removed on a stand,
#                              where the site's image has to be loaded
#   sandbox-e2e.sh remove      everything this script installed
#
# Environment:
#   NAMESPACE   namespace the applications are ordered in (required)
#   CONTEXT     kubeconfig context (required)
#   CTL         the 1sctl program, for bukhops (default: 1sctl)
#   SITE_CPU    a lower CPU limit for the pods of site
set -euo pipefail

tools="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "${tools}/../.." && pwd)"
: "${NAMESPACE:?set NAMESPACE}" "${CONTEXT:?set CONTEXT}"
CTL="${CTL:-1sctl}"
CLUSTER=example
ours=app.kubernetes.io/part-of=assnetes-catalog
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

k() { kubectl --context "${CONTEXT}" -n "${NAMESPACE}" "$@"; }
h() { helm --kube-context "${CONTEXT}" -n "${NAMESPACE}" "$@"; }
ctl() { "${CTL}" --контекст "${CONTEXT}" "$@"; }
say() { printf '\n==> %s\n' "$*"; }
die() { echo "FAIL $*" >&2; exit 1; }
packages() {
  [ -d "${work}/stage" ] || "${tools}/stage.sh" "${work}/stage" >/dev/null
  echo "${work}/stage/assnetes/packages"
}

# wait_for runs a command until it succeeds.
wait_for() { # seconds command...
  local deadline=$((SECONDS + $1))
  shift
  until "$@" >/dev/null 2>&1; do
    [ "${SECONDS}" -lt "${deadline}" ] || { echo "gave up waiting: $*" >&2; return 1; }
    sleep 3
  done
}

stand() {
  say "helm-controller, and a tenant ${NAMESPACE} with a cluster ${CLUSTER}"
  flux --context "${CONTEXT}" install --namespace stand-flux --components source-controller,helm-controller --network-policy=false >/dev/null
  kubectl --context "${CONTEXT}" -n stand-flux patch deployment helm-controller --type=json \
    -p '[{"op": "add", "path": "/spec/template/spec/containers/0/args/-", "value": "--feature-gates=ExternalArtifact=true"}]'
  kubectl --context "${CONTEXT}" -n stand-flux rollout status deployment/helm-controller --timeout=3m
  kubectl --context "${CONTEXT}" create namespace "${NAMESPACE}" --dry-run=client -o yaml | kubectl --context "${CONTEXT}" apply -f -
  kubectl config view --context "${CONTEXT}" --minify --raw --flatten |
    sed 's|server: .*|server: https://kubernetes.default.svc|' >"${work}/kubeconfig"
  k create secret generic "kubernetes-${CLUSTER}-admin-kubeconfig" --from-file="super-admin.svc=${work}/kubeconfig" --dry-run=client -o yaml | k apply -f -
}

artifacts() {
  local chart name digest image
  say "charts as artifacts"
  mkdir -p "${work}/tgz"
  for chart in "$(packages)"/{apps,system}/*; do
    name="$(basename "${chart}")"
    helm package "${chart}" -d "${work}/pack" >/dev/null
    mv "${work}"/pack/*.tgz "${work}/tgz/${name}.tgz"
  done
  k create configmap assnetes-artifacts --from-file="${work}/tgz" --dry-run=client -o yaml | k apply --server-side --force-conflicts -f -
  image="$(sed -n 's/^FROM \([^ ]*\)$/\1/p' "${root}/marketplace/site/Containerfile")"
  k delete pod assnetes-artifacts --ignore-not-found --now >/dev/null
  k apply -f - <<YAML
apiVersion: v1
kind: Pod
metadata:
  name: assnetes-artifacts
  labels: { app: assnetes-artifacts }
spec:
  automountServiceAccountToken: false
  securityContext: { runAsNonRoot: true, runAsUser: 101, seccompProfile: { type: RuntimeDefault } }
  containers:
    - name: web
      image: ${image}
      resources: { requests: { cpu: 5m, memory: 16Mi }, limits: { cpu: 50m, memory: 32Mi } }
      securityContext: { allowPrivilegeEscalation: false, capabilities: { drop: [ALL] } }
      volumeMounts: [{ name: files, mountPath: /usr/share/nginx/html, readOnly: true }]
  volumes: [{ name: files, configMap: { name: assnetes-artifacts } }]
---
apiVersion: v1
kind: Service
metadata: { name: assnetes-artifacts }
spec:
  selector: { app: assnetes-artifacts }
  ports: [{ port: 80, targetPort: 8080 }]
YAML
  k wait --for=condition=Ready pod/assnetes-artifacts --timeout=2m
  for chart in "${work}"/tgz/*.tgz; do
    name="$(basename "${chart}" .tgz)"
    digest="sha256:$(sha256sum "${chart}" | cut -d' ' -f1)"
    k apply -f - <<YAML
apiVersion: source.toolkit.fluxcd.io/v1
kind: ExternalArtifact
metadata: { name: assnetes-apps-default-${name}, labels: { app.kubernetes.io/part-of: assnetes-catalog } }
spec: {}
YAML
    k patch externalartifact "assnetes-apps-default-${name}" --subresource=status --type=merge -p "{\"status\": {
      \"artifact\": {\"url\": \"http://assnetes-artifacts.${NAMESPACE}.svc/${name}.tgz\", \"path\": \"${name}.tgz\",
        \"revision\": \"sandbox@${digest}\", \"digest\": \"${digest}\", \"size\": $(wc -c <"${chart}"), \"lastUpdateTime\": \"$(date -u +%FT%TZ)\"},
      \"conditions\": [{\"type\": \"Ready\", \"status\": \"True\", \"reason\": \"Sandbox\", \"message\": \"sandbox-e2e.sh\", \"lastTransitionTime\": \"$(date -u +%FT%TZ)\"}]}}" >/dev/null
  done
  k label --overwrite configmap/assnetes-artifacts pod/assnetes-artifacts service/assnetes-artifacts "${ours}" >/dev/null
}

published() { k get --raw /api/v1/namespaces/demo-buhgalteriya/services/buhgalteriya:8080/proxy/buh/ | grep -q "Бухгалтерия предприятия"; }

# works <release>: Assnetes is ready and its demo answers.
works() {
  local started="${SECONDS}"
  wait_for 60 k get helmrelease "$1-cluster"
  k wait --for=condition=Ready helmrelease -l "app.kubernetes.io/instance=$1" --timeout=8m
  echo "releases ready after $((SECONDS - started)) s"
  wait_for 480 published || die "1C:Accounting does not answer"
  echo "1C:Accounting answers after $((SECONDS - started)) s"
}

# gone <release>: no release is left, nor the demo.
gone() {
  wait_for 480 sh -c "! kubectl --context '${CONTEXT}' -n '${NAMESPACE}' get helmrelease -o name | grep '/$1-'" || die "releases of $1 are left"
  wait_for 240 sh -c "! kubectl --context '${CONTEXT}' get namespace demo-buhgalteriya" || die "the demo is left"
  [ -z "$(k get validatingwebhookconfiguration -o name | grep obrabotchik || true)" ] || die "the webhooks are left"
}

app() {
  say "assnetes-demo"
  h upgrade --install assnetes-demo "$(packages)/apps/assnetes" --set "cluster=${CLUSTER},artifactNamespace=${NAMESPACE},demo=true" | grep STATUS
  works assnetes-demo
  k get helmrelease
}

reconciled() { ctl учёт сверка --подразделение Бухгалтерия | grep -q "Расхождений нет"; }

bukhops() {
  local books="${root}/examples/bukhops"
  say "a ledger, and an operation with two signatures"
  ctl провести --файл "${books}/kniga.bsl"
  ctl --от-имени lenochka провести --файл "${books}/bp-000001.bsl"
  if ctl --от-имени lenochka учёт утвердить БП-000001 --подразделение Бухгалтерия; then die "the author signed twice"; fi
  ctl --от-имени tamara.petrovna учёт утвердить БП-000001 --подразделение Бухгалтерия
  wait_for 120 kubectl --context "${CONTEXT}" -n romashka rollout status deployment/vitrina --timeout=5s || die "the operation did not reach the cluster"
  say "a change past the ledger comes back"
  kubectl --context "${CONTEXT}" -n romashka scale deployment/vitrina --replicas=5
  wait_for 180 sh -c "[ \"\$(kubectl --context '${CONTEXT}' -n romashka get deployment vitrina -o jsonpath='{.spec.replicas}')\" = 2 ]" || die "the change stayed"
  wait_for 120 reconciled || die "the cluster and the ledger differ"
  ctl учёт сверка --подразделение Бухгалтерия
  say "the ledger goes before Flux does"
  kubectl --context "${CONTEXT}" delete namespace romashka buhgalteriya --timeout=3m
}

site() {
  local app part parts=0
  say "the site as ConfigMaps, in place of the image a release would bring"
  cp -r "${root}/_output/site" "${work}/site"
  # nginx serves the compressed module alone; the image has both.
  find "${work}/site" -name '*.wasm' -exec gzip -9 {} +
  tar -C "${work}/site" -czf "${work}/site.tar.gz" .
  mkdir "${work}/parts"
  split -b 700K -d "${work}/site.tar.gz" "${work}/parts/"
  for part in "${work}"/parts/*; do
    # Not apply: its annotation would hold the part a second time.
    k create configmap "assnetes-site-$(basename "${part}")" --from-file="part=${part}" --dry-run=client -o yaml |
      k label --local -f - "${ours}" -o yaml | k replace --force -f - >/dev/null
    parts=$((parts + 1))
  done
  for app in handbook lab; do
    say "assnetes-${app}"
    SITE_PARTS="${parts}" h upgrade --install "assnetes-${app}-demo" "$(packages)/apps/assnetes-${app}" \
      --post-renderer "${tools}/site-from-configmaps.py" --wait --timeout 5m | grep STATUS
    k get deployment,service "assnetes-${app}-demo"
  done
}

workbench() {
  say "the workbench"
  h upgrade --install assnetes-workbench-demo "$(packages)/apps/assnetes-workbench" --set "cluster=${CLUSTER},artifactNamespace=${NAMESPACE}" | grep STATUS
  works assnetes-workbench-demo-app
  k wait --for=condition=Ready helmrelease -l app.kubernetes.io/instance=assnetes-workbench-demo --timeout=5m
  k get helmrelease
  say "the workbench is removed"
  h uninstall assnetes-workbench-demo --wait
  gone assnetes-workbench-demo
}

remove() {
  local release started="${SECONDS}"
  for release in assnetes-demo assnetes-handbook-demo assnetes-lab-demo; do
    h uninstall "${release}" --ignore-not-found --wait --timeout 10m
  done
  if k get helmrelease >/dev/null 2>&1; then gone assnetes-demo; fi
  k delete configmap,pod,service -l "${ours}" --ignore-not-found
  if k get externalartifact >/dev/null 2>&1; then k delete externalartifact -l "${ours}"; fi
  echo "removed in $((SECONDS - started)) s"
}

[ $# -gt 0 ] || { sed -n '2,22s/^# \{0,1\}//p' "$0" >&2; exit 2; }
for step in "$@"; do
  case "${step}" in
    stand | artifacts | app | bukhops | site | workbench | remove) "${step}" ;;
    *) echo "there is no step ${step}" >&2; exit 2 ;;
  esac
done
