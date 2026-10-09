package dberr

import (
	"errors"
	"testing"
)

type stubDriver struct {
	marker error
}

func (d *stubDriver) Wrap(err error) error {
	return errors.Join(d.marker, err)
}

func TestRegisterInstallsDriver(t *testing.T) {
	t.Cleanup(func() { driver = nil })

	marker := errors.New("stub driver classification")
	Register(&stubDriver{marker: marker})

	original := errors.New("database error")
	if !errors.Is(Wrap(original), marker) {
		t.Fatal("expected Wrap to use the registered driver")
	}
}

func TestRegisterReplacesDriver(t *testing.T) {
	t.Cleanup(func() { driver = nil })

	first := errors.New("first driver")
	second := errors.New("second driver")

	Register(&stubDriver{marker: first})
	Register(&stubDriver{marker: second})

	original := errors.New("database error")
	wrapped := Wrap(original)

	if errors.Is(wrapped, first) {
		t.Fatal("expected previous driver to be replaced")
	}
	if !errors.Is(wrapped, second) {
		t.Fatal("expected latest registered driver to be used")
	}
}
