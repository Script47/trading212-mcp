.PHONY: build bundle lint test mcp

VERSION ?= dev
MCPB_SIGNING_CERT_PARTH ?= certs/mcpb-key.pem

build:
	powershell -ExecutionPolicy Bypass -File ./scripts/build.ps1 -Version "$(VERSION)"

bundle:
	powershell -NoProfile -Command "$$manifest = Get-Content './manifest.json' -Raw | ConvertFrom-Json; $$manifest.version = '${VERSION}'; $$manifest | ConvertTo-Json -Depth 10 | Set-Content './dist/manifest.json'"

	mcpb pack ./dist ./dist/trading212.mcpb

#  	signing breaks uploads to Claude: https://github.com/modelcontextprotocol/mcpb/issues/194 and while fix
#   has been merged https://github.com/modelcontextprotocol/mcpb/pull/204 no release has been created	
# 	mcpb sign ./dist/trading212.mcpb -c "certs/mcpb-cert.pem" -k "${MCPB_SIGNING_CERT_PARTH}"
# 	mcpb verify fails as it hasn't been implemented
#   mcpb verify ./dist/trading212.mcpb 

lint:
	go vet ./...
	mcpb validate ./manifest.json

test: 
	go test -cover ./...

mcp:
	npx @modelcontextprotocol/inspector --protocol-era auto go run .
