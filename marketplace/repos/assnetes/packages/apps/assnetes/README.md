# Assnetes

This application installs the operators of Assnetes into a Kubernetes cluster you already have in the tenant. The operators are written in the 1C language and are run by one program, `obrabotchik`. The application does not touch the control plane of the cluster.

Order it with the name of the cluster as the dashboard shows it:

```yaml
apiVersion: apps.cozystack.io/v1alpha1
kind: Assnetes
metadata:
  name: demo
  namespace: tenant-example
spec:
  cluster: my-cluster
  demo: true
```

The names in the cluster are fixed, so a cluster takes one Assnetes. The application reads the Secret `kubernetes-<cluster>-admin-kubeconfig` that Cozystack makes for its Kubernetes application.

## What goes into the cluster

| Setting | Namespace | What it installs |
|---|---|---|
| `office` | `assnetes-system` | Six general operators: [BukhOps](../../../../../../docs/bukhops.md) ledgers, the production calendar, currency rates, the closing date, deletion marks, and reconciliation acts |
| `flux` | `flux-system` | Two controllers of Flux 2.10.2, which apply the statements of ledgers |
| `enterprise` | `assnetes-system` | The operator of 1C:Enterprise: server clusters, infobases, publications, backups |
| `postgres` | `cnpg-system` | CloudNativePG 1.31.0, which runs the databases of 1C server clusters |
| `bitrix` | `assnetes-system` | The operator of 1C-Bitrix sites |
| `demo` | `demo-buhgalteriya` | A 1C server cluster with an infobase of 1C:Accounting and its web page, on the stand-in of the platform |

Everything except `bitrix` and `demo` is on by default.

The operators are administrators of the cluster they run in, because a module in the 1C language may work with any kind. Order Assnetes for a cluster of your own, and don't give tenants of that cluster the right to change the Deployments in `assnetes-system`.

## 1C itself

1C:Enterprise may not be redistributed, so neither this catalog nor its images contain it. The demo runs a stand-in that answers as the 1C server does: you can open the page, but not keep accounts in it. To run the real platform, make a `Поставка` that names your own distribution, as [the example](../../../../../../examples/buhgalteriya-1c.bsl) does for the stand-in. The PostgreSQL for 1C is built for amd64 only, so the demo needs amd64 nodes.

## If the cluster has Flux or CloudNativePG

Set `flux: false` or `postgres: false`: two installations of either would work on the same objects. A ledger needs Flux 2.7 or later, with the feature gate `ExternalArtifact` of kustomize-controller turned on, as [BukhOps](../../../../../../docs/bukhops.md#requirements) describes. Without CloudNativePG the operator of 1C:Enterprise does not install, and the release says so.

## The production calendar

The operator of the calendar does nothing until the cluster has a `ПроизводственныйКалендарь`. From then on it refuses the changes people make on days off, in every namespace except `kube-system` and `assnetes-system`. Cozystack updates the addons of the cluster with the administrator's kubeconfig, and counts as a person here. Before you make a calendar, read [what gets past it](../../../../../../INSTALL.md#when-it-does-not-work).

## Removing it

Delete the ledgers first, by deleting their namespaces: Flux has to be there to clean up after them. Then remove the application. The demo goes with it, together with its database. The custom resource definitions stay in the cluster, and so do the objects you made of them and the namespaces.
