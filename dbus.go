package medpl

import (
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

type DbusInstance struct {
	props *prop.Properties
	conn  *dbus.Conn
}

type TrackMetadata struct {
	TrackId      string
	Microseconds int
	ArtUrl       string
	Album        string
	AlbumArtist  []string
	Artist       []string
	Created      string
	Title        string
}

func CreateDbusInstance(player *Player, name string) (*DbusInstance, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session bus %w", err)
	}

	dbusIns := &DbusInstance{
		conn: conn,
	}
	mp2 := &MediaPlayer2{
		dbus:   dbusIns,
		player: player,
	}

	if err = conn.Export(mp2, "/org/mpris/MediaPlayer2", "org.mpris.MediaPlayer2.Player"); err != nil {
		return nil, fmt.Errorf("failed to export media player data %w", err)
	}

	dbusIns.props, err = prop.Export(conn, "/org/mpris/MediaPlayer2", map[string]map[string]*prop.Prop{
		"org.mpris.MediaPlayer2":        mp2.properties(),
		"org.mpris.MediaPlayer2.Player": mp2.playerProps(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to export media player props %w", err)
	}

	res, err := conn.RequestName("org.mpris.MediaPlayer2." + name, dbus.NameFlagReplaceExisting)
	if err != nil {
		return nil, fmt.Errorf("failed to request conn name %w", err)
	}
	if res != dbus.RequestNameReplyPrimaryOwner {
		return nil, fmt.Errorf("failed to request name, bus with name %s already exists", "org.mpris.MediaPlayer2." + name)
	}

	return dbusIns, nil
}

func (d *DbusInstance) SetMetadata(trackMetadata *TrackMetadata) error {
	meta := &MetadataMap{
		"mpris:trackid": dbus.ObjectPath("/org/mpris/MediaPlayer2/TrackList/" + trackMetadata.TrackId),
		"mpris:length":  trackMetadata.Microseconds,
		"mpris:artUrl":  trackMetadata.ArtUrl,

		"xesam:album":          trackMetadata.Album,
		"xesam:albumArtist":    trackMetadata.AlbumArtist,
		"xesam:artist":         trackMetadata.Artist,
		"xesam:contentCreated": trackMetadata.Created,
		"xesam:title":          trackMetadata.Title,
	}

	err := d.props.Set(
		"org.mpris.MediaPlayer2.Player",
		"Metadata",
		dbus.MakeVariant(*meta),
	)
	if err != nil {
		return err
	}

	return nil
}

func (d *DbusInstance) SetPosition(dur time.Duration) error {
	err := d.props.Set("org.mpris.MediaPlayer2.Player", "Position", dbus.MakeVariant(dur.Microseconds()))
	if err != nil {
		return err
	}
	if err := d.conn.Emit("/org/mpris/MediaPlayer2", "org.mpris.MediaPlayer2.Player.Seeked", dur.Microseconds()); err != nil {
		return err
	}

	return nil
}

func (d *DbusInstance) SetPlay() error {
	err := d.props.Set("org.mpris.MediaPlayer2.Player", "PlaybackStatus", dbus.MakeVariant("Playing"))
	if err != nil {
		return err
	}

	return nil
}

func (d *DbusInstance) SetPause() error {
	err := d.props.Set("org.mpris.MediaPlayer2.Player", "PlaybackStatus", dbus.MakeVariant("Paused"))
	if err != nil {
		return err
	}

	return nil
}

func (d *DbusInstance) Close() {
	d.conn.Close()
}
