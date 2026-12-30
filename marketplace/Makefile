# The Assnetes catalog for Cozystack. See README.md.
COZYPKG ?= cozypkg

.PHONY: check validate gen site lab-test

check:            ## the catalog's own checks, mistakes included
	python3 tools/check.py
	python3 tools/check-injection.py --values '{"cluster":"c"}' repos/*/packages/apps/*/
	shellcheck --severity=warning tools/*.sh labs/*.sh labs/tests/*.sh

validate:         ## Cozystack's validator, on the tree that is published
	$(COZYPKG) validate "$$(tools/stage.sh "$$(mktemp -d)")"

gen:              ## catalog entries, and the manifests of the cluster chart
	tools/gen-cluster.sh
	python3 tools/gen-appdefs.py repos/assnetes/packages/system/assnetes-rd

site:             ## handbook and labs, in _output/site
	labs/build.sh all

lab-test: site    ## every lab solved, and solved wrongly, in a browser
	labs/tests/run.sh
