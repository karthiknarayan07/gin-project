package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"gin-project/internal/infrastructure/config"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/sas"
)

type AzureStorage struct {
	client        *azblob.Client
	containerName string
	accountName   string
	accountKey    string
}

func NewAzureStorage(cfg config.StorageConfig) (*AzureStorage, error) {
	cred, err := azblob.NewSharedKeyCredential(cfg.AzureAccountName, cfg.AzureAccountKey)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://%s.blob.core.windows.net/", cfg.AzureAccountName)
	client, err := azblob.NewClientWithSharedKeyCredential(url, cred, nil)
	if err != nil {
		return nil, err
	}

	return &AzureStorage{
		client:        client,
		containerName: cfg.AzureContainerName,
		accountName:   cfg.AzureAccountName,
		accountKey:    cfg.AzureAccountKey,
	}, nil
}

func (s *AzureStorage) Upload(ctx context.Context, key string, data io.Reader) (string, error) {
	_, err := s.client.UploadStream(ctx, s.containerName, key, data, nil)
	if err != nil {
		return "", err
	}
	return key, nil
}

func (s *AzureStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	resp, err := s.client.DownloadStream(ctx, s.containerName, key, nil)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (s *AzureStorage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteBlob(ctx, s.containerName, key, nil)
	return err
}

func (s *AzureStorage) GetURL(ctx context.Context, key string) (string, error) {
	cred, err := azblob.NewSharedKeyCredential(s.accountName, s.accountKey)
	if err != nil {
		return "", err
	}

	permissions := sas.BlobPermissions{Read: true}
	sasQueryParams, err := sas.BlobSignatureValues{
		Protocol:      sas.ProtocolHTTPS,
		StartTime:     time.Now().UTC(),
		ExpiryTime:    time.Now().UTC().Add(15 * time.Minute),
		Permissions:   permissions.String(),
		ContainerName: s.containerName,
		BlobName:      key,
	}.SignWithSharedKey(cred)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://%s.blob.core.windows.net/%s/%s?%s",
		s.accountName, s.containerName, key, sasQueryParams.Encode())
	return url, nil
}
