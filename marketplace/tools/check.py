#!/usr/bin/env python3
"""Checks of the Assnetes catalog that `cozypkg validate` does not make.

    check.py              every check, then every check on a broken copy
    check.py --only-tree  the checks alone

Each check comes with the mistakes it has to notice: a copy of the catalog is
broken in one place, and the check must fail on it. Needs helm and PyYAML.
"""
import json
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

import yaml

HERE = pathlib.Path(__file__).resolve().parent
MARKETPLACE = HERE.parent
APPS = "repos/assnetes/packages/apps"
RD = "repos/assnetes/packages/system/assnetes-rd"
SOURCE = "repos/assnetes/packages/sources/assnetes.yaml"
INDEX = "index/assnetes.yaml"
INDEX_FIELDS = {"name", "ociRef", "version", "description", "homepage", "maintainer", "tags", "signing"}
SITES = ("assnetes-handbook", "assnetes-lab")
# What an application can't be ordered without.
REQUIRED = {"assnetes": ("--set", "cluster=example"), "assnetes-workbench": ("--set", "cluster=example")}
CLUSTER = "repos/assnetes/packages/system/assnetes-cluster"
CNPG = ("--api-versions", "postgresql.cnpg.io/v1/Cluster")
OPERATORS = {"obrabotchik": "assnetes-obrabotki", "obrabotchik-1c": "1c-predpriyatie", "obrabotchik-bitrix": "1c-bitrix"}


class Wrong(Exception):
    """What a check found."""


def need(condition: object, message: str) -> None:
    if not condition:
        raise Wrong(message)


def load(path: pathlib.Path):
    return yaml.safe_load(path.read_text(encoding="utf-8"))


def render(root: pathlib.Path, app: str, *args: str, name: str = "demo") -> list[dict]:
    """The objects of an application; Wrong when helm refuses."""
    done = subprocess.run(
        ["helm", "template", name, str(root / APPS / app), "--namespace", "tenant-demo", *REQUIRED.get(app, ()), *args],
        capture_output=True, text=True, check=False)
    need(done.returncode == 0, f"{app}: {done.stderr.strip()}")
    return [d for d in yaml.safe_load_all(done.stdout) if d]


def refused(root: pathlib.Path, app: str, *args: str, name: str = "demo") -> bool:
    try:
        render(root, app, *args, name=name)
    except Wrong:
        return True
    return False


def artifacts(root: pathlib.Path) -> dict[str, dict]:
    """Components by the artifact name Cozystack will give them."""
    source = load(root / SOURCE)
    variants = source["spec"]["variants"]
    need(len(variants) == 1, "the PackageSource must have one variant")
    base = f"{source['metadata']['name']}-{variants[0]['name']}".replace(".", "-")
    return {f"{base}-{c['name']}": c for c in variants[0]["components"]}


def components(root):
    """The PackageSource names every chart, and only charts that exist."""
    packages = root / "repos/assnetes/packages"
    listed = {c["path"] for c in artifacts(root).values()}
    there = {str(p.parent.relative_to(packages)) for p in packages.glob("*/*/Chart.yaml")}
    need(listed == there, f"PackageSource and charts differ: {sorted(listed ^ there)}")
    for name, component in artifacts(root).items():
        need(("install" in component) == component["path"].endswith("-rd"), f"{name}: only the catalog entries are installed")


def definitions(root):
    """The catalog entries are generated and refer to artifacts that exist."""
    done = subprocess.run([sys.executable, str(HERE / "gen-appdefs.py"), "--check", str(root / RD)],
                          capture_output=True, text=True, check=False)
    need(done.returncode == 0, done.stderr.strip())
    names = artifacts(root)
    entries = [load(p) for p in (root / RD / "cozyrds").glob("*.yaml")]
    for entry in entries:
        chart = entry["spec"]["release"]["chartRef"]["name"]
        need(chart in names, f"{entry['metadata']['name']}: there is no artifact {chart}")
        need(names[chart]["name"] == entry["metadata"]["name"], f"{entry['metadata']['name']} refers to {chart}")
        need(entry["metadata"]["name"].startswith("assnetes"), "definitions are cluster-wide and need the project's name")
    apps = {p.name for p in (root / APPS).iterdir()}
    need({e["metadata"]["name"] for e in entries} == apps, "not every application has a catalog entry")


def visible(root):
    """What the dashboard is told to show has the names the charts give."""
    for app in SITES:
        spec = load(root / RD / "cozyrds" / f"{app}.yaml")["spec"]
        name = spec["release"]["prefix"] + "demo"
        rendered = {(o["kind"], o["metadata"]["name"]) for o in render(root, app, "--set", "host=x.example", name=name)}
        for field, kind in (("services", "Service"), ("ingresses", "Ingress")):
            wanted = [n.replace("{{ .name }}", "demo") for s in spec[field]["include"] for n in s["resourceNames"]]
            need(wanted, f"{app}: the entry shows no {field}")
            for n in wanted:
                need((kind, n) in rendered, f"{app}: the entry shows {kind} {n}, which the chart does not make")


def releases(root):
    """The releases of the applications refer to artifacts and pass values their charts accept."""
    names = artifacts(root)
    made = {app: render(root, app, "--set", "demo=true") for app in ("assnetes", "assnetes-workbench")}
    for app, objects in made.items():
        need(len(objects) == 3, f"{app} orders {len(objects)} parts")
        for release in objects:
            need(release["kind"] == "HelmRelease", f"{app} made a {release['kind']}")
            chart = release["spec"]["chartRef"]["name"]
            need(chart in names, f"{release['metadata']['name']}: there is no artifact {chart}")
            path = root / "repos/assnetes/packages" / names[chart]["path"]
            unknown = set(release["spec"].get("values") or {}) - set(load(path / "values.yaml"))
            need(not unknown, f"{path.name} has no values {sorted(unknown)}")
    for release in made["assnetes"]:
        need(release["spec"]["kubeConfig"]["secretRef"]["name"] == "kubernetes-example-admin-kubeconfig", "a release goes to another cluster")
    waits = {d["name"] for r in made["assnetes"] for d in r["spec"].get("dependsOn", [])}
    need(waits == {"demo-flux", "demo-postgres"}, f"the operators wait for {sorted(waits)}")
    for app, args in (("assnetes", "cluster="), ("assnetes", "demo=true,enterprise=false"), ("assnetes", "office=false,enterprise=false"),
                      ("assnetes-workbench", "cluster="), ("assnetes-workbench", "operators=false,handbook=false,lab=false")):
        need(refused(root, app, "--set", args), f"{app} accepted {args}")
    render(root, "assnetes-workbench", "--set", "cluster=,operators=false")


def cluster_chart(root: pathlib.Path, *args: str) -> list[dict]:
    done = subprocess.run(["helm", "template", "assnetes", str(root / CLUSTER), "--namespace", "assnetes-system", "--kube-version", "1.34.0", *args],
                          capture_output=True, text=True, check=False)
    need(done.returncode == 0, done.stderr.strip())
    return [d for d in yaml.safe_load_all(done.stdout) if d]


def operators(root):
    """The chart runs the operators the recipes run, restricted, and its kinds and demo are the generated ones."""
    objects = cluster_chart(root, *CNPG, "--set", "enterprise=true,bitrix=true,demo=true")
    repository = MARKETPLACE.parent
    for name, recipe in OPERATORS.items():
        deployment = next(o for o in objects if o["kind"] == "Deployment" and o["metadata"]["name"] == name)
        ours = deployment["spec"]["template"]["spec"]["containers"][0]["args"]
        manifests = yaml.safe_load_all((repository / f"recipes/{recipe}/manifests/obrabotchik.yaml").read_text(encoding="utf-8"))
        theirs = next(o for o in manifests if o["kind"] == "Deployment")["spec"]["template"]["spec"]["containers"][0]["args"]
        need({a for a in ours if a.startswith("/")} == {a for a in theirs if a.startswith("/")}, f"{name} runs other operators than recipes/{recipe}")
        kinds = (repository / f"recipes/{recipe}/manifests/vidy.yaml").read_text(encoding="utf-8")
        need((root / CLUSTER / f"crds/{recipe}.yaml").read_text(encoding="utf-8") == kinds, f"crds/{recipe}.yaml is not the recipe's; run make gen")
    for o in objects:
        pod = o.get("spec", {}).get("template", {}).get("spec") if o["kind"] in ("Deployment", "Job") else None
        if not pod:
            continue
        name = f"{o['kind']} {o['metadata']['name']}"
        need(pod.get("securityContext", {}).get("runAsNonRoot"), f"{name} may run as root")
        need(pod["securityContext"].get("seccompProfile") == {"type": "RuntimeDefault"}, f"{name} has no seccomp profile")
        for c in pod["containers"]:
            context = c.get("securityContext", {})
            need(context.get("allowPrivilegeEscalation") is False and context["capabilities"] == {"drop": ["ALL"]}, f"{name} is not restricted")
            need(not re.search(r":(main|latest)$|^[^:]+$", c["image"]), f"{name}: the image {c['image']} is not a release")
    need("-IMAGE" not in json.dumps(objects), "an image of the demo was not filled in")
    for args in (("--set", "enterprise=true"), (*CNPG, "--set", "demo=true"), ("--set", "office=false")):
        try:
            cluster_chart(root, *args)
        except Wrong:
            continue
        raise Wrong(f"the cluster chart accepted {args}")


def install(root):
    """INSTALL.md names the versions that are released, and the charts have the catalog's."""
    text = (root / "../INSTALL.md").resolve().read_text(encoding="utf-8")
    version = load(root / INDEX)["version"]
    release = load(root / CLUSTER / "Chart.yaml")["appVersion"]
    want = {
        r"assnetes/catalog:(\S+)": {version},
        r"--version (\S+)": {version.lstrip("v")},
        r"assnetes/releases/download/([^/\s]+)/": {f"v{release}"},
        r"refs/tags/(\S+?)\.tar\.gz": {f"v{release}"},
        r"assnetes-(\d+\.\d+\.\d+)/examples": {release},
    }
    for pattern, versions in want.items():
        found = set(re.findall(pattern, text))
        need(found == versions, f"INSTALL.md has {sorted(found)} where {sorted(versions)} is released ({pattern})")
    for image in ("operators", "standIn", "postgres"):
        need(load(root / CLUSTER / "values.yaml")["images"][image].endswith(release), f"the image {image} is not of {release}")
    published = re.search(r"^for chart in (.+); do$", (root / "tools/push-charts.sh").read_text(encoding="utf-8"), re.M)
    charts = [root / "repos/assnetes/packages" / path for path in published.group(1).split()]
    for chart in (root / "repos/assnetes/packages").glob("*/*/Chart.yaml"):
        found = load(chart)["version"]
        need(found == version.lstrip("v"), f"the chart {chart.parent.name} is {found}, the catalog is {version}")
    for name in re.findall(r"assnetes/charts/(\S+)", text):
        need(name in {c.name for c in charts}, f"INSTALL.md installs {name}, which is not published")


def waiting(root):
    """An application that makes HelmReleases does not wait for them."""
    for path in (root / APPS).iterdir():
        if any(o["kind"] == "HelmRelease" for o in render(root, path.name)):
            entry = load(root / RD / "cozyrds" / f"{path.name}.yaml")
            need(entry["spec"]["release"].get("waitStrategy") == "legacy",
                 f"{path.name} waits for the releases it makes, and a few orders at once stop helm-controller")


def defaults(schema: dict):
    """The default values a schema describes."""
    if schema.get("type") == "object" and "properties" in schema and "default" not in schema:
        return {k: defaults(v) for k, v in schema["properties"].items()}
    return schema.get("default")


def schemas(root):
    """Schemas and values.yaml describe the same values, and the root stays open."""
    for chart in sorted((root / APPS).iterdir()):
        schema = json.loads((chart / "values.schema.json").read_text(encoding="utf-8"))
        need("additionalProperties" not in schema, f"{chart.name}: Cozystack adds keys at the root, which must stay open")
        need(defaults(schema) == load(chart / "values.yaml"), f"{chart.name}: values.yaml and the defaults of its schema differ")
        documented = set(re.findall(r"## @param \{[^}]*\} \[?(\w+)", (chart / "values.yaml").read_text(encoding="utf-8")))
        need(documented == set(schema["properties"]), f"{chart.name}: undocumented values {sorted(documented ^ set(schema['properties']))}")
        render(root, chart.name, "--set-json", '_cluster={"a":1}', "--set-json", '_namespace={"b":2}')


def index(root):
    """The index entry has the eight fields and the version of the charts' image."""
    entry = load(root / INDEX)
    need(set(entry) == INDEX_FIELDS, f"fields {sorted(set(entry) ^ INDEX_FIELDS)}")
    need(re.fullmatch(r"v\d+\.\d+\.\d+", entry["version"]), f"version {entry['version']}")
    for app in SITES:
        image = load(root / APPS / app / "values.yaml")["image"]
        need(image.endswith(":" + entry["version"]), f"{app} uses {image}, the entry is {entry['version']}")


def sites(root):
    """The handbook and the labs share their templates."""
    def templates(app):
        return {p.name: p.read_text(encoding="utf-8") for p in (root / APPS / app / "templates").iterdir()}
    need(templates(SITES[0]) == templates(SITES[1]), "the templates of the handbook and the lab differ")


def replace(path: str, old: str, new: str):
    """A mistake: one piece of a file is changed."""
    def mutate(root: pathlib.Path) -> None:
        file = root / path
        text = file.read_text(encoding="utf-8")
        if old not in text:
            sys.exit(f"the mistake can't be made: {path} has no {old!r}")
        file.write_text(text.replace(old, new, 1), encoding="utf-8")
    return mutate


RELEASES = f"{APPS}/assnetes/templates/releases.yaml"
CHECKS = {
    components: [
        replace(SOURCE, "path: apps/assnetes-lab", "path: apps/lab"),
        replace(SOURCE, "        - name: assnetes-lab\n          path: apps/assnetes-lab\n", ""),
    ],
    definitions: [
        replace(f"{RD}/appdefs.yaml", "packageSource: assnetes.apps", "packageSource: assnetes.app"),
        replace(f"{APPS}/assnetes/values.schema.json", '"maximum": 5', '"maximum": 4'),
        replace(f"{RD}/cozyrds/assnetes-lab.yaml", "kind: AssnetesLab", "kind: Lab"),
    ],
    visible: [
        replace(f"{APPS}/assnetes-lab/templates/service.yaml", "name: {{ .Release.Name }}", "name: lab"),
    ],
    releases: [
        replace(f"{APPS}/assnetes/values.yaml", "artifactPrefix: assnetes-apps-default", "artifactPrefix: assnetes-default"),
        replace(f"{APPS}/assnetes-workbench/templates/releases.yaml", '"component" "assnetes-lab"', '"component" "lab"'),
        replace(RELEASES, '"part" "flux"', '"part" "fluxcd"'),
        replace(RELEASES, '$needs = append $needs "postgres"', "$needs = $needs"),
        replace(f"{CLUSTER}/values.yaml", "bitrix: false", "bitriks: false"),
    ],
    operators: [
        replace(f"{CLUSTER}/templates/operators.yaml", ' "glavnaya-kniga"', ""),
        replace(f"{CLUSTER}/templates/_helpers.tpl", "runAsNonRoot: true", "runAsNonRoot: false"),
        replace(f"{CLUSTER}/values.yaml", "obrabotchik:0.3.0", "obrabotchik:main"),
        replace(f"{CLUSTER}/templates/demo.yaml", '"POSTGRES-IMAGE"', '"POSTGRES"'),
        replace(f"{CLUSTER}/crds/1c-bitrix.yaml", "kind: ", "kind:  "),
        replace(f"{CLUSTER}/templates/operators.yaml", "postgresql.cnpg.io/v1/Cluster", "v1/Pod"),
    ],
    waiting: [
        replace(f"{RD}/cozyrds/assnetes-workbench.yaml", "    waitStrategy: legacy\n", ""),
        replace(f"{RD}/cozyrds/assnetes.yaml", "    waitStrategy: legacy\n", ""),
    ],
    schemas: [
        replace(f"{APPS}/assnetes-lab/values.schema.json", '"type": "object",', '"type": "object", "additionalProperties": false,'),
        replace(f"{APPS}/assnetes/values.yaml", "replicas: 2", "replicas: 3"),
        replace(f"{APPS}/assnetes-handbook/values.yaml", "## @param {int} replicas", "## {int} replicas"),
    ],
    index: [
        replace(INDEX, "homepage:", "home:"),
        replace(INDEX, "version: v", "version: v1"),
    ],
    install: [
        replace("../INSTALL.md", "assnetes/catalog:v", "assnetes/catalog:v9"),
        replace("../INSTALL.md", "assnetes/releases/download/v", "assnetes/releases/download/v9"),
        replace(f"{APPS}/assnetes-lab/Chart.yaml", "version: 0", "version: 9"),
        replace(f"{CLUSTER}/values.yaml", "zaglushka:0.3.0", "zaglushka:0.2.0"),
    ],
    sites: [
        replace(f"{APPS}/assnetes-lab/templates/nginx.yaml", "worker_processes 1", "worker_processes auto"),
    ],
}


def noticed(check, mutate) -> str:
    """What the check says about a broken copy; empty when it says nothing."""
    with tempfile.TemporaryDirectory() as tmp:
        root = pathlib.Path(tmp) / "marketplace"
        shutil.copytree(MARKETPLACE, root, ignore=shutil.ignore_patterns("node_modules", "labs", "site"))
        shutil.copy(MARKETPLACE.parent / "INSTALL.md", tmp)
        mutate(root)
        try:
            check(root)
        except Wrong as e:
            return str(e)
    return ""


def main() -> None:
    failed = 0
    for check, mistakes in CHECKS.items():
        try:
            check(MARKETPLACE)
            print(f"ok    {check.__doc__}")
        except Wrong as e:
            failed += 1
            print(f"FAIL  {check.__doc__}\n      {e}")
            continue
        for i, mutate in enumerate(mistakes if "--only-tree" not in sys.argv else (), 1):
            message = noticed(check, mutate)
            failed += not message
            print(f"      mistake {i}: " + (message.splitlines()[0][:150] if message else "NOT NOTICED"))
    if failed:
        sys.exit(f"{failed} problems")


if __name__ == "__main__":
    main()
