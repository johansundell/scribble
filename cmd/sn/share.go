package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
)

const shareUsage = "usage: sn share <title> [--edit] [--expires 1h|1d|7d|30d|never | --stop]"

// shareTTLs are the expiries the server takes.
var shareTTLs = []string{"1h", "1d", "7d", "30d", "never"}

// shareLink is one of a note's two links, as sn share handles it.
type shareLink struct {
	name       string
	defaultTTL string // of a new link, as in the web app
	warning    string // printed after the expiry
	of         func(notes.Share) (url string, expires *time.Time)
	share      func(c *client.Client, ctx context.Context, id int64, ttl, style string) (notes.Share, error)
	unshare    func(c *client.Client, ctx context.Context, id int64) error
}

var (
	viewLink = shareLink{
		name: "view link", defaultTTL: "never",
		of:      func(sh notes.Share) (string, *time.Time) { return sh.URL, sh.ExpiresAt },
		share:   (*client.Client).ShareNote,
		unshare: (*client.Client).UnshareNote,
	}
	editLink = shareLink{
		name: "edit link", defaultTTL: "1d", warning: "anyone with the link can edit the note",
		of:      func(sh notes.Share) (string, *time.Time) { return sh.EditURL, sh.EditExpiresAt },
		share:   (*client.Client).ShareEditNote,
		unshare: (*client.Client).UnshareEditNote,
	}
)

// cmdShare prints a note's view link, or with --edit its edit link, making
// it if there is no working one (#355). --expires sets when it expires, and
// --stop stops it. Only the link goes to w, for pipes; the rest goes to info.
func cmdShare(ctx context.Context, c *client.Client, w, info io.Writer, args []string) error {
	fs := flag.NewFlagSet("share", flag.ContinueOnError)
	edit := fs.Bool("edit", false, "the edit link instead of the view link")
	stop := fs.Bool("stop", false, "stop the link")
	ttl := ""
	fs.Func("expires", "when the link expires", func(s string) error {
		if !slices.Contains(shareTTLs, s) {
			return errors.New("must be 1h, 1d, 7d, 30d or never")
		}
		ttl = s
		return nil
	})
	args, err := parseFlags(fs, args)
	if err != nil {
		return fmt.Errorf("%v (%s)", err, shareUsage)
	}
	if len(args) != 1 || *stop && ttl != "" {
		return errors.New(shareUsage)
	}
	link := viewLink
	if *edit {
		link = editLink
	}
	return withNote(ctx, c, args, 1, func(n *notes.Note, _ []string) error {
		var sh notes.Share
		if ttl == "" {
			// Sharing sets the expiry of a working link too, so look for
			// one first and leave it as it is.
			if sh, err = c.GetShare(ctx, n.ID); err != nil {
				return explain(err, n.Title)
			}
		}
		url, expires := link.of(sh)
		if *stop {
			// Also without a working link: while the server's web app is off
			// it shows none, but one made earlier would work again later.
			if err := link.unshare(c, ctx, n.ID); err != nil {
				return explain(err, n.Title)
			}
			if url == "" {
				fmt.Fprintf(info, "%q has no working %s\n", n.Title, link.name)
				return nil
			}
			fmt.Fprintf(info, "stopped the %s of %q\n", link.name, n.Title)
			return nil
		}
		if url == "" {
			if ttl == "" {
				ttl = link.defaultTTL
			}
			sh, err := link.share(c, ctx, n.ID, ttl, "")
			if client.IsSharingOff(err) {
				return errors.New("sharing is not available on this server")
			}
			if err != nil {
				return explain(err, n.Title)
			}
			url, expires = link.of(sh)
		}
		fmt.Fprintln(w, url)
		if expires == nil {
			fmt.Fprintln(info, "never expires")
		} else {
			fmt.Fprintf(info, "expires %s\n", expires.Local().Format(timeLayout))
		}
		if link.warning != "" {
			fmt.Fprintln(info, link.warning)
		}
		return nil
	})
}
