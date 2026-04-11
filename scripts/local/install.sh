set -e

cd apps/cli && go build -o bin/strata ./cmd/cli/...
cd ../..

DEST="${GOBIN:-$(go env GOPATH)/bin}"
mkdir -p "$DEST"
install -m 0755 apps/cli/bin/strata "$DEST/strata"
echo "installed $DEST/strata"
