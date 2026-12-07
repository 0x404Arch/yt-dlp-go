// Package ytdlp extracts YouTube video metadata and stream information
// using only the Go standard library. It does not shell out to yt-dlp and
// does not need Python.
//
// It talks to YouTube's InnerTube "player" endpoint while impersonating
// first-party clients (iOS, Android VR, ...) that return directly playable
// stream URLs.
//
// Basic usage:
//
//	c := ytdlp.New()
//	v, err := c.GetVideo(ctx, "https://youtu.be/dQw4w9WgXcQ")
//	if err != nil { ... }
//	fmt.Println(v.Title, v.Duration)
//	best := v.Formats.Muxed().Best()
//	_, err = c.Download(ctx, best, file)
//
// YouTube changes its private API often, and this package is not affiliated
// with or endorsed by YouTube. Make sure your use complies with YouTube's
// Terms of Service and applicable law.
package ytdlp
