// Package styles lists the styles that the web app's Settings dialog and the
// desktop app's Appearance dialog both offer (#270, #280, #338). The web app's
// looks are in assets/css/styles.css, the desktop app's in gui/palette.go.
package styles

// Style is a style's ID, which is what gets saved and its data-style in
// styles.css, and the name the dialogs show.
type Style struct{ ID, Name string }

// All are the styles, in the dialogs' order. The first is the default.
var All = []Style{
	{"scribble", "Scribble"},
	{"rose", "Rose"},
	{"bubblegum", "Bubblegum"},
	{"lavender", "Lavender"},
	{"ocean", "Ocean"},
	{"forest", "Forest"},
	{"mint", "Mint"},
	{"sunset", "Sunset"},
	{"honey", "Honey"},
	{"paper", "Paper"},
	{"newsprint", "Newsprint"},
	{"terminal", "Terminal"},
	{"nordic", "Nordic"},
	{"coffee", "Coffee"},
	{"contrast", "High contrast"},
}

// IDs are the IDs of All.
func IDs() []string {
	ids := make([]string, len(All))
	for i, s := range All {
		ids[i] = s.ID
	}
	return ids
}
