package main

import (
	_ "embed"
	"errors"
	"io"
	"strings"
)

// manPage is the man source, with @VERSION@ where the version goes (#264).
//
//go:embed sn.1
var manPage string

// cmdMan prints the man source, also on a terminal, so that the installer
// and pipes get the same text.
func cmdMan(w io.Writer, args []string) error {
	if len(args) > 0 {
		return errors.New("usage: sn man")
	}
	_, err := io.WriteString(w, strings.ReplaceAll(manPage, "@VERSION@", Version))
	return err
}
