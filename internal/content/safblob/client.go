// Package safblob implements a gocloud.dev/blob driver backed by an
// Android Storage Access Framework (SAF) tree, accessed over a Unix
// domain socket to a Java peer in the same APK.
package safblob

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultSocketName = "@mdnote-saf"
	readChunk         = 32 * 1024
)

// client is a serialized RPC client for the Java SAF bridge.
//
// Protocol (newline-terminated, one request/response at a time):
//
//	LIST <rel>\n                -> OK <n>\n then n lines:
//	                                  <name>\t<size>\t<modtime_unix>\t<isDir>\n
//	ATTR <rel>\n                -> OK <size> <modtime_unix> <isDir>\n
//	READ <rel> <off> <len>\n    -> OK <n>\n then n raw bytes
//	ERR <msg>\n                 -> on any failure
//
// The whole exchange (header + body) is performed under c.mu so that
// concurrent goroutines cannot interleave bytes on the shared socket.
type client struct {
	mu   sync.Mutex
	sock string
	conn net.Conn
	r    *bufio.Reader
}

func newClient(sock string) *client {
	if sock == "" {
		sock = defaultSocketName
	}

	return &client{sock: sock}
}

func (c *client) dialLocked(ctx context.Context) error {
	if c.conn != nil {
		return nil
	}
	d := net.Dialer{}
	conn, err := d.DialContext(ctx, "unix", c.sock)
	if err != nil {
		return fmt.Errorf("safblob: dial %s: %w", c.sock, err)
	}
	c.conn = conn
	c.r = bufio.NewReader(conn)

	return nil
}

func (c *client) closeLocked() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
		c.r = nil
	}
}

// withConn runs fn under c.mu after ensuring a live connection. On a
// transport error it reconnects once and retries. fn must be prepared to
// see the connection closed by a previous failure.
func (c *client) withConn(ctx context.Context, fn func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.dialLocked(ctx); err != nil {
		return err
	}
	err := fn()
	if err == nil {
		return nil
	}
	c.closeLocked()
	if derr := c.dialLocked(ctx); derr != nil {
		return err
	}

	return fn()
}

func (c *client) readStatusLocked() (string, error) {
	resp, err := c.r.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("safblob: read: %w", err)
	}
	resp = strings.TrimSuffix(resp, "\n")

	switch {
	case strings.HasPrefix(resp, "OK "):
		return resp[len("OK "):], nil
	case strings.HasPrefix(resp, "ERR "):
		msg := resp[len("ERR "):]
		if strings.Contains(msg, "not found") {
			return "", errNotFound
		}

		return "", fmt.Errorf("safblob: %s", msg)
	default:
		return "", fmt.Errorf("safblob: malformed response: %q", resp)
	}
}

var errNotFound = io.EOF

type entry struct {
	Name    string
	Size    int64
	ModTime time.Time
	IsDir   bool
}

// list returns the direct children of rel (a slash-separated path
// relative to the SAF tree root; "" is the root).
func (c *client) list(ctx context.Context, rel string) ([]entry, error) {
	var out []entry
	err := c.withConn(ctx, func() error {
		if _, werr := io.WriteString(c.conn, "LIST "+rel+"\n"); werr != nil {
			return fmt.Errorf("safblob: write LIST: %w", werr)
		}
		header, rerr := c.readStatusLocked()
		if rerr != nil {
			return rerr
		}
		n, perr := strconv.Atoi(strings.TrimSpace(header))
		if perr != nil {
			return fmt.Errorf("safblob: bad LIST count %q: %w", header, perr)
		}
		out = make([]entry, 0, n)
		for i := 0; i < n; i++ {
			line, lerr := c.r.ReadString('\n')
			if lerr != nil {
				return fmt.Errorf("safblob: read LIST line %d: %w", i, lerr)
			}
			line = strings.TrimSuffix(line, "\n")
			parts := strings.Split(line, "\t")
			if len(parts) != 4 {
				return fmt.Errorf("safblob: bad LIST entry %q", line)
			}
			size, _ := strconv.ParseInt(parts[1], 10, 64)
			mt, _ := strconv.ParseInt(parts[2], 10, 64)
			out = append(out, entry{
				Name:    parts[0],
				Size:    size,
				ModTime: time.Unix(mt, 0),
				IsDir:   parts[3] == "1",
			})
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

// attr returns metadata for rel.
func (c *client) attr(ctx context.Context, rel string) (entry, error) {
	var e entry
	err := c.withConn(ctx, func() error {
		if _, werr := io.WriteString(c.conn, "ATTR "+rel+"\n"); werr != nil {
			return fmt.Errorf("safblob: write ATTR: %w", werr)
		}
		header, rerr := c.readStatusLocked()
		if rerr != nil {
			return rerr
		}
		parts := strings.Fields(header)
		if len(parts) != 3 {
			return fmt.Errorf("safblob: bad ATTR response %q", header)
		}
		size, _ := strconv.ParseInt(parts[0], 10, 64)
		mt, _ := strconv.ParseInt(parts[1], 10, 64)
		e = entry{Name: rel, Size: size, ModTime: time.Unix(mt, 0), IsDir: parts[2] == "1"}

		return nil
	})
	if err != nil {
		return entry{}, err
	}

	return e, nil
}

// readRange reads up to length bytes from rel starting at offset.
// A length < 0 means "read to EOF" (bounded by readChunk).
func (c *client) readRange(ctx context.Context, rel string, offset, length int64) ([]byte, error) {
	if length < 0 {
		length = readChunk
	}
	var buf []byte
	err := c.withConn(ctx, func() error {
		if _, werr := io.WriteString(c.conn, fmt.Sprintf("READ %s %d %d\n", rel, offset, length)); werr != nil {
			return fmt.Errorf("safblob: write READ: %w", werr)
		}
		header, rerr := c.readStatusLocked()
		if rerr != nil {
			return rerr
		}
		n, perr := strconv.Atoi(strings.TrimSpace(header))
		if perr != nil {
			return fmt.Errorf("safblob: bad READ count %q: %w", header, perr)
		}
		buf = make([]byte, n)
		if _, berr := io.ReadFull(c.r, buf); berr != nil {
			return fmt.Errorf("safblob: read body: %w", berr)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return buf, nil
}
