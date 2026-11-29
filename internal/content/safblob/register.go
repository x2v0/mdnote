package safblob

import (
	"context"
	"fmt"
	"net/url"

	"gocloud.dev/blob"
)

// opener implements blob.BucketURLOpener for the safblob and saf schemes.
//
// URL form: safblob://app/<percent-encoded-tree-uri>[?sock=@name]
//
// The tree URI is only used for logging/diagnostics on the Go side: the
// Java peer already holds it (via takePersistableUriPermission) and serves
// file bytes over the @mdnote-saf Unix socket.
type opener struct{}

func init() {
	blob.DefaultURLMux().RegisterBucket("safblob", &opener{})
	blob.DefaultURLMux().RegisterBucket("saf", &opener{})
}

func (o *opener) OpenBucketURL(ctx context.Context, u *url.URL) (*blob.Bucket, error) {
	if u.Host != "app" {
		return nil, fmt.Errorf("safblob: unsupported host %q (want \"app\")", u.Host)
	}

	treeURI := ""
	if len(u.Path) > 1 {
		decoded, err := url.PathUnescape(u.Path[1:])
		if err != nil {
			return nil, fmt.Errorf("safblob: bad tree URI: %w", err)
		}
		treeURI = decoded
	}
	if treeURI == "" {
		return nil, fmt.Errorf("safblob: empty tree URI in %q", u.String())
	}

	sock := u.Query().Get("sock")
	cli := newClient(sock)

	return blob.NewBucket(newBucket(cli)), nil
}
