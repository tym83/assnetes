#!/usr/bin/env bash
# Writes the generated files of the assnetes-cluster chart: the kinds of the
# operators, from recipes/ (hack/gen-recipes.sh makes those from the
# descriptions of the operators), and the demo, from demo.bsl.
#
#   gen-cluster.sh [chart directory]
set -euo pipefail

tools="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "${tools}/../.." && pwd)"
chart="${1:-${tools}/../repos/assnetes/packages/system/assnetes-cluster}"

mkdir -p "${chart}/crds" "${chart}/files"
for package in assnetes-obrabotki 1c-predpriyatie 1c-bitrix; do
  cp "${root}/recipes/${package}/manifests/vidy.yaml" "${chart}/crds/${package}.yaml"
done
# The images are placeholders that the chart fills in from its values.
(cd "${root}" && go run ./cmd/1sctl провести --пробно --вывод api --параметр Образ=STAND-IN-IMAGE --параметр ОбразСУБД=POSTGRES-IMAGE --файл "${tools}/demo.bsl") >"${chart}/files/demo.yaml"
