{{- /* One release in the tenant's cluster. Arguments: root, part, namespace, needs, values. */ -}}
{{- define "assnetes.release" -}}
{{- $target := printf "kubernetes-%s" .root.Values.cluster -}}
---
apiVersion: helm.toolkit.fluxcd.io/v2
kind: HelmRelease
metadata:
  name: {{ .root.Release.Name }}-{{ .part }}
  labels:
    app.kubernetes.io/name: assnetes
    app.kubernetes.io/instance: {{ .root.Release.Name }}
    app.kubernetes.io/version: {{ .root.Chart.AppVersion | quote }}
    app.kubernetes.io/managed-by: {{ .root.Release.Service }}
    # The controllers for the releases of tenants take it, as for Cozystack's own.
    sharding.fluxcd.io/key: tenants
    {{- /* A Kubernetes application that is being deleted suspends and deletes
         the releases with this label first, so this one does not wait for an
         API server that is gone. */}}
    cozystack.io/target-cluster-name: {{ $target }}
spec:
  interval: 5m
  timeout: 10m
  {{- with .needs }}
  dependsOn:
    {{- range . }}
    - name: {{ $.root.Release.Name }}-{{ . }}
    {{- end }}
  {{- end }}
  # The operators have fixed names in the cluster, so a cluster takes one Assnetes.
  releaseName: {{ if eq .part "cluster" }}assnetes{{ else }}assnetes-{{ .part }}{{ end }}
  targetNamespace: {{ .namespace }}
  storageNamespace: {{ .namespace }}
  kubeConfig:
    secretRef:
      name: {{ $target }}-admin-kubeconfig
      key: super-admin.svc
  chartRef:
    kind: ExternalArtifact
    name: {{ printf "%s-assnetes-%s" .root.Values.artifactPrefix .part | quote }}
    namespace: {{ .root.Values.artifactNamespace | quote }}
  install:
    createNamespace: true
    crds: CreateReplace
    remediation:
      retries: -1
  upgrade:
    crds: CreateReplace
    remediation:
      retries: -1
  values: {{- toYaml .values | nindent 4 }}
{{ end }}
