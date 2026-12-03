//go:build !windows && !darwin

package relay

func runDesktopTray(store *Store) error { return nil }
