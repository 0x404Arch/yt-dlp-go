package ytdlp_test

import (
	"context"
	"fmt"

	ytdlp "github.com/0x404Arch/yt-dlp-go"
)

func ExampleParseVideoID() {
	id, _ := ytdlp.ParseVideoID("https://youtu.be/dQw4w9WgXcQ?t=10")
	fmt.Println(id)
	// Output: dQw4w9WgXcQ
}

func ExampleClient_GetVideo() {
	c := ytdlp.New()
	v, err := c.GetVideo(context.Background(), "dQw4w9WgXcQ")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(v.Title, v.Duration)
	if f := v.Formats.AudioOnly().Downloadable().Best(); f != nil {
		fmt.Println("best audio itag:", f.Itag)
	}
}
