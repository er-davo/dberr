package dberr

import "sync"

type Driver interface {
	Wrap(err error) error
}

var (
	driverMu sync.RWMutex
	driver   Driver
)

// Wrap classifies err using the registered driver adapter.
//
// Wrap(nil) returns nil. If no adapter has been registered — that is, no
// adapter package (for example github.com/er-davo/dberr/pgx) has been
// imported — err is returned unchanged.
//
// Wrap is safe for concurrent use.
func Wrap(err error) error {
	if err == nil {
		return nil
	}

	driverMu.RLock()
	d := driver
	driverMu.RUnlock()

	if d == nil {
		return err
	}

	return d.Wrap(err)
}

// Register installs d as the active driver adapter.
//
// Register is intended to be called from an adapter's init function.
// Registering a new driver replaces the previously registered one, so an
// application should import adapters for only one database system.
// Register is safe for concurrent use, but drivers should still be
// registered during package initialization.
func Register(d Driver) {
	if d == nil {
		panic("dberr: Register driver is nil")
	}

	driverMu.Lock()
	driver = d
	driverMu.Unlock()
}
