//go:build !dev

package library

import (
	_ "embed"
)

//go:embed proddata/video_unavailable.sql
var prodSeedVideoUnavailableSQL string

//go:embed proddata/video_unwanted.sql
var prodSeedVideoUnwantedSQL string

//go:embed proddata/video_wanted.sql
var prodSeedVideoWantedSQL string

//go:embed proddata/channel_unavailable.sql
var prodSeedChannelUnavailableSQL string

func (l Library) LoadDevData() error {
	_, err := l.Db.Exec(prodSeedVideoUnavailableSQL)
	if err != nil {
		return err
	}

	_, err = l.Db.Exec(prodSeedVideoUnwantedSQL)
	if err != nil {
		return err
	}

	_, err = l.Db.Exec(prodSeedVideoWantedSQL)
	if err != nil {
		return err
	}

	_, err = l.Db.Exec(prodSeedChannelUnavailableSQL)
	if err != nil {
		return err
	}

	return nil
}
