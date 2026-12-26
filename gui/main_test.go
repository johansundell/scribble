package gui_test

import (
	"os"
	"testing"
	"time"

	"github.com/johansundell/scribble/gui"
)

// TestMain keeps the Copy buttons' real timer out of the tests (#314).
// Fyne's test driver runs fyne.Do on the timer's own goroutine, so a timer
// left by one test would race with a later one. Tests that need the reset
// install their own with SetAfterFuncForTest.
func TestMain(m *testing.M) {
	gui.SetAfterFuncForTest(func(time.Duration, func()) func() bool {
		return func() bool { return true }
	})
	os.Exit(m.Run())
}
