package medpl

import (
	"errors"
	"fmt"

	vlc "github.com/adrg/libvlc-go/v3"
)

type Player struct {
	ListPlayer *vlc.ListPlayer
	MediaList  *vlc.MediaList
}

// creates a new media player, allowing options.
// previously arguments `"--no-video", "--quiet"` were hard coded to this
// but now it allows you to set any args, though this will still be developed
// under the "audio only" area
func NewPlayer(name string, opts ...string) (*Player, error) {
	// "--no-video", "--quiet"
	if err := vlc.Init(opts...); err != nil {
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

// parses the url's media data and stores it in the [vlc.Media]'s metadata
// so it can be used to set the dbus metadata later on rather than manually
// having to store this data
//  // NOTE: this does NOT play the media, you have to manually do that
//  // after each media is parsed
func (p *Player) ParseUrls(urls []string) ([]*vlc.Media, error) {
	mediaList := []*vlc.Media{}

	for _, url := range urls {
		media, err := vlc.NewMediaFromURL(url)
		if err != nil {
			return nil, fmt.Errorf("failed to create media from parseUrls %w", err)
		}
		if err = media.ParseWithOptions(-1, vlc.MediaParseNetwork); err != nil {
			return nil, fmt.Errorf("failed to parse media via network from parseUrls %w", err)
		}
		if err = p.MediaList.AddMedia(media); err != nil {
			return nil, fmt.Errorf("failed to add media from parseUrls to mediaList %w", err)
		}

		mediaList = append(mediaList, media)
	}

	return mediaList, nil
}

func (p *Player) ParseUrl(url string) (*vlc.Media, error) {
	media, err := vlc.NewMediaFromURL(url)
	if err != nil {
		return nil, fmt.Errorf("failed to create media from parseUrl %w", err)
	}
	if err = media.ParseWithOptions(-1, vlc.MediaParseNetwork); err != nil {
		return nil, fmt.Errorf("failed to parse media via network from parseUrl %w", err)
	}
	if err = p.MediaList.AddMedia(media); err != nil {
		return nil, fmt.Errorf("failed to add media from parseUrl to mediaList %w", err)
	}

	return media, nil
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

// parses the paths' media data and stores it in the [vlc.Media]'s metadata
// so it can be used to set the dbus metadata later on rather than manually
// having to store this data
//  // NOTE: this does NOT play the media, you have to manually do that
//  // after each media is parsed
func (p *Player) ParsePaths(paths []string) ([]*vlc.Media, error) {
	mediaList := []*vlc.Media{}

	for _, path := range paths {
		media, err := vlc.NewMediaFromPath(path)
		if err != nil {
			return nil, fmt.Errorf("failed to create media from parsePaths %w", err)
		}
		if err = media.ParseWithOptions(-1, vlc.MediaParseLocal, vlc.MediaParseNetwork); err != nil {
			return nil, fmt.Errorf("failed to parse media via local/network from parsePaths %w", err)
		}
		if err = p.MediaList.AddMedia(media); err != nil {
			return nil, fmt.Errorf("failed to add media from parsePaths to mediaList %w", err)
		}

		mediaList = append(mediaList, media)
	}

	return mediaList, nil
}

// parses the path's media data and stores it in the [vlc.Media]'s metadata
// so it can be used to set the dbus metadata later on rather than manually
// having to store this data
//  // NOTE: this does NOT play the media, you have to manually do that
//  // after each media is parsed
func (p *Player) ParsePath(path string) (*vlc.Media, error) {
	media, err := vlc.NewMediaFromPath(path)
	if err != nil {
		return nil, fmt.Errorf("failed to create media from path %w", err)
	}
	if err = media.ParseWithOptions(-1, vlc.MediaParseLocal, vlc.MediaParseNetwork); err != nil {
		return nil, fmt.Errorf("failed to parse media from path %w", err)
	}
	if err = p.MediaList.AddMedia(media); err != nil {
		return nil, fmt.Errorf("failed to add media from parsePath %w", err)
	}

	return media, nil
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

// returns the currently playing media (or error)
func (p *Player) GetMedia() (*vlc.Media, error) {
	player, err := p.GetPlayer()
	if err != nil {
		return nil, err
	}

	media, err := player.Media()
	if err != nil {
		return nil, err
	}

	return media, nil
}

// gets the currently playing [vlc.Media]'s index in the [vlc.MediaList] list
//  // NOTE: if there is no media playing, this will error
func (p *Player) GetMediaIdx() (int, error) {
	if !p.IsPlaying() {
		return -1, errors.New("not currently playing any media")
	}
	media, err := p.GetMedia()
	if err != nil {
		return -1, err
	}

	idx, err := p.MediaList.IndexOfMedia(media)
	if err != nil {
		return -1, err
	}

	return idx, nil
}

// returns the index of the specified [vlc.Media]
// from the [vlc.MediaList] list
func (p *Player) IndexOf(media *vlc.Media) (int, error) {
	idx, err := p.MediaList.IndexOfMedia(media)
	if err != nil {
		return -1, err
	}

	return idx, nil
}

// gets the [vlc.EventManager] from the current [Player.ListPlayer]
func (p *Player) GetEventManager() (*vlc.EventManager, error) {
	manager, err := p.ListPlayer.EventManager()
	if err != nil {
		return nil, err
	}

	return manager, err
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
