package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
)

type Service struct {
	cfg      *config.Config
	s3Client *s3.Client
}

func New(cfg *config.Config) (*Service, error) {
	svc := &Service{cfg: cfg}
	if cfg.HasR2() {
		awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
			awsconfig.WithRegion("auto"),
			awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				cfg.R2AccessKeyID, cfg.R2SecretAccessKey, "",
			)),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize R2 config: %w", err)
		}
		svc.s3Client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(cfg.R2Endpoint)
			o.UsePathStyle = true
		})
	} else {
		if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
			return nil, err
		}
	}
	return svc, nil
}

func AllowedImageExt(contentType string) (string, bool) {
	switch strings.ToLower(contentType) {
	case "image/jpeg", "image/jpg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	case "image/gif":
		return ".gif", true
	default:
		return "", false
	}
}

func (s *Service) UploadImage(ctx context.Context, data []byte, contentType string) (string, error) {
	ext, ok := AllowedImageExt(contentType)
	if !ok {
		return "", fmt.Errorf("unsupported image type: %s", contentType)
	}
	key := fmt.Sprintf("media/%s/%s%s", time.Now().Format("2006/01"), uuid.NewString(), ext)

	if s.s3Client != nil {
		_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.cfg.R2Bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(data),
			ContentType: aws.String(contentType),
		})
		if err != nil {
			return "", fmt.Errorf("r2 upload failed: %w", err)
		}
		if s.cfg.R2PublicURL != "" {
			return s.cfg.R2PublicURL + "/" + key, nil
		}
		return strings.TrimRight(s.cfg.R2Endpoint, "/") + "/" + s.cfg.R2Bucket + "/" + key, nil
	}

	fullPath := filepath.Join(s.cfg.UploadDir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return "", err
	}
	return "/uploads/" + key, nil
}

func (s *Service) PresignPutURL(ctx context.Context, contentType string) (uploadURL string, publicURL string, key string, err error) {
	ext, ok := AllowedImageExt(contentType)
	if !ok {
		return "", "", "", fmt.Errorf("unsupported image type: %s", contentType)
	}
	key = fmt.Sprintf("media/%s/%s%s", time.Now().Format("2006/01"), uuid.NewString(), ext)
	if s.s3Client == nil {
		return s.cfg.BackendURL + "/api/v1/media/upload", "", key, nil
	}
	ps := s3.NewPresignClient(s.s3Client)
	req, err := ps.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.cfg.R2Bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(15*time.Minute))
	if err != nil {
		return "", "", "", err
	}
	if s.cfg.R2PublicURL != "" {
		publicURL = s.cfg.R2PublicURL + "/" + key
	} else {
		publicURL = strings.TrimRight(s.cfg.R2Endpoint, "/") + "/" + s.cfg.R2Bucket + "/" + key
	}
	return req.URL, publicURL, key, nil
}

func (s *Service) ReadLocalFile(urlPath string) ([]byte, error) {
	if !strings.HasPrefix(urlPath, "/uploads/") {
		return nil, io.EOF
	}
	rel := strings.TrimPrefix(urlPath, "/uploads/")
	clean := filepath.Clean(rel)
	if strings.HasPrefix(clean, "..") {
		return nil, fmt.Errorf("invalid path")
	}
	return os.ReadFile(filepath.Join(s.cfg.UploadDir, clean))
}
