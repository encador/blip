package search

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const resultLimit = 10

func parseLite(body []byte) ([]Result, error) {
	invalid := &Error{Kind: KindInvalidResponse, Reason: "DuckDuckGo Lite returned an unrecognized or unusable page"}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, invalid
	}
	results := make([]Result, 0, resultLimit)
	candidates := false
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.DataAtom == atom.Form && attribute(n, "id") == "challenge-form" || hasClass(n, "anomaly-modal__modal") {
			return nil, &Error{Kind: KindInvalidResponse, Reason: "DuckDuckGo Lite returned a challenge page"}
		}
		if n.DataAtom != atom.A || !hasClass(n, "result-link") {
			continue
		}
		for row := range n.Ancestors() {
			if row.DataAtom != atom.Tr {
				continue
			}
			candidates = true
			if len(results) < resultLimit && visible(n) {
				if dest := resultURL(attribute(n, "href")); dest != "" {
					title, titleCut := cleanText(visibleText(n))
					snippet, snippetCut := cleanText(rowSnippet(row))
					results = append(results, Result{Title: title, URL: dest, Snippet: snippet, Truncated: titleCut || snippetCut})
				}
			}
			break
		}
	}
	if len(results) > 0 {
		return results, nil
	}
	if !candidates {
		for n := range doc.Descendants() {
			if hasClass(n, "no-results__message") && visible(n) {
				text := strings.Join(strings.Fields(visibleText(n)), " ")
				if strings.HasPrefix(text, "No results found for ") {
					return results, nil
				}
			}
		}
	}
	return nil, invalid
}

// Lite puts the snippet in the very next row. Do not scan through display
// URLs, separators or another result in search of a later snippet.
func rowSnippet(row *html.Node) string {
	next := row.NextSibling
	for next != nil && next.Type != html.ElementNode {
		next = next.NextSibling
	}
	if next == nil || next.DataAtom != atom.Tr || hidden(next) {
		return ""
	}
	for cell := range next.ChildNodes() {
		if cell.DataAtom == atom.Td && hasClass(cell, "result-snippet") {
			return visibleText(cell)
		}
	}
	return ""
}

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	// HTML class tokens are separated by ASCII whitespace, unlike the
	// natural-language whitespace normalization for the empty message.
	for word := range strings.FieldsFuncSeq(attribute(n, "class"), func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == '\f'
	}) {
		if word == class {
			return true
		}
	}
	return false
}

func visible(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if hidden(n) {
			return false
		}
	}
	return true
}

func hidden(n *html.Node) bool {
	switch n.DataAtom {
	case atom.Head, atom.Script, atom.Style, atom.Template, atom.Noscript, atom.Input, atom.Textarea, atom.Select:
		return true
	}
	for _, a := range n.Attr {
		if a.Key == "hidden" && a.Namespace == "" {
			return true
		}
	}
	// Honor explicit inline hiding without evaluating stylesheets or scripts.
	for declaration := range strings.SplitSeq(strings.ToLower(attribute(n, "style")), ";") {
		prop, value, _ := strings.Cut(declaration, ":")
		value, _, _ = strings.Cut(value, "!")
		switch strings.TrimSpace(prop) {
		case "display":
			if strings.TrimSpace(value) == "none" {
				return true
			}
		case "visibility":
			if v := strings.TrimSpace(value); v == "hidden" || v == "collapse" {
				return true
			}
		}
	}
	return false
}

// html.Parse has already decoded entities. Collect only text, not another
// round of tokenization that would mistake literal markup for elements.
func visibleText(n *html.Node) string {
	var b strings.Builder
	var collect func(*html.Node)
	collect = func(n *html.Node) {
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
		case n.Type == html.ElementNode && !hidden(n):
			if n.DataAtom == atom.Br {
				b.WriteByte(' ')
			}
			for child := range n.ChildNodes() {
				collect(child)
			}
		}
	}
	collect(n)
	return b.String()
}
