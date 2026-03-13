package storage

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(url string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	s := &PostgresStore{db: db}
	if err := s.migrate(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *PostgresStore) migrate(ctx context.Context) error {
	q := `
	CREATE TABLE IF NOT EXISTS message_metadata (
		id BIGSERIAL PRIMARY KEY,
		tenant_id TEXT NOT NULL,
		chat_id TEXT NOT NULL,
		message_id BIGINT NOT NULL,
		timestamp BIGINT NOT NULL,
		content_hash TEXT NOT NULL,
		metadata_hash TEXT NOT NULL,
		blob_ref TEXT NOT NULL,
		anchored BOOLEAN DEFAULT FALSE,
		root_hash TEXT,
		tx_hash TEXT,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		UNIQUE(tenant_id, chat_id, message_id)
	);

	CREATE INDEX IF NOT EXISTS idx_pending ON message_metadata (tenant_id, chat_id) WHERE anchored = FALSE;
	`
	_, err := s.db.ExecContext(ctx, q)
	return err
}

func (s *PostgresStore) StoreMessageMetadata(ctx context.Context, m MessageMetadata) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO message_metadata (tenant_id, chat_id, message_id, timestamp, content_hash, metadata_hash, blob_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (tenant_id, chat_id, message_id) DO UPDATE SET
			content_hash = EXCLUDED.content_hash,
			metadata_hash = EXCLUDED.metadata_hash,
			blob_ref = EXCLUDED.blob_ref
	`, m.TenantID, m.ChatID, m.MessageID, m.Timestamp, m.ContentHash, m.MetadataHash, m.BlobRef)
	return err
}

func (s *PostgresStore) GetPendingMetadataHashes(ctx context.Context, tenantID, chatID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT metadata_hash FROM message_metadata WHERE tenant_id = $1 AND chat_id = $2 AND anchored = FALSE ORDER BY message_id`,
		tenantID, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hashes []string
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		hashes = append(hashes, h)
	}
	return hashes, rows.Err()
}

func (s *PostgresStore) MarkAnchored(ctx context.Context, tenantID, chatID, rootHash, txHash string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE message_metadata SET anchored = TRUE, root_hash = $1, tx_hash = $2
		WHERE tenant_id = $3 AND chat_id = $4 AND anchored = FALSE
	`, rootHash, txHash, tenantID, chatID)
	return err
}

func (s *PostgresStore) VerifyHashes(ctx context.Context, tenantID, chatID string, hashes []string) (bool, string, error) {
	// Get anchored roots for this tenant/chat
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT root_hash FROM message_metadata
		WHERE tenant_id = $1 AND chat_id = $2 AND anchored = TRUE AND root_hash IS NOT NULL
	`, tenantID, chatID)
	if err != nil {
		return false, "", err
	}
	defer rows.Close()

	var roots []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return false, "", err
		}
		roots = append(roots, r)
	}
	if err := rows.Err(); err != nil {
		return false, "", err
	}

	// For each provided hash, check if it exists in our metadata
	for _, h := range hashes {
		var count int
		err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM message_metadata WHERE tenant_id = $1 AND chat_id = $2 AND metadata_hash = $3`,
			tenantID, chatID, h).Scan(&count)
		if err != nil {
			return false, "", err
		}
		if count == 0 {
			return false, "", nil
		}
	}

	if len(roots) == 0 {
		return false, "", nil
	}
	return true, roots[0], nil
}

var _ MetadataStore = (*PostgresStore)(nil)
