package main

import (
	"fmt"
	"log"

	"github.com/DocilElm/medpl"
)

func main() {
	player, err := medpl.NewPlayer("example")
	if err != nil {
		log.Panic(err)
	}
	defer player.Close()

	dbusIns, err := medpl.CreateDbusInstance(player, "example")
	if err != nil {
		log.Panic(err)
	}
	defer dbusIns.Close()

	// not really sure how to get the track data here
	// so im just going to make a fake one
	err = dbusIns.SetMetadata(&medpl.TrackMetadata{
		TrackId:     "Track_1",
		Length:       412573000,
		ArtUrl:      "https://avatars.githubusercontent.com/u/65479309?v=4",
		Album:       "Example Album",
		AlbumArtist: []string{"Example"},
		Artist:      []string{"Example"},
		Created:      "2026",
		Title:        "Example Title",
	})
	if err != nil {
		fmt.Println("failed to set metadata", err)
	}

	// i just googled radio links and found this
	// <https://www.radiomast.io/reference-streams>
	// i have no idea what it is but it works for my example sooooo
	err = player.StreamUrls([]string{ "https://audio-edge-vqwx4.yyz.g.radiomast.io/ref-lossless-ogg-flac-stereo" })
	if err != nil {
		log.Panic(err)
	}

	select{}
}
