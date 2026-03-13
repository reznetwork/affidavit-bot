package vault

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/affidavit/zk-vault/internal/merkle"
	"github.com/affidavit/zk-vault/internal/storage"
)

type Vault struct {
	meta      storage.MetadataStore
	blob      storage.BlobStore
	treeBuild *merkle.Builder
}

func New(meta storage.MetadataStore, blob storage.BlobStore, tb *merkle.Builder) *Vault {
	return &Vault{meta: meta, blob: blob, treeBuild: tb}
}

// StoreMessage stores metadata and blob ref. Content is already encrypted; we only hash and store refs.
func (v *Vault) StoreMessage(ctx context.Context, tenantID, chatID string, msgID int64, ts int64, contentHash, blobRef string) error {
	hashInput := fmt.Sprintf("%s:%s:%d:%d:%s", tenantID, chatID, msgID, ts, contentHash)
	metadataHash := sha256Hash(hashInput)

	return v.meta.StoreMessageMetadata(ctx, storage.MessageMetadata{
		TenantID:     tenantID,
		ChatID:       chatID,
		MessageID:    msgID,
		Timestamp:    ts,
		ContentHash:  contentHash,
		MetadataHash: metadataHash,
		BlobRef:      blobRef,
	})
}

// GetMetadataHash computes the canonical hash for a message.
func GetMetadataHash(tenantID, chatID string, msgID, ts int64, contentHash string) string {
	input := fmt.Sprintf("%s:%s:%d:%d:%s", tenantID, chatID, msgID, ts, contentHash)
	return sha256Hash(input)
}

func sha256Hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// BuildAndAnchor builds a Merkle tree from pending messages and anchors the root.
func (v *Vault) BuildAndAnchor(ctx context.Context, tenantID, chatID string, anchorClient AnchorClient) (rootHash string, txHash string, err error) {
	hashes, err := v.meta.GetPendingMetadataHashes(ctx, tenantID, chatID)
	if err != nil {
		return "", "", err
	}
	if len(hashes) == 0 {
		return "", "", nil
	}

	root := v.treeBuild.Build(hashes)
	txHash, err = anchorClient.Anchor(ctx, tenantID, chatID, root)
	if err != nil {
		return "", "", err
	}

	err = v.meta.MarkAnchored(ctx, tenantID, chatID, root, txHash)
	if err != nil {
		return root, txHash, err // root and tx are on chain; metadata update best-effort
	}

	return root, txHash, nil
}

type AnchorClient interface {
	Anchor(ctx context.Context, tenantID, chatID, merkleRoot string) (txHash string, err error)
}
