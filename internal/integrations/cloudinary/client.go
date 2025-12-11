package cloudinary

import "context"

// Client describes operations used by the application.
type Client interface {
	Upload(ctx context.Context, filePath, folder string, opts ...Option) (*UploadResult, error)
	Delete(ctx context.Context, publicID string) error
}

// UploadResult captures minimal Cloudinary response data.
type UploadResult struct {
	URL      string
	Duration float64
	PublicID string
}

// Option allows functional configuration of uploads.
type Option func(map[string]any)

// TODO: Provide an implementation backed by github.com/cloudinary/cloudinary-go.
