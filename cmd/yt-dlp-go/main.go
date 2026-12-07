package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"text/tabwriter"

	ytdlp "github.com/0x404Arch/yt-dlp-go"
)

// Command yt-dlp-go lists and downloads YouTube streams using the ytdlp package.
//
//	yt-dlp-go -F <url>              list formats
//	yt-dlp-go -json <url>           print metadata as JSON
//	yt-dlp-go -f 18 -o out.mp4 <url>  download itag 18
//	yt-dlp-go <url>                 download best muxed format
func main() {
	list := flag.Bool("F", false, "list available formats and exit")
	asJSON := flag.Bool("json", false, "print video metadata as JSON and exit")
	itag := flag.Int("f", 0, "itag to download (default: best muxed format)")
	out := flag.String("o", "", "output file (default: <title>.<container>)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [flags] <url-or-id>\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c := ytdlp.New()
	v, err := c.GetVideo(ctx, flag.Arg(0))
	if err != nil && v == nil {
		fatal(err)
	}

	switch {
	case *asJSON:
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			fatal(err)
		}
		return
	case *list:
		fmt.Printf("%s — %s (%s)\n\n", v.ID, v.Title, v.Duration)
		tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ITAG\tEXT\tRES\tFPS\tVCODEC\tACODEC\tSIZE\tURL?")
		for _, f := range v.Formats {
			res := "audio"
			if f.HasVideo() {
				res = fmt.Sprintf("%dx%d", f.Width, f.Height)
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%d\t%s\t%s\t%s\t%v\n", f.Itag, f.Container, res, f.FPS,
				dash(f.VideoCodec), dash(f.AudioCodec), size(f.ContentLength), f.URL != "")
		}
		tw.Flush()
		return
	}

	var f *ytdlp.Format
	if *itag != 0 {
		f = v.Formats.ByItag(*itag)
		if f == nil {
			fatal(fmt.Errorf("itag %d not found", *itag))
		}
	} else {
		f = v.Formats.Muxed().Downloadable().Best()
		if f == nil {
			fatal(fmt.Errorf("no downloadable muxed format; use -F and -f to pick one"))
		}
	}
	name := *out
	if name == "" {
		name = sanitize(v.Title) + "." + f.Container
	}
	file, err := os.Create(name)
	if err != nil {
		fatal(err)
	}
	defer file.Close()
	_, err = c.DownloadWithProgress(ctx, f, file, func(w, t int64) {
		if t > 0 {
			fmt.Fprintf(os.Stderr, "\r%s / %s (%d%%)", size(w), size(t), w*100/t)
		}
	})
	fmt.Fprintln(os.Stderr)
	if err != nil {
		os.Remove(name)
		fatal(err)
	}
	fmt.Println("saved", name)
}

var unsafe = regexp.MustCompile(`[^\w\- .()]+`)

func sanitize(s string) string {
	s = strings.TrimSpace(unsafe.ReplaceAllString(s, "_"))
	if s == "" {
		return "video"
	}
	return s
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func size(n int64) string {
	if n == 0 {
		return "?"
	}
	return fmt.Sprintf("%.1fMiB", float64(n)/(1<<20))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
