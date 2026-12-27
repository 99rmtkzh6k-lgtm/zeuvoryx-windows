//go:build windows && amd64 && zeus_stt_hybrid_lab

package main

import _ "embed"

// Only the isolated candidate build activates this manifest. The CI stage
// generates it before compilation; an empty committed placeholder fails closed.
//go:embed lab/as01b_native_whisper/hybrid_files.json
var zeusSTTHybridInventory []byte

func init() {
 zeusSTTPinnedInventory=zeusSTTHybridInventory
 zeusSTTPinnedCount=28
}
