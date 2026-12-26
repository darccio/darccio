package buildsite

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"io"
	"strings"

	"golang.org/x/net/html"
)

// Keep the original bytes, including escaped examples. Only real elements in
// main content need protection from Cloudflare's email address rewriting.
func readingHTML(body []byte, technical bool) ([]byte, error) {
	if !technical && !bytes.Contains(body, []byte("<code")) {
		return body, nil
	}
	z := html.NewTokenizer(bytes.NewReader(body))
	var out bytes.Buffer
	var heading strings.Builder
	var main, inHeading, protected, wrapCode, wrapTable, tableContainer bool
	var templates, examples, tables int
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			if z.Err() != io.EOF {
				return nil, z.Err()
			}
			break
		}
		raw := bytes.Clone(z.Raw())
		t := z.Token()
		start, end := kind == html.StartTagToken, kind == html.EndTagToken
		if t.Data == "template" && start {
			templates++
		}
		if templates > 0 {
			if t.Data == "template" && end {
				templates--
			}
			out.Write(raw)
			continue
		}
		if t.Data == "main" && (start || end) {
			main = start
		}
		if !main {
			out.Write(raw)
			continue
		}
		if kind == html.CommentToken {
			switch t.Data {
			case "email_off":
				protected = true
			case "/email_off":
				protected = false
			}
		}
		if start && t.Data == "code" && !protected && !wrapCode {
			out.WriteString("<!--email_off-->")
			wrapCode = true
		}
		if technical {
			// A second pass must not nest another scroll group around a table.
			if start && t.Data == "div" {
				for _, attr := range t.Attr {
					if attr.Key == "class" && navigationClass(attr.Val, "table-scroll") {
						tableContainer = true
					}
				}
			} else if end && t.Data == "div" {
				tableContainer = false
			}
			switch {
			case (start || end) && (t.Data == "h1" || t.Data == "h2" || t.Data == "h3" || t.Data == "h4"):
				inHeading = start
				if start {
					heading.Reset()
				}
			case inHeading && kind == html.TextToken:
				heading.WriteString(t.Data)
			case start && (t.Data == "pre" || t.Data == "table") && len(t.Attr) == 0:
				title := stdhtml.EscapeString(strings.Join(strings.Fields(heading.String()), " "))
				if t.Data == "pre" {
					examples++
					fmt.Fprintf(&out, `<pre class="code-scroll" tabindex="0" role="group" aria-label="Code example %d: %s">`, examples, title)
					continue
				}
				if tableContainer {
					break
				}
				tables++
				fmt.Fprintf(&out, `<div class="table-scroll" tabindex="0" role="group" aria-label="Table %d: %s">`, tables, title)
				wrapTable = true
			}
		}
		out.Write(raw)
		if end && t.Data == "code" && wrapCode {
			out.WriteString("<!--/email_off-->")
			wrapCode = false
		}
		if end && t.Data == "table" && wrapTable {
			out.WriteString("</div>")
			wrapTable = false
		}
	}
	if wrapCode || wrapTable {
		return nil, fmt.Errorf("unclosed code or table")
	}
	return out.Bytes(), nil
}
