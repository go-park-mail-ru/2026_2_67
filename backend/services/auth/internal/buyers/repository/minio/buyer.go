package minio

import (
	"context"
	"io"

	minioClient "github.com/minio/minio-go/v7"
)

type BuyerAvatarRepoMinio struct {
	client *minioClient.Client
	bucket string
}

func NewBuyerAvatarRepo(client *minioClient.Client, bucket string) *BuyerAvatarRepoMinio {
	return &BuyerAvatarRepoMinio{client: client, bucket: bucket}
}

func (r *BuyerAvatarRepoMinio) Put(ctx context.Context, objectName string, body io.Reader, size int64, contentType string) error {
	_, err := r.client.PutObject(ctx, r.bucket, objectName, body, size, minioClient.PutObjectOptions{ContentType: contentType})
	return err
}

func (r *BuyerAvatarRepoMinio) Bucket() string { return r.bucket }
