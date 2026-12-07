# yt-dlp-go

[![Go Reference](https://pkg.go.dev/badge/github.com/0x404Arch/yt-dlp-go.svg)](https://pkg.go.dev/github.com/0x404Arch/yt-dlp-go)

A native Go library that extracts YouTube video metadata and stream
information. **Standard library only** — no Python, no `yt-dlp` binary, no
third-party modules.

## Install

```sh
go get github.com/0x404Arch/yt-dlp-go
go install github.com/0x404Arch/yt-dlp-go/cmd/yt-dlp-go@latest   # optional CLI
```

## Usage

```go
c := ytdlp.New()
v, err := c.GetVideo(ctx, "https://youtu.be/dQw4w9WgXcQ")
if err != nil { log.Fatal(err) }

fmt.Println(v.Title, v.Author, v.Duration)

best := v.Formats.Muxed().Downloadable().Best()      // audio+video in one file
audio := v.Formats.AudioOnly().Downloadable().Best() // highest-bitrate audio
hd := v.Formats.VideoOnly().MaxHeight(1080).Best()   // cap resolution

f, _ := os.Create("video." + best.Container)
defer f.Close()
_, err = c.Download(ctx, best, f)
```

Errors are typed: `*ytdlp.PlayabilityError` (private / age-gated / bot check),
`*ytdlp.HTTPError`, `ytdlp.ErrNoFormats`, `ytdlp.ErrCiphered`. When every
client fails, the error is an `errors.Join` of each client's failure, so use
`errors.As`.

## How it works

The library POSTs to YouTube's InnerTube `/player` endpoint impersonating
first-party clients (iOS, Android VR, TV) that return plain stream URLs. Clients
are tried in order until one yields downloadable formats. Downloads use ranged
requests with the same User-Agent as the extracting client.

## Limitations (please read)

- **Reverse-engineered, unofficial API.** Client versions and behaviour change;
  expect to bump `ClientProfile` versions periodically. You can override them at
  runtime with `ytdlp.WithClients`.
- **No signature / `n`-parameter deciphering yet.** Web-player formats that only
  provide a `signatureCipher` are reported with `Format.Ciphered == true` and
  can't be downloaded. Implementing this needs a JS interpreter for the player
  code (the hard part of yt-dlp).
- **No PO-token support yet.** YouTube may demand proof-of-origin tokens for
  some clients/videos; these show up as `PlayabilityError` or HTTP 403s.
- No playlists/search/comments/live-DASH muxing. Merging separate audio+video
  streams is left to the caller (e.g. ffmpeg).

## Legal

Not affiliated with YouTube or Google. Downloading content may violate
YouTube's Terms of Service or copyright law depending on what and why. You are
responsible for how you use this software.

## License

This project is licensed under the [MIT LICENSE](LICENSE)

---