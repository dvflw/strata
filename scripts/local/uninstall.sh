set -e

DEST="${GOBIN:-$(go env GOPATH)/bin}"
if [ -e "$DEST/strata" ]; then
  rm -f "$DEST/strata"
  echo "removed $DEST/strata"
else
  echo "strata not found at $DEST/strata"
fi
