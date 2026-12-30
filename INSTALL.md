# Installing Assnetes

[What Assnetes is](README.md)

## What you will get

| Application | What it gives you | Cozystack | Any Kubernetes | Your own computer |
|---|---|---|---|---|
| Assnetes | Operators written in the 1C language, in a cluster you already have: BukhOps ledgers, the production calendar, currency rates, 1C:Enterprise and 1C-Bitrix | yes, in a cluster made by Cozystack's Kubernetes application | yes, as the charts `assnetes-cluster`, `assnetes-flux`, and `assnetes-postgres` | with kind |
| Assnetes Handbook | This documentation as a site | yes | yes | with kind |
| Assnetes Lab | Five exercises with the project's own code, in the browser | yes | yes | with kind |
| Assnetes Workbench | The operators with a running 1C demo, the handbook, and the labs, ordered as one | yes | no: it needs the catalog of Cozystack; install the parts | no |
| `1сctl` | The command line, which posts manifests in the 1C language and keeps ledgers | on your computer | on your computer | Linux, macOS, Windows |

Assnetes contains no software of 1C Company. The 1C demo runs a stand-in that answers as the 1C server does. You bring the real platform and its licence yourself.

## In Cozystack

### What you need

- Cozystack 1.7.1 or later, the first release whose `cozypkg` checks the signature of a repository.
- For connecting it, administrator access to the Cozystack cluster, and the command `flux`, which `cozypkg` calls. The [Flux documentation](https://fluxcd.io/flux/installation/#install-the-flux-cli) says how to install it. For ordering, the kubeconfig of a tenant or the role `super-admin` in it. The role `admin` covers only the applications that come with Cozystack.
- In the same tenant, a cluster made by Cozystack's Kubernetes application. The operators are its administrators, so take a cluster of your own.
- In that cluster, about half a CPU and 1 GiB of memory for the operators, Flux, and CloudNativePG. The 1C demo asks for another 0.5 CPU and 1.5 GiB, and for four volumes of the default StorageClass.

### Get cozypkg

Linux, amd64 (for arm64 replace `amd64` in all names):

```bash
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-linux-amd64.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
sha256sum --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-linux-amd64.tar.gz cozypkg
sudo install cozypkg /usr/local/bin/
```

macOS, Apple silicon (for Intel replace `arm64` with `amd64`):

```bash
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-darwin-arm64.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
shasum -a 256 --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-darwin-arm64.tar.gz cozypkg
sudo install cozypkg /usr/local/bin/
```

### Administrator: connect the repository

`tap` registers the repository, and the `Package` puts its applications into the catalog:

```bash
cozypkg tap oci://ghcr.io/tym83/assnetes/catalog:v0.1.1
kubectl apply -f - <<EOF
apiVersion: cozystack.io/v1alpha1
kind: Package
metadata:
  name: assnetes.apps
spec:
  variant: default
EOF
```

In place of the manifest you can run `cozypkg add assnetes.apps`. It asks which variant to take:

```
PackageSource: assnetes.apps
Available variants:
  1. default
Select variant [1]:
```

There is one, so press Enter. `cozypkg` 1.8.1 may also ask about packages of Cozystack itself, such as `cozystack.keycloak`. They have nothing to do with Assnetes; with the manifest the question does not come up.

The applications are there when this lists four:

```bash
kubectl get applicationdefinitions | grep assnetes
```

The API server of Cozystack then restarts to learn the new kinds, which takes up to three minutes. Until it is done, an order can fail with `no matches for kind`. Wait for it:

```bash
until kubectl api-resources --api-group=apps.cozystack.io 2>/dev/null | grep assnetes; do sleep 5; done
kubectl -n cozy-system rollout status deployment/cozystack-api
```

### Tenant: order the operators

In the dashboard, open **Kubernetes Distributions** in the catalog, choose **Assnetes**, give it a name, and write the name of your Kubernetes cluster into `cluster`. Turn on `demo` to see 1C:Accounting on the stand-in.

The same as a manifest, for a tenant called `example` with a cluster called `my-cluster`:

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

It makes three releases, for Flux, CloudNativePG, and the operators. They are ready within a few minutes:

```bash
kubectl -n tenant-example wait helmrelease -l app.kubernetes.io/instance=assnetes-demo --for=condition=Ready --timeout=10m
```

The kubeconfig of your cluster is in the dashboard, on the page of the cluster. With it, wait for the demo and open it:

```bash
kubectl -n demo-buhgalteriya wait infobases.xn--80ajopdiccfkc.xn--90a0bg buhgalteriya --for=jsonpath='{.status.Фаза}'=Работает --timeout=10m
kubectl -n demo-buhgalteriya rollout status deployment/buhgalteriya --timeout=5m
kubectl -n demo-buhgalteriya port-forward service/buhgalteriya 8080:8080
```

1C:Accounting is then at http://127.0.0.1:8080/buh/. Go on with [a ledger](#keep-a-cluster-by-a-ledger).

The [settings](marketplace/repos/assnetes/packages/apps/assnetes/README.md) say what to turn off if the cluster already has Flux or CloudNativePG.

### Tenant: order the handbook and the labs

```yaml
apiVersion: apps.cozystack.io/v1alpha1
kind: AssnetesLab
metadata:
  name: demo
  namespace: tenant-example
spec:
  host: labs.example.org
```

`AssnetesHandbook` has the same settings. Without a `host`, open the labs through a port:

```bash
kubectl -n tenant-example port-forward service/assnetes-lab-demo 8080:80
```

Forwarding a port, here and below, takes the rights of a platform administrator: the roles of a tenant do not include it.

They are then at http://127.0.0.1:8080/lab/. `AssnetesWorkbench` orders the operators with the demo, the handbook, and the labs at once, and takes the name of the cluster in `cluster`.

### Update and remove

To update, the administrator runs `cozypkg tap` with the new version. Orders are updated by themselves.

Before you remove the operators, delete the namespaces of your ledgers, because Flux has to be there to clean up after them. Delete a production calendar as well, or on a holiday it refuses the removal. Then remove the order in the dashboard, or with

```bash
kubectl -n tenant-example delete assnetes.apps.cozystack.io demo
```

This removes the operators, their webhooks, Flux, CloudNativePG, and the demo with its database. The custom resource definitions stay in your cluster, and so do the objects you made of them and the empty namespaces. The administrator takes the applications out of the catalog with

```bash
cozypkg del assnetes.apps
cozypkg untap assnetes.apps
```

Remove the orders first: afterwards nothing manages them any more.

## On any Kubernetes

You need Kubernetes 1.30 or later, Helm 3.8 or later, and administrator rights in the cluster.

### The general operators

```bash
helm install assnetes-flux oci://ghcr.io/tym83/assnetes/charts/assnetes-flux --version 0.1.1 \
  --namespace flux-system --create-namespace --wait --timeout 5m
helm install assnetes oci://ghcr.io/tym83/assnetes/charts/assnetes-cluster --version 0.1.1 \
  --namespace assnetes-system --create-namespace --wait --timeout 5m
```

Leave out the first command if the cluster has Flux 2.7 or later, and turn on [the feature gate](docs/bukhops.md#requirements) that ledgers need.

### Keep a cluster by a ledger

Get `1sctl` as [described below](#on-your-own-computer), and the example:

```bash
curl -fsSL https://github.com/tym83/assnetes/archive/refs/tags/v0.3.0.tar.gz | tar -xz assnetes-0.3.0/examples
cd assnetes-0.3.0/examples/bukhops
```

Open the ledger, post an operation as the bookkeeper, and approve it as the chief accountant. The operation says that the shop window has two replicas:

```bash
1sctl провести --файл kniga.bsl
1sctl --от-имени lenochka провести --файл bp-000001.bsl
1sctl --от-имени tamara.petrovna учёт утвердить БП-000001 --подразделение Бухгалтерия
```

Within a minute the deployment is there:

```bash
kubectl -n romashka wait deployment vitrina --for=create --timeout=3m
kubectl -n romashka rollout status deployment/vitrina --timeout=3m
```

Change it behind the back of the ledger. The ledger reports the difference, and Flux puts the two replicas back:

```bash
kubectl -n romashka scale deployment vitrina --replicas=5
kubectl -n romashka wait deployment vitrina --for=jsonpath='{.spec.replicas}'=2 --timeout=3m
1sctl учёт сверка --подразделение Бухгалтерия
```

The report is from the ledger's last check. Right after a change it can still show the difference; ask again in a minute.

[BukhOps](docs/bukhops.md) describes the rest: reversals, closed periods, and the balance sheet. To remove the example, delete its namespaces, while Flux is still installed:

```bash
kubectl delete namespace romashka buhgalteriya
```

### 1C:Accounting on the stand-in

The operator of 1C:Enterprise needs CloudNativePG, and the demo needs amd64 nodes and a default StorageClass:

```bash
helm install assnetes-postgres oci://ghcr.io/tym83/assnetes/charts/assnetes-postgres --version 0.1.1 \
  --namespace cnpg-system --create-namespace --wait --timeout 5m
helm upgrade --install assnetes oci://ghcr.io/tym83/assnetes/charts/assnetes-cluster --version 0.1.1 \
  --namespace assnetes-system --create-namespace --set enterprise=true --set demo=true --wait --timeout 5m
kubectl -n demo-buhgalteriya wait infobases.xn--80ajopdiccfkc.xn--90a0bg buhgalteriya --for=jsonpath='{.status.Фаза}'=Работает --timeout=10m
kubectl -n demo-buhgalteriya wait deployment buhgalteriya --for=create --timeout=2m
kubectl -n demo-buhgalteriya rollout status deployment/buhgalteriya --timeout=5m
kubectl -n demo-buhgalteriya port-forward service/buhgalteriya 8080:8080
```

1C:Accounting is then at http://127.0.0.1:8080/buh/.

### The handbook and the labs

```bash
helm install assnetes-handbook oci://ghcr.io/tym83/assnetes/charts/assnetes-handbook --version 0.1.1 \
  --namespace assnetes-docs --create-namespace --wait
helm install assnetes-lab oci://ghcr.io/tym83/assnetes/charts/assnetes-lab --version 0.1.1 \
  --namespace assnetes-docs --wait
kubectl -n assnetes-docs port-forward service/assnetes-lab 8080:80
```

The labs are then at http://127.0.0.1:8080/lab/. The handbook opens the same way from `service/assnetes-handbook`, at `/handbook/`.

### Remove

The operators go before what they need:

```bash
helm uninstall assnetes --namespace assnetes-system --wait
helm uninstall assnetes-postgres --namespace cnpg-system --wait
helm uninstall assnetes-flux --namespace flux-system --wait
helm uninstall assnetes-handbook assnetes-lab --namespace assnetes-docs --wait
```

The custom resource definitions and the namespaces stay.

## On your own computer

With [kind](https://kind.sigs.k8s.io) the commands above work as they are:

```bash
kind create cluster --name assnetes --image kindest/node:v1.34.11
```

`1сctl` is released as `1sctl`, in Latin letters. Linux, amd64 (for arm64 replace `amd64` in all names):

```bash
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/1sctl-linux-amd64
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
sudo install 1sctl-linux-amd64 /usr/local/bin/1sctl
```

macOS, Apple silicon (for Intel replace `arm64` with `amd64`):

```bash
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/1sctl-darwin-arm64
curl -fsSLO https://github.com/tym83/assnetes/releases/download/v0.3.0/SHA256SUMS
shasum -a 256 --check --ignore-missing SHA256SUMS
sudo install 1sctl-darwin-arm64 /usr/local/bin/1sctl
```

The release also has `1sctl-windows-amd64.exe`. `1sctl` uses the current context of your kubeconfig, as `kubectl` does.

## When it does not work

**The installation stops with "the operator of 1C:Enterprise needs CloudNativePG".** The cluster has no CloudNativePG, and without it the operator could not start. Install `assnetes-postgres` first, as in [1C:Accounting on the stand-in](#1caccounting-on-the-stand-in), or leave out `enterprise=true`. In Cozystack, leave `postgres` turned on.

**An approved operation does not reach the cluster.** Ask the ledger:

```bash
1sctl учёт сверка --подразделение Бухгалтерия
```

If it answers "Flux не установлен", the cluster has no Flux 2.7 or later. Install `assnetes-flux`; in Cozystack, turn `flux` on.

**Everything is refused with "Изменения запрещены производственным календарём".** Somebody made a production calendar, and today it allows no changes: it is a weekend, a holiday, lunchtime, or the last days before the New Year or May holidays. Helm and Cozystack are refused as well: an update of the order waits, and so does its removal. To make one change, write a memo with the reason on the namespace or on the object:

```bash
kubectl annotate namespace my-namespace 'xn--80ajopdiccfkc.xn--90a0bg/sluzhebnaya-zapiska=the client is waiting'
```

To lift the freeze, delete the calendar, which is always allowed. Cozystack then tries again by itself within a few minutes:

```bash
kubectl delete productioncalendars.xn--80ajopdiccfkc.xn--90a0bg --all
```

**A ledger or an operation cannot be deleted.** The ledger refuses, as accounting law wants. A mistake is corrected with a reversal, `1sctl учёт сторно`. A ledger you only tried out goes together with its namespace.

**The namespace of a ledger stays in `Terminating`.** Flux was removed first, and its `Kustomization` waits for it. Install `assnetes-flux` again, or remove the finalizer by hand. For the example:

```bash
kubectl -n buhgalteriya patch kustomizations.kustomize.toolkit.fluxcd.io osnovnaya --type=merge -p '{"metadata":{"finalizers":null}}'
```

What the ledger ran, here the namespace `romashka`, then has to be deleted by hand too.

**`kubectl get publications` shows nothing, although 1C is published.** CloudNativePG has a kind of the same name, and `kubectl` takes that one. Give the full name:

```bash
kubectl get publications.xn--80ajopdiccfkc.xn--90a0bg -A
```
