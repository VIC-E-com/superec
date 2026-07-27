package superec

import (
	"crypto/sha256"
	"encoding/hex"
)

// EdgeID returns the deterministic citable identifier of a relationship:
//
//	"superec:edge:" + lowercase-hex( sha256( from + NUL + to + NUL + type + NUL + scope ) )
//
// State is deliberately not part of edge identity: an edge keeps its ID
// across declared → resolved transitions, so findings, reports, and external
// systems can cite it stably. The diff identity used by Diff adds state
// because change detection must distinguish state moves; citation and
// diffing answer different questions. See
// docs/specification/drafts/edge-identity-and-constraints.md.
func EdgeID(relationship Relationship) string {
	sum := sha256.Sum256([]byte(relationship.From + "\x00" + relationship.To + "\x00" +
		relationship.Type + "\x00" + relationship.Scope))
	return "superec:edge:" + hex.EncodeToString(sum[:])
}
