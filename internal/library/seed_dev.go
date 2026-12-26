//go:build dev

package library

import (
	_ "embed"
)

//go:embed testdata/video_unavailable.sql
var devSeedVideoUnavailableSQL string

//go:embed testdata/video_unwanted.sql
var devSeedVideoUnwantedSQL string

//go:embed testdata/video_wanted.sql
var devSeedVideoWantedSQL string

//go:embed testdata/channel_unavailable.sql
var devSeedChannelUnavailableSQL string

func (l Library) LoadDevData() error {
	_, err := l.Db.Exec(devSeedVideoUnavailableSQL)
	if err != nil {
		return err
	}

	_, err = l.Db.Exec(devSeedVideoUnwantedSQL)
	if err != nil {
		return err
	}

	_, err = l.Db.Exec(devSeedVideoWantedSQL)
	if err != nil {
		return err
	}

	_, err = l.Db.Exec(devSeedChannelUnavailableSQL)
	if err != nil {
		return err
	}

	return nil
}
