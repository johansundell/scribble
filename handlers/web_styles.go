package handlers

// webStyle is a style of the web app (#270). ID is its data-style in
// styles.css and what the browser saves; Name is what the dialog shows.
type webStyle struct{ ID, Name string }

// webStyles are the styles in the Appearance dialog, in its order. The first
// is the default.
var webStyles = []webStyle{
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

// styleIDs are the IDs of webStyles, for look.html's script.
func styleIDs() []string {
	ids := make([]string, len(webStyles))
	for i, s := range webStyles {
		ids[i] = s.ID
	}
	return ids
}
