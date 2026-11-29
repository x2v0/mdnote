package safblob

import (
	"bytes"
	"fmt"
	"context"
	"io"
	"strings"

	"path"
	"gocloud.dev/blob/driver"
	"gocloud.dev/gcerrors"
)

// bucket implements driver.Bucket for a read-only SAF tree exposed by the
// Java peer over the @mdnote-saf Unix socket.
type bucket struct {
	cli *client
}

var _ driver.Bucket = (*bucket)(nil)

func newBucket(cli *client) *bucket { return &bucket{cli: cli} }

func (b *bucket) ErrorCode(err error) gcerrors.ErrorCode {
	if err == nil {
		return gcerrors.OK
	}
	if err == errNotFound || strings.Contains(err.Error(), "not found") {
		return gcerrors.NotFound
	}
	if strings.Contains(err.Error(), "not supported") {
		return gcerrors.Unimplemented
	}

	return gcerrors.Unknown
}

func (b *bucket) ErrorAs(err error, i any) bool { return false }

func (b *bucket) As(i any) bool {
	if c, ok := i.(**client); ok {
		*c = b.cli

		return true
	}

	return false
}

func (b *bucket) Close() error { return nil }

func (b *bucket) Attributes(ctx context.Context, key string) (*driver.Attributes, error) {
	e, err := b.cli.attr(ctx, key)
	if err != nil {
		return nil, err
	}

	return &driver.Attributes{
		ContentType: contentType(key),
		ModTime:     e.ModTime,
		Size:        e.Size,
	}, nil
}

func (b *bucket) ListPaged(ctx context.Context, opts *driver.ListOptions) (*driver.ListPage, error) {
	dir := strings.TrimSuffix(opts.Prefix, "/")
	entries, err := b.cli.list(ctx, dir)
	if err != nil {
		return nil, err
	}

	objs := make([]*driver.ListObject, 0, len(entries))
	prefix := opts.Prefix
	for _, e := range entries {
		objs = append(objs, &driver.ListObject{
			Key:     path.Join(prefix, e.Name),
			ModTime: e.ModTime,
			Size:    e.Size,
			IsDir:   e.IsDir,
		})
	}

	return &driver.ListPage{Objects: objs}, nil
}

func (b *bucket) NewRangeReader(
	ctx context.Context,
	key string,
	offset, length int64,
	opts *driver.ReaderOptions,
) (driver.Reader, error) {
	if opts != nil && opts.BeforeRead != nil {
		if err := opts.BeforeRead(b.As); err != nil {
			return nil, err
		}
	}

	e, err := b.cli.attr(ctx, key)
	if err != nil {
		return nil, err
	}
	if length < 0 {
		length = e.Size - offset
		if length < 0 {
			length = 0
		}
	}
	data, err := b.cli.readRange(ctx, key, offset, length)
	if err != nil {
		return nil, err
	}

	return &reader{
		r:    io.NopCloser(bytes.NewReader(data)),
		attr: &driver.ReaderAttributes{ContentType: contentType(key), ModTime: e.ModTime, Size: e.Size},
	}, nil
}

func (b *bucket) NewTypedWriter(
	ctx context.Context,
	key, contentType string,
	opts *driver.WriterOptions,
) (driver.Writer, error) {
	return nil, fmt.Errorf("safblob: write not supported")
}

func (b *bucket) Copy(ctx context.Context, dstKey, srcKey string, opts *driver.CopyOptions) error {
	return fmt.Errorf("safblob: copy not supported")
}

func (b *bucket) Delete(ctx context.Context, key string, opts *driver.DeleteOptions) error {
	return fmt.Errorf("safblob: delete not supported")
}

func (b *bucket) SignedURL(ctx context.Context, key string, opts *driver.SignedURLOptions) (string, error) {
	return "", fmt.Errorf("safblob: signed URLs not supported")
}

type reader struct {
	r    io.ReadCloser
	attr *driver.ReaderAttributes
}

func (r *reader) Read(p []byte) (int, error)           { return r.r.Read(p) }
func (r *reader) Close() error                         { return r.r.Close() }
func (r *reader) Attributes() *driver.ReaderAttributes { return r.attr }
func (r *reader) As(i any) bool                        { return false }

func contentType(key string) string {
	switch {
	case strings.HasSuffix(key, ".md"), strings.HasSuffix(key, ".markdown"):
		return "text/markdown; charset=utf-8"
	case strings.HasSuffix(key, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(key, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(key, ".js"):
		return "application/javascript"
	case strings.HasSuffix(key, ".json"):
		return "application/json"
	case strings.HasSuffix(key, ".png"):
		return "image/png"
	case strings.HasSuffix(key, ".jpg"), strings.HasSuffix(key, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(key, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(key, ".gif"):
		return "image/gif"
	case strings.HasSuffix(key, ".webp"):
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}
