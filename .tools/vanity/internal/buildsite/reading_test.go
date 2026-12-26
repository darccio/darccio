package buildsite

import (
	"strings"
	"testing"
)

func TestReadingHTMLPreservesCodeAndLimitsProtection(t *testing.T) {
	const code = `<code class="language-sh">github.com/darccio/zas@v0.0.10 &amp; &lt;code&gt;</code>`
	const protected = "<!--email_off-->" + code + "<!--/email_off-->"
	const head = `<script>let example = "<code>sample</code>"</script><main><template><code>x</code></template><h2>One &amp; "two"</h2>`
	const tail = `<table><tr><th>Setting</th></tr></table>contact@example.org</main>`
	input := head + "<pre>" + code + "</pre>" + protected + tail
	for _, technical := range []bool{false, true} {
		got, err := readingHTML([]byte(input), technical)
		if err != nil {
			t.Fatal(err)
		}
		want := head + "<pre>" + protected + "</pre>" + protected + tail
		if technical {
			want = strings.Replace(want, "<pre>", `<pre class="code-scroll" tabindex="0" role="group" aria-label="Code example 1: One &amp; &#34;two&#34;">`, 1)
			want = strings.Replace(want, "<table>", `<div class="table-scroll" tabindex="0" role="group" aria-label="Table 1: One &amp; &#34;two&#34;"><table>`, 1)
			want = strings.Replace(want, "</table>", "</table></div>", 1)
		}
		if string(got) != want {
			t.Fatalf("unexpected reading markup: %s", got)
		}
		again, err := readingHTML(got, technical)
		if err != nil || string(again) != want {
			t.Fatalf("reading aids must be idempotent: %s (%v)", again, err)
		}
	}
}
