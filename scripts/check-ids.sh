#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp -R go.mod internal "$tmp/"
cd "$tmp"
file=internal/pipeline/pipeline.go
test "$(grep -Fc 'result.Add(tx)' "$file")" = 1
sed -i '/result.Add(tx)/a\        if recordID != nil { recordID(tx.TransactionID) }' "$file"
echo 'var recordID func(uint64)' >> "$file"
cat > internal/pipeline/id_test.go <<'GO'
package pipeline

import (
 "sync"
 "testing"
 "github.com/alessandrobessi/meridian/internal/generator"
 "github.com/alessandrobessi/meridian/internal/processor"
)

func TestWorkerIDs(t *testing.T) {
 const n = 10000
 txs := generator.Generate(n, 42)
 want := processor.Process(txs)
 for _, mode := range []string{"single","pool","fanin"} {
  for _, capacity := range []int{0,128} {
   seen := make(map[uint64]int)
   var mu sync.Mutex
   recordID = func(id uint64) { mu.Lock(); seen[id]++; mu.Unlock() }
   var got processor.Result
   switch mode {
   case "single": got = Run(txs, capacity)
   case "pool":
    for _, part := range RunPool(txs, 4, capacity) { got.Merge(part) }
   case "fanin": got = RunFanIn(txs, 4, capacity)
   }
   recordID = nil
   for id := uint64(1); id <= n; id++ {
    if seen[id] != 1 { t.Fatalf("%s capacity=%d ID=%d count=%d",mode,capacity,id,seen[id]) }
   }
   if len(seen)!=n || got!=want { t.Fatalf("%s capacity=%d unique=%d result=%+v",mode,capacity,len(seen),got) }
  }
 }
}
GO
go test -race -count=3 -timeout=90s -run '^TestWorkerIDs$' ./internal/pipeline
