package dberr_test

import (
	"errors"
	"testing"

	"github.com/er-davo/dberr"
)

func TestWrapNil(t *testing.T) {
	if got := dberr.Wrap(nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestWrapWithoutRegisteredDriver(t *testing.T) {
	original := errors.New("database error")

	got := dberr.Wrap(original)
	if got != original {
		t.Fatalf(
			"expected original error to be returned unchanged, got %v",
			got,
		)
	}
}

func TestRegisterNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic when registering nil driver")
		}
	}()

	dberr.Register(nil)
}
