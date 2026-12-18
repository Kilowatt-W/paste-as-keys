package main

import "testing"

func TestStripMarkdown(t *testing.T) {
	in := "# Installation\n" +
		"\n" +
		"Bitte **zuerst** das *Paket* und `curl` installieren, siehe [Doku](https://example.org/doc).\n" +
		"\n" +
		"- Schritt eins\n" +
		"  * Unterpunkt mit __Betonung__ und ~~alt~~\n" +
		"> Hinweis: \\*kein\\* Stern\n" +
		"---\n" +
		"```bash\n" +
		"# Kommentar bleibt\n" +
		"echo **nicht anfassen** *.txt my_var_name\n" +
		"```\n" +
		"| Host | IP |\n" +
		"|------|----|\n" +
		"| srv1 | 10.0.0.1 |\n" +
		"Pfad: \\\\server\\share und snake_case_name, 2 * 3 * 4\n"
	want := "Installation\n" +
		"\n" +
		"Bitte zuerst das Paket und curl installieren, siehe Doku (https://example.org/doc).\n" +
		"\n" +
		"Schritt eins\n" +
		"  Unterpunkt mit Betonung und alt\n" +
		"Hinweis: *kein* Stern\n" +
		"# Kommentar bleibt\n" +
		"echo **nicht anfassen** *.txt my_var_name\n" +
		"Host | IP\n" +
		"srv1 | 10.0.0.1\n" +
		"Pfad: \\\\server\\share und snake_case_name, 2 * 3 * 4\n"
	got, kind := stripMarkup(in)
	if kind != "Markdown" {
		t.Fatalf("kind = %q", kind)
	}
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestStripMarkdownInlineCode(t *testing.T) {
	got, _ := stripMarkup("Aufruf: `rm -rf *_old_*` oder ``a `b` c`` [x](x)")
	if want := "Aufruf: rm -rf *_old_* oder a `b` c x"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestStripHTML(t *testing.T) {
	in := `<html><head><title>T</title><style>p{color:red}</style></head><body>
<h1>Titel</h1>
<p>Erste   Zeile<br>zweite &amp; <b>fett</b> &lt;tag&gt;&nbsp;x</p>
<!-- Kommentar -->
<ul><li>eins</li><li>zwei</li></ul>
<pre>  if (a &lt; b) {
    tu();
  }</pre>
<table><tr><td>A</td><td>B</td></tr></table>
<script>alert(1)</script></body></html>`
	want := "Titel\n\nErste Zeile\nzweite & fett <tag> x\n\n- eins\n- zwei\n\n" +
		"  if (a < b) {\n    tu();\n  }\n\nA\tB"
	got, kind := stripMarkup(in)
	if kind != "HTML" {
		t.Fatalf("kind = %q", kind)
	}
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestStripMarkupUnchanged(t *testing.T) {
	in := "ip addr show\nping -c 3 10.0.0.1"
	if got, kind := stripMarkup(in); kind != "" || got != in {
		t.Fatalf("unveraenderter Text gemeldet als %q: %q", kind, got)
	}
}
