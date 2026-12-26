package check

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/darccio/zas"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	goldhtml "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
	"willnorris.com/go/microformats"
)

// These are existing public pages with supported facts. Deliberately do not
// walk CV or derive events for undated talks.
func validateSupportedPages(root, deploy string) error {
	for _, prefix := range []string{"", "en/"} {
		if err := validateSupportedLocale(root, deploy, prefix); err != nil {
			return err
		}
	}
	return nil
}

func validateSupportedLocale(root, deploy, prefix string) error {
	language := "ca"
	if prefix == "en/" {
		language = "en"
	}
	reviews := make(map[string]string)
	for _, slug := range []string{"now", "ai", "colophon", "feeds", "contact", "hello", "elsewhere", "languages", "sponsor", "uses", "defaults", "blogroll", "about", "projects"} {
		page := prefix + slug + "/"
		pageURL := homeURL + page
		file := page + "index.md"
		config, markdown, err := publicSourceParts(root, file)
		if err != nil {
			return err
		}
		data := zas.ZasData{Page: config, Path: "/" + page + "index.html", Site: zas.ZasSiteData{BaseURL: strings.TrimSuffix(homeURL, "/")}}
		updated, err := data.Updated()
		if err != nil || updated.IsZero() {
			return fmt.Errorf("%s: missing explicit source updated timestamp", slug)
		}
		reviews[pageURL] = updated.Format(time.DateOnly)
		// These two dated directory entries have their own page formats.
		if slug == "about" || slug == "projects" {
			continue
		}
		if config["entry"] != true {
			return fmt.Errorf("%s: supported dated slash page must retain entry metadata", slug)
		}
		expected, err := renderPublicSource(root, file, markdown)
		if err != nil {
			return err
		}
		doc, parsed, err := readPage(deploy, page+"index.html", pageURL)
		if err != nil {
			return err
		}
		if err := validateSlashEntry(doc, parsed, expected, data.Canonical(), updated, language); err != nil {
			return fmt.Errorf("%s: %w", slug, err)
		}
	}
	for _, spec := range []struct{ slug, childType string }{{"projects", "h-item"}, {"slashes", "h-entry"}, {"talks", "h-event"}} {
		page := prefix + spec.slug + "/"
		pageURL := homeURL + page
		_, expected, err := publicSource(root, page+"index.md")
		if err != nil {
			return err
		}
		base, _ := url.Parse(pageURL)
		source := microformats.ParseNode(expected, base)
		doc, output, err := readPage(deploy, page+"index.html", pageURL)
		if err != nil {
			return err
		}
		if spec.slug == "slashes" {
			if err := validateDirectoryDates(output, reviews); err != nil {
				return fmt.Errorf("%s: %w", page, err)
			}
		}
		if err := validateSupportedChildren(spec.slug, spec.childType, pageURL, expected, doc, source, output); err != nil {
			return fmt.Errorf("%s: %w", spec.slug, err)
		}
	}
	return nil
}

// Use the explicit public inventory above, never paths derived from directory links.
func validateDirectoryDates(directory *microformats.Data, reviews map[string]string) error {
	entries := itemsOfType(directory.Items, "h-entry")
	for page, date := range reviews {
		var entry *microformats.Microformat
		for _, candidate := range entries {
			if contains(propertyStrings(candidate, "url"), page) {
				entry = candidate
				break
			}
		}
		if entry == nil {
			return fmt.Errorf("missing dated entry for %s", page)
		}
		if err := property(entry, "updated", date); err != nil {
			return fmt.Errorf("%s: %w", page, err)
		}
	}
	return nil
}

func publicSourceParts(root, file string) (map[interface{}]interface{}, []byte, error) {
	input, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil, nil, err
	}
	return sourceConfig(input)
}

func publicSource(root, file string) (map[interface{}]interface{}, *html.Node, error) {
	config, markdown, err := publicSourceParts(root, file)
	if err != nil {
		return nil, nil, err
	}
	doc, err := renderPublicSource(root, file, markdown)
	return config, doc, err
}

func renderPublicSource(root, file string, markdown []byte) (*html.Node, error) {
	if bytes.Contains(markdown, []byte("{{")) {
		return nil, fmt.Errorf("%s: unsupported template action in validation source", file)
	}
	var body bytes.Buffer
	converter := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote), goldmark.WithRendererOptions(goldhtml.WithUnsafe()))
	if err := converter.Convert(markdown, &body); err != nil {
		return nil, err
	}
	doc, err := parseHTML(body.Bytes())
	if err != nil {
		return nil, err
	}
	for _, embed := range find(doc, func(n *html.Node) bool { return isTag(n, "embed") }) {
		// Contact has one literal, public HTML fragment. No scripts or templates
		// are executed, and no other private source may be read by this adapter.
		partial := ""
		switch file {
		case "contact/index.md":
			if attribute(embed, "src") == "../.zas/partials/contact.html" {
				partial = "contact.html"
			}
		case "en/contact/index.md":
			if attribute(embed, "src") == "../../.zas/partials/contact-en.html" {
				partial = "contact-en.html"
			}
		}
		if partial == "" || attribute(embed, "type") != "text/html" {
			return nil, fmt.Errorf("%s: unsupported public embed", file)
		}
		input, err := os.ReadFile(filepath.Join(root, ".zas", "partials", partial))
		if err != nil {
			return nil, err
		}
		fragment, err := parseHTML(input)
		if err != nil {
			return nil, err
		}
		body, err := uniqueNode(fragment, func(n *html.Node) bool { return isTag(n, "body") }, "embedded HTML body")
		if err != nil {
			return nil, err
		}
		for child := body.FirstChild; child != nil; {
			next := child.NextSibling
			body.RemoveChild(child)
			embed.Parent.InsertBefore(child, embed)
			child = next
		}
		embed.Parent.RemoveChild(embed)
	}
	return doc, nil
}

func validateSlashEntry(doc *html.Node, data *microformats.Data, expected *html.Node, canonical string, updated time.Time, language string) error {
	entries := itemsOfType(data.Items, "h-entry")
	if len(entries) != 1 {
		return fmt.Errorf("expected one h-entry, got %d", len(entries))
	}
	entry := entries[0]
	heading, err := uniqueNode(expected, func(n *html.Node) bool { return isTag(n, "h1") }, "source H1")
	if err != nil {
		return err
	}
	for key, value := range map[string]string{"name": textContent(heading), "url": canonical, "uid": canonical} {
		if err := property(entry, key, value); err != nil {
			return err
		}
	}
	if err := author(entry); err != nil {
		return err
	}
	article, err := uniqueNode(doc, func(n *html.Node) bool { return hasClass(n, "h-entry") }, "slash h-entry")
	if err != nil {
		return err
	}
	if attribute(article, "lang") != language {
		return fmt.Errorf("slash entry must keep %s language", language)
	}
	content, err := uniqueNode(article, func(n *html.Node) bool { return hasClass(n, "e-content") }, "slash e-content")
	if err != nil {
		return err
	}
	if fingerprint(content, canonical) != fingerprint(expected, canonical) {
		return fmt.Errorf("slash content differs from its public source")
	}
	if err := validateTime(article, entry, "updated", updated); err != nil {
		return err
	}
	return validateTime(article, entry, "published", time.Time{})
}

func validateSupportedChildren(slug, typ, pageURL string, expected, doc *html.Node, source, output *microformats.Data) error {
	want := itemsOfType(source.Items, typ)
	got := itemsOfType(output.Items, typ)
	if len(want) == 0 || len(got) != len(want) {
		return fmt.Errorf("%s count got %d, want %d nonempty source entries", typ, len(got), len(want))
	}
	if slug != "talks" {
		feeds := itemsOfType(output.Items, "h-feed")
		if len(feeds) != 1 {
			return fmt.Errorf("expected one h-feed")
		}
		if err := property(feeds[0], "url", pageURL); err != nil {
			return err
		}
		if err := author(feeds[0]); err != nil {
			return err
		}
	} else {
		wantHeadings := find(expected, func(n *html.Node) bool { return isTag(n, "h3") })
		gotHeadings := find(doc, func(n *html.Node) bool { return isTag(n, "h3") })
		if len(wantHeadings) != len(gotHeadings) {
			return fmt.Errorf("talk catalogue count differs from source")
		}
	}
	seen := make(map[string]bool)
	for _, item := range got {
		urls := propertyStrings(item, "url")
		if len(urls) != 1 || seen[urls[0]] {
			return fmt.Errorf("%s missing, ambiguous or duplicate URL: %v", typ, urls)
		}
		seen[urls[0]] = true
		var original *microformats.Microformat
		for _, candidate := range want {
			if contains(propertyStrings(candidate, "url"), urls[0]) {
				original = candidate
				break
			}
		}
		if original == nil {
			return fmt.Errorf("unexpected %s URL %s", typ, urls[0])
		}
		keys := []string{"name"}
		switch slug {
		case "projects":
			keys = append(keys, "summary")
		case "slashes":
			keys = append(keys, "updated")
		case "talks":
			keys = append(keys, "start", "location")
		}
		for _, key := range keys {
			values := propertyStrings(original, key)
			if len(values) != 1 || normalized(values[0]) == "" {
				return fmt.Errorf("source %s must have one nonempty %s", typ, key)
			}
			if err := property(item, key, values[0]); err != nil {
				return err
			}
			if key == "start" || key == "updated" {
				if _, err := time.Parse("2006-01-02", values[0]); err != nil {
					return fmt.Errorf("supported %s must preserve known day precision", key)
				}
			}
		}
	}
	return nil
}
