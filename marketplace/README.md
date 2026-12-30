# The Cozystack catalog of Assnetes

Cozystack is a platform for building clouds, and its tenants order applications from a catalog. This directory adds Assnetes to it. To install, read [INSTALL.md](../INSTALL.md); this page is for working on the catalog.

## What an order makes

Assnetes adds operators to a Kubernetes cluster and has no control plane of its own. The application therefore installs them into a cluster that Cozystack's Kubernetes application has made in the tenant, by way of HelmReleases with that cluster's kubeconfig. The operators run modules in the 1C language, which may work with any kind, so they are administrators of their cluster. That is acceptable in a tenant's own cluster and out of the question in the management cluster.

Cozystack 1.8.1 offers neither Flux nor CloudNativePG as an addon of a tenant's cluster, so the application brings both and can leave out either.

| Path | What |
|---|---|
| `repos/assnetes/packages/sources/assnetes.yaml` | The list of what is published |
| `repos/assnetes/packages/apps` | What a tenant orders: `assnetes`, `assnetes-handbook`, `assnetes-lab`, `assnetes-workbench` |
| `repos/assnetes/packages/system/assnetes-cluster` | The operators, their kinds, and the 1C demo. `crds/` and `files/demo.yaml` are generated |
| `repos/assnetes/packages/system/assnetes-flux`, `assnetes-postgres` | Two controllers of Flux and CloudNativePG, downloaded by `tools/vendor.py` with their checksums when the catalog is staged |
| `repos/assnetes/packages/system/assnetes-rd` | The application definitions, generated |
| `labs/` | The browser labs. `kontora/` compiles the project's own packages to WebAssembly |
| `site/` | Makes the handbook from the documents of this repository, and the image with both |
| `index/assnetes.yaml` | The entry for the community index |
| `tools/` | The commands below |

`make gen` writes the application definitions, the kinds, and the manifests of the demo, which come from `tools/demo.bsl`. `make check` renders the charts, compares what is written in two places, and breaks each of the checked rules on purpose to see the check fail. It needs Helm, PyYAML, and ShellCheck. `make validate` runs `cozypkg validate`; `tools/cozypkg.sh <directory>` downloads `cozypkg`. `make lab-test` builds the site into `_output/site` and solves every lab in a browser, wrongly first.

`tools/sandbox-e2e.sh` installs the charts before anything is published. On an empty kind cluster, `sandbox-e2e.sh stand artifacts app bukhops remove` goes the way of an order in Cozystack, from the HelmReleases to a running demo, and removes it again.

## Release

1. Set the version in `index/assnetes.yaml`, in the charts, in the site image that two of them name, and in `INSTALL.md`; `make check` compares them.
2. Merge, and push the tag: `git tag catalog-v0.1.0 && git push origin catalog-v0.1.0`.
3. Run `gh workflow run publish.yml --ref main -f version=v0.1.0`. It builds the image for amd64 and arm64, publishes it, the catalog, and the charts, and signs each of them.
4. After the first release, make the new packages public: `site`, `catalog`, and the five under `charts/`.

GitHub Pages hold two things: the signed price list of packages, which `release.yaml` writes, and the handbook with the labs. A deployment replaces the whole site, so each of `release.yaml` and `pages.yml` deploys both.
