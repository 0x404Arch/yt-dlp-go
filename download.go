package ytdlp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Download streams format f into w using ranged requests (YouTube throttles
// single large requests) and returns the number of bytes written.
func (c *Client) Download(ctx context.Context, f *Format, w io.Writer) (int64, error) {
	return c.DownloadWithProgress(ctx, f, w, nil)
}

// DownloadWithProgress is like Download but calls progress(written, total)
// after every chunk. total is 0 when unknown.
func (c *Client) DownloadWithProgress(ctx context.Context, f *Format, w io.Writer, progress func(written, total int64)) (int64, error) {
	if f == nil {
		return 0, ErrNoFormats
	}
	if f.URL == "" {
		if f.Ciphered {
			return 0, ErrCiphered
		}
		return 0, ErrNoFormats
	}
	var written, total int64 = 0, f.ContentLength
	for total == 0 || written < total {
		end := written + c.chunkSize - 1
		if total > 0 && end >= total {
			end = total - 1
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
		if err != nil {
			return written, err
		}
		if f.userAgent != "" {
			req.Header.Set("User-Agent", f.userAgent)
		}
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", written, end))
		res, err := c.http.Do(req)
		if err != nil {
			return written, err
		}
		if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusPartialContent {
			res.Body.Close()
			return written, &HTTPError{StatusCode: res.StatusCode, URL: f.URL}
		}
		if t := totalFromContentRange(res.Header.Get("Content-Range")); t > 0 {
			total = t
		} else if res.StatusCode == http.StatusOK {
			// Server ignored Range and sent everything.
			if written > 0 {
				res.Body.Close()
				return written, fmt.Errorf("ytdlp: server ignored Range request mid-download")
			}
			total = res.ContentLength // may be -1
			if total < 0 {
				total = 0
			}
			n, err := io.Copy(w, res.Body)
			res.Body.Close()
			if progress != nil {
				progress(n, total)
			}
			return n, err
		}
		n, err := io.Copy(w, res.Body)
		res.Body.Close()
		written += n
		if progress != nil {
			progress(written, total)
		}
		if err != nil {
			return written, err
		}
		if n == 0 {
			break // avoid infinite loops on empty replies
		}
	}
	return written, nil
}

// totalFromContentRange parses the total from "bytes 0-99/1234".
func totalFromContentRange(h string) int64 {
	_, after, ok := strings.Cut(h, "/")
	if !ok {
		return 0
	}
	n, err := strconv.ParseInt(after, 10, 64)
	if err != nil {
		return 0
	}
	return n
}
