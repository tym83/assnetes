#!/usr/bin/env bash
# Makes the tree that is published and installed: a copy of the repository
# with the charts of CloudNativePG and Flux in it.
#
#   stage.sh <directory>
#
# SITE_IMAGE is the image of the handbook and the labs. A release passes it
# with its digest; without it the image in the charts stays.
set -euo pipefail

out="${1:?say where the copy goes}"
tools="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tree="${out}/assnetes"

case "${SITE_IMAGE:-:}" in
  *:*) ;;
  *) echo "SITE_IMAGE is ${SITE_IMAGE}, without a version or a digest" >&2; exit 1 ;;
esac
[ ! -e "${tree}" ] || { echo "${tree} exists already" >&2; exit 1; }
mkdir -p "${out}"
cp -RL "${tools}/../repos/assnetes" "${tree}"
python3 "${tools}/vendor.py" "${tree}/packages"
if [ -n "${SITE_IMAGE:-}" ]; then
  python3 - "${tree}" "${SITE_IMAGE}" <<'PY'
import pathlib
import re
import sys

root, image = pathlib.Path(sys.argv[1]), sys.argv[2]
for app in ("assnetes-handbook", "assnetes-lab"):
    chart = root / "packages/apps" / app
    for name, pattern in (("values.yaml", r"(?m)^(image: ).*$"), ("values.schema.json", r'("default": ")ghcr\.io/[^"]*')):
        text, n = re.subn(pattern, lambda m: m.group(1) + image, (chart / name).read_text(encoding="utf-8"))
        if n != 1:
            sys.exit(f"{chart / name}: found {n} images, expected one")
        (chart / name).write_text(text, encoding="utf-8")
PY
  # The catalog entries carry the schemas.
  python3 "${tools}/gen-appdefs.py" "${tree}/packages/system/assnetes-rd" >/dev/null
fi
echo "${tree}"
