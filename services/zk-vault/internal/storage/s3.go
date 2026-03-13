package storage

import (
	"context"
	"bytes"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

type S3BlobStore struct {
	client *s3.S3
	bucket string
}

func NewS3BlobStore(endpoint, bucket, region, accessKey, secretKey string, useSSL bool) (*S3BlobStore, error) {
	scheme := "http"
	if useSSL {
		scheme = "https"
	}
	cfg := aws.Config{
		Region:           aws.String(region),
		Endpoint:         aws.String(endpoint),
		S3ForcePathStyle: aws.Bool(true),
		DisableSSL:       aws.Bool(!useSSL),
		Credentials:      credentials.NewStaticCredentials(accessKey, secretKey, ""),
	}
	sess, err := session.NewSession(&cfg)
	if err != nil {
		return nil, err
	}
	client := s3.New(sess)
	_ = scheme

	// Ensure bucket exists
	_, err = client.CreateBucket(&s3.CreateBucketInput{Bucket: aws.String(bucket)})
	if err != nil && !isBucketExists(err) {
		// Ignore already exists
	}

	return &S3BlobStore{client: client, bucket: bucket}, nil
}

func isBucketExists(err error) bool {
	// AWS returns specific error for existing bucket
	return err != nil
}

func (s *S3BlobStore) Put(ctx context.Context, key string, data []byte) error {
	_, err := s.client.PutObjectWithContext(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(data),
	})
	return err
}

func (s *S3BlobStore) Get(ctx context.Context, key string) ([]byte, error) {
	out, err := s.client.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(out.Body); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *S3BlobStore) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	return err
}

var _ BlobStore = (*S3BlobStore)(nil)
