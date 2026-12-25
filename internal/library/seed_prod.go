//go:build !dev

package library

func (l Library) LoadDevData() error {
	return nil
}
