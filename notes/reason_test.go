package notes

import "testing"

func TestReasonLabel(t *testing.T) {
	for reason, want := range map[string]string{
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
		"something-new":      "something-new",
	} {
		if got := ReasonLabel(reason); got != want {
			t.Errorf("ReasonLabel(%q) = %q, want %q", reason, got, want)
		}
	}
}
