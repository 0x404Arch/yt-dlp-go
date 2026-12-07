package ytdlp

import (
	"mime"
	"sort"
	"strings"
	"time"
)

// Format is a single downloadable stream of a video.
type Format struct {
	Itag           int
	URL            string // direct URL; empty if the format is ciphered
	MimeType       string // raw mime type incl. codecs
	Container      string // mp4, webm, 3gpp, ...
	VideoCodec     string // empty for audio-only
	AudioCodec     string // empty for video-only
	Bitrate        int    // peak bits per second
	AverageBitrate int    // average bits per second (0 if unknown)
	Width, Height  int
	FPS            int
	QualityLabel   string // e.g. "1080p60"
	AudioQuality   string // e.g. "AUDIO_QUALITY_MEDIUM"
	AudioSampleHz  int
	AudioChannels  int
	ContentLength  int64 // bytes, 0 if unknown
	Duration       time.Duration
	Ciphered       bool // true when YouTube only gave a signatureCipher

	userAgent string // UA to use when downloading (must match the extractor client)
}

// HasVideo reports whether the format contains a video track.
func (f *Format) HasVideo() bool { return f.VideoCodec != "" }

// HasAudio reports whether the format contains an audio track.
func (f *Format) HasAudio() bool { return f.AudioCodec != "" }

// IsMuxed reports whether the format contains both audio and video.
func (f *Format) IsMuxed() bool { return f.HasVideo() && f.HasAudio() }

// FormatList is a slice of formats with filtering and selection helpers.
type FormatList []Format

// Filter returns the formats for which keep returns true.
func (l FormatList) Filter(keep func(*Format) bool) FormatList {
	var out FormatList
	for i := range l {
		if keep(&l[i]) {
			out = append(out, l[i])
		}
	}
	return out
}

// Muxed returns formats that have both audio and video.
func (l FormatList) Muxed() FormatList { return l.Filter((*Format).IsMuxed) }

// VideoOnly returns video formats without audio.
func (l FormatList) VideoOnly() FormatList {
	return l.Filter(func(f *Format) bool { return f.HasVideo() && !f.HasAudio() })
}

// AudioOnly returns audio formats without video.
func (l FormatList) AudioOnly() FormatList {
	return l.Filter(func(f *Format) bool { return f.HasAudio() && !f.HasVideo() })
}

// Container returns formats with the given container (e.g. "mp4", "webm").
func (l FormatList) Container(name string) FormatList {
	return l.Filter(func(f *Format) bool { return f.Container == name })
}

// MaxHeight returns formats whose height is at most h pixels (audio-only formats are dropped).
func (l FormatList) MaxHeight(h int) FormatList {
	return l.Filter(func(f *Format) bool { return f.HasVideo() && f.Height <= h })
}

// Downloadable returns formats that have a direct URL.
func (l FormatList) Downloadable() FormatList {
	return l.Filter(func(f *Format) bool { return f.URL != "" })
}

// ByItag returns the format with the given itag, or nil.
func (l FormatList) ByItag(itag int) *Format {
	for i := range l {
		if l[i].Itag == itag {
			return &l[i]
		}
	}
	return nil
}

// Best returns the highest-quality format in the list, or nil if empty.
// Video formats are ranked by height, fps, then bitrate; audio by bitrate.
func (l FormatList) Best() *Format {
	if len(l) == 0 {
		return nil
	}
	s := append(FormatList(nil), l...)
	sort.SliceStable(s, func(i, j int) bool {
		a, b := &s[i], &s[j]
		if a.Height != b.Height {
			return a.Height > b.Height
		}
		if a.FPS != b.FPS {
			return a.FPS > b.FPS
		}
		return a.Bitrate > b.Bitrate
	})
	return &s[0]
}

// ---- parsing helpers ----

var (
	videoCodecPrefixes = []string{"avc1", "avc3", "vp8", "vp9", "vp09", "av01", "hev1", "hvc1", "theora"}
	audioCodecPrefixes = []string{"mp4a", "opus", "vorbis", "ac-3", "ec-3", "flac", "mp3"}
)

// parseMime splits `video/mp4; codecs="avc1.64001F, mp4a.40.2"` into container and codecs.
func parseMime(raw string) (container, video, audio string) {
	mt, params, err := mime.ParseMediaType(raw)
	if err != nil {
		return
	}
	kind, sub, _ := strings.Cut(mt, "/")
	container = sub
	for _, c := range strings.Split(params["codecs"], ",") {
		c = strings.TrimSpace(c)
		switch {
		case hasAnyPrefix(c, videoCodecPrefixes):
			video = c
		case hasAnyPrefix(c, audioCodecPrefixes):
			audio = c
		}
	}
	// Fallback when codecs are missing.
	if video == "" && audio == "" {
		switch kind {
		case "video":
			video = "unknown"
		case "audio":
			audio = "unknown"
		}
	}
	return
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
