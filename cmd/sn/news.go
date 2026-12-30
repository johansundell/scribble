package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/news"
)

// cmdNews shows the news that the server's instances share (#347), sets it
// to the text in args, or removes it with --clear.
func cmdNews(ctx context.Context, c *client.Client, w io.Writer, args []string) error {
	fs := flag.NewFlagSet("news", flag.ContinueOnError)
	clear := fs.Bool("clear", false, "remove the news")
	args, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	switch {
	case *clear && len(args) > 0:
		return fmt.Errorf("usage: sn news [<text...> | --clear]")
	case *clear:
		if err := c.ClearNews(ctx); err != nil {
			return explainNews(err)
		}
		fmt.Fprintln(w, "removed the news")
		return nil
	case len(args) > 0:
		it, err := c.SetNews(ctx, strings.Join(args, " "))
		if err != nil {
			return explainNews(err)
		}
		fmt.Fprintln(w, newsLine(it))
		return nil
	}
	it, err := c.News(ctx)
	if err != nil {
		return explainNews(err)
	}
	if it == nil {
		fmt.Fprintln(w, "no news")
		return nil
	}
	fmt.Fprintln(w, newsLine(it))
	return nil
}

// newsLine is the news with who posted it, if known, and when, in local time.
func newsLine(it *news.Item) string {
	by := it.Time.Local().Format("2006-01-02 15:04")
	if it.Name != "" {
		by = it.Name + ", " + by
	}
	return it.Text + " · " + by
}

// explainNews gives the server's own words for a refused text, and for a
// server without news.
func explainNews(err error) error {
	var e *client.Error
	if errors.As(err, &e) && (e.Status == http.StatusBadRequest || e.Status == http.StatusNotImplemented) {
		return errors.New(e.Message)
	}
	return err
}
