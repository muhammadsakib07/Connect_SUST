package images

import (
	"context"
	"io"
)

const (
	MaxPostImageCount         = 5
	MaxPostImageSize          = 5 << 20
	MaxPostImageRequestSize   = MaxPostImageCount*MaxPostImageSize + 1<<20
	MaxSingleImageRequestSize = MaxPostImageSize + 1<<20
)

type Asset struct {
	URL      string
	PublicID string
}

type Storage interface {
	Upload(context.Context, string, string, io.Reader) (Asset, error)
	Delete(context.Context, string) error
}

type AssetURLResolver interface {
	PublicIDFromURL(string) (string, bool)
}
