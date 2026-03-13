package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/affidavit/zk-vault/internal/handler"
	"github.com/affidavit/zk-vault/internal/merkle"
	"github.com/affidavit/zk-vault/internal/storage"
	"github.com/affidavit/zk-vault/internal/vault"
)

func main() {
	ctx := context.Background()

	// Storage
	dbURL := getEnv("DATABASE_URL", "postgres://affidavit:affidavit_dev@localhost:5432/affidavit?sslmode=disable")
	s3Endpoint := getEnv("S3_ENDPOINT", "http://localhost:9000")
	s3Bucket := getEnv("S3_BUCKET", "affidavit-blobs")
	s3Region := getEnv("S3_REGION", "us-east-1")
	s3AccessKey := getEnv("S3_ACCESS_KEY", "minioadmin")
	s3SecretKey := getEnv("S3_SECRET_KEY", "minioadmin")
	useSSL := getEnv("S3_USE_SSL", "false") == "true"

	blobStore, err := storage.NewS3BlobStore(s3Endpoint, s3Bucket, s3Region, s3AccessKey, s3SecretKey, useSSL)
	if err != nil {
		log.Fatalf("blob store: %v", err)
	}

	metadataStore, err := storage.NewPostgresStore(dbURL)
	if err != nil {
		log.Fatalf("metadata store: %v", err)
	}

	// Vault
	treeBuilder := merkle.NewBuilder()
	v := vault.New(metadataStore, blobStore, treeBuilder)

	// Handler
	h := handler.New(v)

	port := getEnv("PORT", "8081")
	log.Printf("ZK-Vault listening on :%s", port)
	if err := http.ListenAndServe(":"+port, h); err != nil {
		log.Fatalf("listen: %v", err)
	}

	_ = ctx
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
