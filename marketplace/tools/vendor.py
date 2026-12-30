#!/usr/bin/env python3
"""Puts the charts of other projects into a staged catalog.

    vendor.py <packages directory of the staged tree>

CloudNativePG goes into system/assnetes-postgres as a subchart. Of Flux's
install.yaml, source-controller and kustomize-controller go into
system/assnetes-flux, with the ExternalArtifact feature gate on, because
BukhOps publishes its statements as that kind. Both are downloaded from the
releases of their projects and checked against the sums below; the downloads
are kept in _output/vendor.
"""
import hashlib
import io
import pathlib
import sys
import tarfile
import urllib.request

import yaml

CNPG = ("https://github.com/cloudnative-pg/charts/releases/download/cloudnative-pg-v0.30.0/cloudnative-pg-0.30.0.tgz",
        "993da831f6ef8dd38b8d22da88a4c21fc4d5a520c02a1ceee4cde4f593e77c3c")
FLUX = ("https://github.com/fluxcd/flux2/releases/download/v2.10.2/install.yaml",
        "428a968ef6b2bcb3c2b9b99ec03add8cf2384374c2df3fedb2e8c32e3c8fc374")
CACHE = pathlib.Path(__file__).resolve().parents[2] / "_output/vendor"
CONTROLLERS = ("source-controller", "kustomize-controller")


def fetch(url: str, digest: str) -> bytes:
    file = CACHE / digest
    data = file.read_bytes() if file.exists() else urllib.request.urlopen(url, timeout=60).read()
    if hashlib.sha256(data).hexdigest() != digest:
        sys.exit(f"{url} is not the file this catalog was made with")
    if not file.exists():
        CACHE.mkdir(parents=True, exist_ok=True)
        file.write_bytes(data)
    return data


def postgres(chart: pathlib.Path) -> None:
    (chart / "charts").mkdir()
    with tarfile.open(fileobj=io.BytesIO(fetch(*CNPG))) as archive:
        archive.extractall(chart / "charts", filter="data")


def flux(chart: pathlib.Path) -> None:
    crds, rest = [], []
    for o in yaml.safe_load_all(fetch(*FLUX)):
        if not o or o["kind"] == "Namespace" or o["metadata"]["name"] == "allow-webhooks":
            continue
        if o["metadata"].get("labels", {}).get("app.kubernetes.io/component", CONTROLLERS[0]) not in CONTROLLERS:
            continue
        if o["kind"] == "Deployment":
            # There is no notification-controller to send events to.
            args = o["spec"]["template"]["spec"]["containers"][0]["args"]
            args[:] = [a for a in args if not a.startswith("--events-addr")]
            if o["metadata"]["name"] == "kustomize-controller":
                args.append("--feature-gates=ExternalArtifact=true")
        (crds if o["kind"] == "CustomResourceDefinition" else rest).append(o)
    names = {o["metadata"]["name"] for o in rest if o["kind"] == "Deployment"}
    if names != set(CONTROLLERS) or not any(o["spec"]["names"]["kind"] == "ExternalArtifact" for o in crds):
        sys.exit("the manifests of Flux are not what they were")
    (chart / "crds").mkdir()
    (chart / "crds/flux.yaml").write_text(yaml.safe_dump_all(crds, sort_keys=False, width=10**6), encoding="utf-8")
    (chart / "files").mkdir()
    (chart / "files/controllers.yaml").write_text(yaml.safe_dump_all(rest, sort_keys=False, width=10**6), encoding="utf-8")


def main() -> None:
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    system = pathlib.Path(sys.argv[1]) / "system"
    postgres(system / "assnetes-postgres")
    flux(system / "assnetes-flux")


if __name__ == "__main__":
    main()
