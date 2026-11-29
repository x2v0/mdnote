//go:build !full_drivers

package content

import (
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/memblob"
	_ "github.com/x2v0/mdnote/internal/content/safblob"
)
