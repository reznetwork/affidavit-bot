package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

type Builder struct{}

func NewBuilder() *Builder {
	return &Builder{}
}

// Build constructs a Merkle tree from the given hashes and returns the root hash.
func (b *Builder) Build(hashes []string) string {
	if len(hashes) == 0 {
		return ""
	}
	sort.Strings(hashes) // canonical ordering

	if len(hashes) == 1 {
		return hashes[0]
	}

	var level []string
	for _, h := range hashes {
		level = append(level, h)
	}

	for len(level) > 1 {
		var next []string
		for i := 0; i < len(level); i += 2 {
			if i+1 < len(level) {
				next = append(next, hashPair(level[i], level[i+1]))
			} else {
				next = append(next, hashPair(level[i], level[i]))
			}
		}
		level = next
	}

	return level[0]
}

func hashPair(a, b string) string {
	if a > b {
		a, b = b, a
	}
	h := sha256.Sum256([]byte(a + b))
	return hex.EncodeToString(h[:])
}
