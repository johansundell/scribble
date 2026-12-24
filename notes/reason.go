package notes

// reasonLabels are the words for a version's reason (ADR 7). A reason not
// listed is shown as it is.
var reasonLabels = map[string]string{
	"create":             "Created",
	"edit":               "Edited",
	"rename":             "Renamed",
	"link-rewrite":       "Links updated",
	"restore":            "Restored",
	"delete":             "Deleted",
	"undelete":           "Undeleted",
	"filemaker-conflict": "Sync conflict",
	"conflict-kept-app":  "Sync conflict",
	"share-edit":         "Edited via link",
	"autolink":           "Auto-linked",
}

// ReasonLabel is Version.Reason in words, as a note's history shows it.
func ReasonLabel(reason string) string {
	if l, ok := reasonLabels[reason]; ok {
		return l
	}
	return reason
}
