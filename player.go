package medpl

import (
	"fmt"

	vlc "github.com/adrg/libvlc-go/v3"
)

type Player struct {
	ListPlayer *vlc.ListPlayer
	MediaList  *vlc.MediaList
}

func NewPlayer(name string) (*Player, error) {
	if err := vlc.Init("--no-video", "--quiet"); err != nil {
		return nil, err
	}
	if err := vlc.SetAppName(name, "Mozilla/5.0 (" + name + ")"); err != nil {
		// "silently" error ?
		fmt.Println("failed to set app name", err)
	}

	listPlayer, err := vlc.NewListPlayer()
	if err != nil {
		return nil, fmt.Errorf("failed to create new list player %w", err)
	}

	player, err := listPlayer.Player()
	if err != nil {
		return nil, fmt.Errorf("failed to retreive underlying player %w", err)
	}

	if err = player.SetRole(vlc.PlayerRoleMusic); err != nil {
		return nil, fmt.Errorf("failed to set underlying player role %w", err)
	}

	mediaList, err := vlc.NewMediaList()
	if err != nil {
		return nil, fmt.Errorf("failed to create new media list %w", err)
	}

	if err = listPlayer.SetMediaList(mediaList); err != nil {
		return nil, fmt.Errorf("failed to set media list %w", err)
	}

	return &Player{
		ListPlayer: listPlayer,
		MediaList:  mediaList,
	}, nil
}

func (p *Player) StreamUrls(urls []string) error {
	for _, url := range urls {
		if err := p.MediaList.AddMediaFromURL(url); err != nil {
			return fmt.Errorf("failed to add media from url %w", err)
		}
	}

	if err := p.Play(); err != nil {
		return fmt.Errorf("failed to play media list %w", err)
	}

	return nil
}

func (p *Player) StreamPaths(paths []string) error {
	for _, path := range paths {
		if err := p.MediaList.AddMediaFromPath(path); err != nil {
			return fmt.Errorf("failed to add media from path %w", err)
		}
	}

	if err := p.Play(); err != nil {
		return fmt.Errorf("failed to play media list %w", err)
	}

	return nil
}

func (p *Player) Play() error {
	return p.ListPlayer.Play()
}

func (p *Player) Pause() error {
	return p.ListPlayer.SetPause(true)
}

func (p *Player) TogglePause() error {
	return p.ListPlayer.TogglePause()
}

func (p *Player) IsPlaying() bool {
	return p.ListPlayer.IsPlaying()
}

func (p *Player) GetPlayer() (*vlc.Player, error) {
	return p.ListPlayer.Player()
}

func (p *Player) ReleaseMedia() error {
	p.ListPlayer.Stop()
	return p.ListPlayer.MediaList().Release()
}

func (p *Player) Close() {
	p.ReleaseMedia()
	p.ListPlayer.Release()
	vlc.Release()
}
