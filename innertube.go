package ytdlp

import (
	"strconv"
	"strings"
	"time"
)

// ClientProfile describes a first-party YouTube client to impersonate.
// Versions go stale; override them with WithClients if YouTube starts
// rejecting the defaults.
type ClientProfile struct {
	Name        string // InnerTube clientName, e.g. "IOS"
	Version     string // clientVersion
	NameID      string // numeric X-YouTube-Client-Name
	UserAgent   string
	DeviceModel string
	OSName      string
	OSVersion   string
	AndroidSDK  int
}

// Built-in profiles. They are tried in order by default.
var (
	ClientIOS = ClientProfile{
		Name:        "IOS",
		Version:     "20.10.4",
		NameID:      "5",
		UserAgent:   "com.google.ios.youtube/20.10.4 (iPhone16,2; U; CPU iOS 18_3_2 like Mac OS X;)",
		DeviceModel: "iPhone16,2",
		OSName:      "iPhone",
		OSVersion:   "18.3.2.22D82",
	}
	ClientAndroidVR = ClientProfile{
		Name:        "ANDROID_VR",
		Version:     "1.62.27",
		NameID:      "28",
		UserAgent:   "com.google.android.apps.youtube.vr.oculus/1.62.27 (Linux; U; Android 12L; eureka-user Build/SQ3A.220605.009.A1) gzip",
		DeviceModel: "Quest 3",
		OSName:      "Android",
		OSVersion:   "12L",
		AndroidSDK:  32,
	}
	ClientTV = ClientProfile{
		Name:      "TVHTML5",
		Version:   "7.20250219.14.00",
		NameID:    "7",
		UserAgent: "Mozilla/5.0 (ChromiumStylePlatform) Cobalt/Version",
	}
)

// DefaultClients is the order in which clients are tried.
var DefaultClients = []ClientProfile{ClientIOS, ClientAndroidVR, ClientTV}

func (p ClientProfile) requestBody(videoID, hl, gl string) map[string]any {
	client := map[string]any{
		"clientName":    p.Name,
		"clientVersion": p.Version,
		"hl":            hl,
		"gl":            gl,
	}
	if p.DeviceModel != "" {
		client["deviceModel"] = p.DeviceModel
	}
	if p.OSName != "" {
		client["osName"] = p.OSName
		client["osVersion"] = p.OSVersion
	}
	if p.AndroidSDK != 0 {
		client["androidSdkVersion"] = p.AndroidSDK
	}
	return map[string]any{
		"context":        map[string]any{"client": client},
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
		"playbackContext": map[string]any{
			"contentPlaybackContext": map[string]any{"html5Preference": "HTML5_PREF_WANTS"},
		},
	}
}

// ---- raw response ----

type playerResponse struct {
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
	StreamingData struct {
		ExpiresInSeconds string      `json:"expiresInSeconds"`
		Formats          []rawFormat `json:"formats"`
		AdaptiveFormats  []rawFormat `json:"adaptiveFormats"`
		HLSManifestURL   string      `json:"hlsManifestUrl"`
		DASHManifestURL  string      `json:"dashManifestUrl"`
	} `json:"streamingData"`
	VideoDetails struct {
		VideoID          string   `json:"videoId"`
		Title            string   `json:"title"`
		LengthSeconds    string   `json:"lengthSeconds"`
		Keywords         []string `json:"keywords"`
		ChannelID        string   `json:"channelId"`
		ShortDescription string   `json:"shortDescription"`
		ViewCount        string   `json:"viewCount"`
		Author           string   `json:"author"`
		IsLiveContent    bool     `json:"isLiveContent"`
		IsLive           bool     `json:"isLive"`
		Thumbnail        struct {
			Thumbnails []Thumbnail `json:"thumbnails"`
		} `json:"thumbnail"`
	} `json:"videoDetails"`
	Microformat struct {
		PlayerMicroformatRenderer struct {
			Category    string `json:"category"`
			PublishDate string `json:"publishDate"`
			UploadDate  string `json:"uploadDate"`
		} `json:"playerMicroformatRenderer"`
	} `json:"microformat"`
	Captions struct {
		Renderer struct {
			CaptionTracks []struct {
				BaseURL string `json:"baseUrl"`
				Name    struct {
					SimpleText string `json:"simpleText"`
				} `json:"name"`
				LanguageCode string `json:"languageCode"`
				Kind         string `json:"kind"`
			} `json:"captionTracks"`
		} `json:"playerCaptionsTracklistRenderer"`
	} `json:"captions"`
}

type rawFormat struct {
	Itag             int    `json:"itag"`
	URL              string `json:"url"`
	SignatureCipher  string `json:"signatureCipher"`
	Cipher           string `json:"cipher"`
	MimeType         string `json:"mimeType"`
	Bitrate          int    `json:"bitrate"`
	AverageBitrate   int    `json:"averageBitrate"`
	Width            int    `json:"width"`
	Height           int    `json:"height"`
	FPS              int    `json:"fps"`
	QualityLabel     string `json:"qualityLabel"`
	ContentLength    string `json:"contentLength"`
	ApproxDurationMs string `json:"approxDurationMs"`
	AudioQuality     string `json:"audioQuality"`
	AudioSampleRate  string `json:"audioSampleRate"`
	AudioChannels    int    `json:"audioChannels"`
}

func (r *playerResponse) toVideo(client ClientProfile) *Video {
	d := r.VideoDetails
	mf := r.Microformat.PlayerMicroformatRenderer
	v := &Video{
		ID:              d.VideoID,
		Title:           d.Title,
		Description:     d.ShortDescription,
		Author:          d.Author,
		ChannelID:       d.ChannelID,
		Duration:        time.Duration(atoi64(d.LengthSeconds)) * time.Second,
		ViewCount:       atoi64(d.ViewCount),
		Keywords:        d.Keywords,
		Category:        mf.Category,
		UploadDate:      mf.UploadDate,
		PublishDate:     mf.PublishDate,
		IsLive:          d.IsLive,
		IsLiveContent:   d.IsLiveContent,
		Thumbnails:      d.Thumbnail.Thumbnails,
		HLSManifestURL:  r.StreamingData.HLSManifestURL,
		DASHManifestURL: r.StreamingData.DASHManifestURL,
		ExtractedWith:   client.Name,
	}
	if s := atoi64(r.StreamingData.ExpiresInSeconds); s > 0 {
		v.StreamExpiresAt = time.Now().Add(time.Duration(s) * time.Second)
	}
	for _, raw := range r.StreamingData.Formats {
		v.Formats = append(v.Formats, raw.toFormat(client.UserAgent))
	}
	for _, raw := range r.StreamingData.AdaptiveFormats {
		v.Formats = append(v.Formats, raw.toFormat(client.UserAgent))
	}
	for _, t := range r.Captions.Renderer.CaptionTracks {
		v.Captions = append(v.Captions, CaptionTrack{
			Name:          t.Name.SimpleText,
			LanguageCode:  t.LanguageCode,
			URL:           t.BaseURL,
			AutoGenerated: t.Kind == "asr",
		})
	}
	return v
}

func (r rawFormat) toFormat(ua string) Format {
	container, vc, ac := parseMime(r.MimeType)
	f := Format{
		Itag:           r.Itag,
		URL:            r.URL,
		MimeType:       r.MimeType,
		Container:      container,
		VideoCodec:     vc,
		AudioCodec:     ac,
		Bitrate:        r.Bitrate,
		AverageBitrate: r.AverageBitrate,
		Width:          r.Width,
		Height:         r.Height,
		FPS:            r.FPS,
		QualityLabel:   r.QualityLabel,
		AudioQuality:   r.AudioQuality,
		AudioSampleHz:  int(atoi64(r.AudioSampleRate)),
		AudioChannels:  r.AudioChannels,
		ContentLength:  atoi64(r.ContentLength),
		Duration:       time.Duration(atoi64(r.ApproxDurationMs)) * time.Millisecond,
		Ciphered:       r.URL == "" && (r.SignatureCipher != "" || r.Cipher != ""),
		userAgent:      ua,
	}
	// Plain "video/mp4" formats on YouTube with no height are audio-less storyboards; ignore silently.
	return f
}

func atoi64(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}
