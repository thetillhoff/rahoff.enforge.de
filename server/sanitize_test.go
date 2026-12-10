package main

import (
	"strings"
	"testing"
)

func TestSanitizeStripsScript(t *testing.T) {
	got := sanitizeHTML(`<p>a</p><script>alert(1)</script><style>p{}</style>`)
	if got != "<p>a</p>" {
		t.Fatalf("got %q", got)
	}
}

func TestSanitizeStripsEventHandlers(t *testing.T) {
	got := sanitizeHTML(`<a href="https://example.org" onclick="x()" style="color:red">t</a><p onmouseover="x()">p</p>`)
	if strings.Contains(got, "onclick") || strings.Contains(got, "onmouseover") || strings.Contains(got, "style") {
		t.Fatalf("got %q", got)
	}
	if got != `<a href="https://example.org" rel="noopener">t</a><p>p</p>` {
		t.Fatalf("got %q", got)
	}
}

func TestSanitizeStripsJavascriptHref(t *testing.T) {
	for _, href := range []string{
		"javascript:alert(1)", "JaVaScRiPt:alert(1)", " javascript:alert(1)",
		"java\nscript:alert(1)", "&#x6A;avascript:alert(1)", "data:text/html,x", "/relative", "//evil.example",
	} {
		got := sanitizeHTML(`<a href="` + href + `">t</a>`)
		if strings.Contains(strings.ToLower(got), "href") || got != "t" {
			t.Errorf("href %q: got %q", href, got)
		}
	}
}

func TestSanitizeKeepsAllowedTags(t *testing.T) {
	in := `<h2>H</h2><p>a<br>b <strong>c</strong> <em>d</em></p><ul><li>x</li></ul><ol><li>y</li></ol><h3>h</h3><h4>i</h4><p><u>u</u></p>`
	if got := sanitizeHTML(in); got != in {
		t.Fatalf("got %q", got)
	}
}

func TestSanitizeAllowsMailto(t *testing.T) {
	got := sanitizeHTML(`<a href="mailto:a@b.de">m</a>`)
	if got != `<a href="mailto:a@b.de" rel="noopener">m</a>` {
		t.Fatalf("got %q", got)
	}
}

func TestSanitizeUnclosedTags(t *testing.T) {
	if got := sanitizeHTML(`<p>one<strong>two`); got != `<p>one<strong>two</strong></p>` {
		t.Fatalf("got %q", got)
	}
	if got := sanitizeHTML(`one</p>two`); got != `onetwo` {
		t.Fatalf("stray end tag: %q", got)
	}
}

func TestSanitizeDropsUnknownTagsKeepsText(t *testing.T) {
	if got := sanitizeHTML(`<div><b>x</b> <img src=x onerror=y>z</div>`); got != `x z` {
		t.Fatalf("got %q", got)
	}
}

func TestSanitizeEscapesText(t *testing.T) {
	if got := sanitizeHTML(`<p>1 &lt; 2 &amp; 3</p>`); got != `<p>1 &lt; 2 &amp; 3</p>` {
		t.Fatalf("got %q", got)
	}
}
