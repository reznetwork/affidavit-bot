package storage

import "context"

type MessageMetadata struct {
	TenantID     string
	ChatID       string
	MessageID    int64
	Timestamp    int64
	ContentHash  string
	MetadataHash string
	BlobRef      string
}

type MetadataStore interface {
	StoreMessageMetadata(ctx context.Context, m MessageMetadata) error
	GetPendingMetadataHashes(ctx context.Context, tenantID, chatID string) ([]string, error)
	MarkAnchored(ctx context.Context, tenantID, chatID, rootHash, txHash string) error
}

type BlobStore interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}
