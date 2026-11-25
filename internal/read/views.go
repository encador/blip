// The read views (DESIGN §7, job 0063 task 1) — stub: every view but
// the default answers not_implemented, so the frozen view cases fail
// for the intended reason until the worker implements them.
package read

// ViewKind selects one of the read views onto the document model.
type ViewKind int

const (
	ViewDefault ViewKind = iota
	ViewOutline
	ViewSection
	ViewFor
	ViewLinks
)

// View is one read invocation's view selection (DESIGN §7): the kind,
// the repeatable --section values in argument order, and the --for
// query.
type View struct {
	Kind     ViewKind
	Sections []string
	ForQuery string
}

// ExtractView is Extract with a view selection. The default view is
// byte-identical to Extract (pinned); every other view is not
// implemented yet.
func ExtractView(rawURL string, fr *FetchResult, v View, maxChars int) (*Document, error) {
	if v.Kind == ViewDefault {
		return Extract(rawURL, fr, maxChars)
	}
	return nil, &Error{Code: "not_implemented", Message: "read views are not implemented"}
}
