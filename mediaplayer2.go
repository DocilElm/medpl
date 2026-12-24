package medpl

import (
	"errors"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

type MetadataMap map[string]interface{}

type MediaPlayer2 struct {
	dbus   *DbusInstance
	player *Player
}

func (m *MediaPlayer2) properties() map[string]*prop.Prop {
	return map[string]*prop.Prop{
		"CanQuit":      newProp(false, nil),
		"CanRaise":     newProp(false, nil),
		"HasTrackList": newProp(false, nil),
		"Identity":     newProp("medpl", nil),
		"SupportedUriSchemes": newProp([]string{}, nil),
		"SupportedMimeTypes":  newProp([]string{}, nil),
	}
}

func (m *MediaPlayer2) playerProps() map[string]*prop.Prop {
	return map[string]*prop.Prop{
		"PlaybackStatus": newProp("Playing", nil),
		"Rate":           newProp(1.0, notImplemented),
		"Metadata":       newProp(MetadataMap{}, nil),
		"Volume":         newProp(float64(100), nil),
		"Position":       newProp(int64(0), nil),
		"MinimumRate":    newProp(1.0, nil),
		"MaximumRate":    newProp(1.0, nil),
		"CanGoNext":      newProp(true, nil),
		"CanGoPrevious":  newProp(true, nil),
		"CanPlay":        newProp(true, nil),
		"CanPause":       newProp(true, nil),
		"CanSeek":        newProp(false, nil),
		"CanControl":     newProp(true, nil),
	}
}

func (m *MediaPlayer2) Play() *dbus.Error {
	err := m.dbus.props.Set("org.mpris.MediaPlayer2.Player", "PlaybackStatus", dbus.MakeVariant("Playing"))
	if err != nil {
		return err
	}

	m.player.Play()
	return nil
}

func (m *MediaPlayer2) Pause() *dbus.Error {
	err := m.dbus.props.Set("org.mpris.MediaPlayer2.Player", "PlaybackStatus", dbus.MakeVariant("Paused"))
	if err != nil {
		return err
	}

	m.player.Pause()
	return nil
}

func (m *MediaPlayer2) PlayPause() *dbus.Error {
	state, err := m.dbus.props.Get("org.mpris.MediaPlayer2.Player", "PlaybackStatus")
	if err != nil {
		return err
	}

	if state.String() == "\"Playing\"" {
		m.player.Pause()
	} else {
		m.player.Play()
	}

	return nil
}

func (m *MediaPlayer2) Next() *dbus.Error {
	// TODO: set metadata
	if err := m.player.ListPlayer.PlayNext(); err != nil {
		return dbus.MakeFailedError(err)
	}

	return nil
}

func (m *MediaPlayer2) Previous() *dbus.Error {
	// TODO: set metadata
	player, err := m.player.GetPlayer()
	if err == nil {
		mediaPos, err := player.MediaTime()
		if err == nil && mediaPos > 2000 {
			player.SetMediaPosition(0)
			return nil
		}
	}
	if err = m.player.ListPlayer.PlayPrevious(); err != nil {
		return dbus.MakeFailedError(err)
	}

	return nil
}

func (m *MediaPlayer2) SetPosition(trackId string, pos int) *dbus.Error {
	player, err := m.player.GetPlayer()
	if err != nil {
		return dbus.MakeFailedError(err)
	}
	mediaLength, err := player.MediaLength()
	if err != nil {
		return dbus.MakeFailedError(err)
	}

	flen := float32(mediaLength)
	fpos := float32(pos)

	if err = player.SetMediaPosition(fpos / (flen * 1000)); err != nil {
		return dbus.MakeFailedError(err)
	}

	return nil
}

func notImplemented(c *prop.Change) *dbus.Error {
	return dbus.MakeFailedError(errors.New("not implemented"))
}

func newProp(value interface{}, cb func(*prop.Change) *dbus.Error) *prop.Prop {
	return &prop.Prop{
		Value:    value,
		Writable: true,
		Emit:     prop.EmitTrue,
		Callback: cb,
	}
}
