default: testacc

DD_VERSION ?= 3.4.304
export DD_VERSION

# Host port of the local DefectDojo instance.
DD_PORT ?= 8080
export DD_PORT

# go.mod pins golang.org/x/tools, so goimports and modernize do not change between runs.
X_TOOLS_VERSION = $(shell go list -m -f '{{.Version}}' golang.org/x/tools)

# Run acceptance tests
.PHONY: testacc
testacc:
	TF_ACC=1 go test ./... -v $(TESTARGS) -timeout 120m -parallel=4

# Run unit tests only. TF_ACC is deliberately unset: TestMain short-circuits
# without it, so this needs no DefectDojo instance and finishes in seconds.
.PHONY: test-unit
test-unit:
	go test ./... -race -cover $(TESTARGS)

.PHONY: generate-docs
generate-docs:
	go generate ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: fmtcheck
fmtcheck:
	@files=$$(gofmt -l $$(go list -f '{{.Dir}}' ./... | grep -v '/internal/ddclient')); \
	if [ -n "$$files" ]; then \
		echo "The following files are not gofmt'd:"; echo "$$files"; \
		echo "Run 'gofmt -w' on them."; exit 1; \
	fi

# Apply modern Go idiom fixes (excludes the generated internal/ddclient package)
.PHONY: modernize modernize-check
modernize:
	go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@$(X_TOOLS_VERSION) -fix -test $$(go list ./... | grep -v '/internal/ddclient')

# Report modernization opportunities without changing files
modernize-check:
	go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@$(X_TOOLS_VERSION) -test $$(go list ./... | grep -v '/internal/ddclient')

# Start local DefectDojo for acceptance tests
.PHONY: dd-up dd-wait dd-down dd-logs

dd-up:
	docker compose up -d
	@$(MAKE) dd-wait

dd-wait:
	@echo "Waiting for DefectDojo API to be ready..."
	@for i in $$(seq 1 60); do \
		if curl -s -o /dev/null -w "%{http_code}" http://localhost:$(DD_PORT)/api/v2/ 2>/dev/null | grep -qE "200|401|403"; then \
			echo "DefectDojo is ready at http://localhost:$(DD_PORT)"; \
			echo "Username: admin / Password: testpassword"; \
			exit 0; \
		fi; \
		echo "  Attempt $$i/60 - waiting 10s..."; \
		sleep 10; \
	done; \
	echo "DefectDojo failed to start"; \
	docker compose logs uwsgi nginx; \
	exit 1

dd-down:
	docker compose down -v

dd-logs:
	docker compose logs -f uwsgi

# Run acceptance tests against local Docker instance
.PHONY: testacc-local
testacc-local:
	DEFECTDOJO_BASEURL=http://localhost:$(DD_PORT) \
	DEFECTDOJO_USERNAME=admin \
	DEFECTDOJO_PASSWORD=testpassword \
	TF_ACC=1 go test ./internal/provider/ -v $(TESTARGS) -timeout 120m -parallel=4

# Fetch OpenAPI spec from running DefectDojo instance
.PHONY: dd-spec
dd-spec:
	@echo "Fetching OpenAPI spec from DefectDojo $(DD_VERSION)..."
	@mkdir -p openapi-specs/$(DD_VERSION)
	@TOKEN=$$(curl -sf -X POST http://localhost:$(DD_PORT)/api/v2/api-token-auth/ \
		-H 'Content-Type: application/json' \
		-d '{"username":"admin","password":"testpassword"}' | \
		python3 -c "import sys,json; print(json.load(sys.stdin)['token'])") && \
	curl -sf http://localhost:$(DD_PORT)/api/v2/oa3/schema/?format=json \
		-H "Authorization: Token $$TOKEN" \
		-o openapi-specs/$(DD_VERSION)/defect_dojo.json && \
	echo "Saved to openapi-specs/$(DD_VERSION)/defect_dojo.json"

# Regenerate internal/ddclient/client.gen.go from openapi-specs/$(DD_VERSION)/defect_dojo.json.
#
# Procedure (see internal/ddclient/generate.go for details):
#   1. Copy the versioned spec to the repo root as defect_dojo.json (gitignored).
#   2. In that copy, remove the bare null from each enum that oapi-codegen
#      writes without quotes (non-string and date/date-time schemas).
#      oapi-codegen v2.8.1 and later rejects that null. String enums keep it as
#      the quoted value "<nil>", which is valid Go.
#      Also set x-omitempty on each nullable property that is optional or
#      read-only. Without it, oapi-codegen v2.9.0 and later writes an unset
#      field as an explicit null.
#      DefectDojo treats an explicit null as a request to clear the value.
#   3. Run the go.mod-pinned oapi-codegen (never a global binary) with
#      -generate types,client,skip-fmt. The raw output does not compile until
#      step 4 removes the constants of time types.
#   4. Remove const blocks and Valid() methods for enum types aliased to
#      time.Time / openapi_types.Date (Go cannot have constants of those types).
#   5. goimports -w, with the golang.org/x/tools version from go.mod.
#   6. Write the DefectDojo version and the spec checksum to internal/ddclient/SPEC.
# All steps are idempotent.

DDCLIENT_GEN := internal/ddclient/client.gen.go
# Records the DefectDojo version and the checksum of the spec behind the committed client.
DDCLIENT_SPEC := internal/ddclient/SPEC
OAPI_CODEGEN_VERSION = $(shell go list -m -f '{{.Version}}' github.com/oapi-codegen/oapi-codegen/v2)

# Python program for step 2. It edits the spec copy in place.
define DDCLIENT_SPEC_PY
import json, sys
def walk(node):
    if isinstance(node, dict):
        enum = node.get("enum")
        if isinstance(enum, list) and None in enum and (node.get("type") != "string" or node.get("format") in ("date", "date-time")):
            node["enum"] = [v for v in enum if v is not None]
        props = node.get("properties")
        if isinstance(props, dict):
            for name, prop in props.items():
                if isinstance(prop, dict) and prop.get("nullable") is True and (prop.get("readOnly") is True or name not in node.get("required", [])):
                    prop["x-omitempty"] = True
        for v in node.values():
            walk(v)
    elif isinstance(node, list):
        for v in node:
            walk(v)
with open(sys.argv[1]) as f:
    doc = json.load(f)
walk(doc)
with open(sys.argv[1], "w") as f:
    json.dump(doc, f)
endef
export DDCLIENT_SPEC_PY

# awk program for step 4: pass 1 collects enum type names aliased to
# time.Time / openapi_types.Date, pass 2 drops their const blocks and
# Valid() methods (harmless no-op if the blocks are already gone).
define DDCLIENT_STRIP_AWK
NR==FNR { if ($$0 ~ /^type [A-Za-z_][A-Za-z0-9_]*[ \t]+(time\.Time|openapi_types\.Date)[ \t]*$$/) bad[$$2]=1; next }
skip_const { if ($$0 ~ /^\)/) skip_const=0; next }
skip_func  { if ($$0 ~ /^\}/) skip_func=0; next }
/^\/\/ Defines values for / { t=$$5; sub(/\.$$/, "", t); if (t in bad) { skip_const=1; next } }
/^\/\/ Valid indicates whether the value is a known member of the / { t=$$(NF-1); if (t in bad) { skip_func=1; next } }
{ print }
endef
export DDCLIENT_STRIP_AWK

.PHONY: regen-client
regen-client:
	@test -f openapi-specs/$(DD_VERSION)/defect_dojo.json || \
		{ echo "error: openapi-specs/$(DD_VERSION)/defect_dojo.json not found"; exit 1; }
	cp -f openapi-specs/$(DD_VERSION)/defect_dojo.json ./defect_dojo.json
	python3 -I -c "$$DDCLIENT_SPEC_PY" defect_dojo.json
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) \
		-generate types,client,skip-fmt -package ddclient -o $(DDCLIENT_GEN) defect_dojo.json
	awk "$$DDCLIENT_STRIP_AWK" $(DDCLIENT_GEN) $(DDCLIENT_GEN) > $(DDCLIENT_GEN).tmp
	mv -f $(DDCLIENT_GEN).tmp $(DDCLIENT_GEN)
	go run golang.org/x/tools/cmd/goimports@$(X_TOOLS_VERSION) -w $(DDCLIENT_GEN)
	go build ./internal/ddclient/
	@printf 'DefectDojo %s\nsha256 %s\n' "$(DD_VERSION)" \
		"$$(python3 -I -c 'import hashlib,sys; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' openapi-specs/$(DD_VERSION)/defect_dojo.json)" \
		> $(DDCLIENT_SPEC)
	@echo "Regenerated $(DDCLIENT_GEN) from DefectDojo $(DD_VERSION) spec"

# Run version compatibility checks (spec collection only)
.PHONY: dd-compat
dd-compat:
	bash scripts/dd-version-compat.sh

# Run compatibility checks with acceptance tests
.PHONY: dd-compat-test
dd-compat-test:
	bash scripts/dd-version-compat.sh --test
