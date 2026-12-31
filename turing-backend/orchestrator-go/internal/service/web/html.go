package web

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	maxHTMLDepth      = 256
	maxHTMLTitleBytes = 256
	maxQuoteDepth     = 8
	// Stop walking once extracted text comfortably exceeds one 16 KiB frame,
	// preventing pathological DOM structures from amplifying memory.
	maxExtractedHTMLBytes = backendegress.MaxFramedContentBytes * 4
)

var skippedHTMLElements = map[atom.Atom]bool{
	atom.Script:   true,
	atom.Style:    true,
	atom.Noscript: true,
	atom.Noembed:  true,
	atom.Noframes: true,
	atom.Template: true,
	atom.Iframe:   true,
	atom.Frame:    true,
	atom.Frameset: true,
	atom.Object:   true,
	atom.Embed:    true,
	atom.Applet:   true,
	atom.Svg:      true,
	atom.Math:     true,
	atom.Canvas:   true,
	atom.Audio:    true,
	atom.Video:    true,
	atom.Source:   true,
	atom.Track:    true,
	atom.Head:     true,
	atom.Meta:     true,
	atom.Link:     true,
	atom.Base:     true,
	atom.Title:    true,
}

var headingPrefixes = map[atom.Atom]string{
	atom.H1: "# ",
	atom.H2: "## ",
	atom.H3: "### ",
	atom.H4: "#### ",
	atom.H5: "##### ",
	atom.H6: "###### ",
}

var blockElements = map[atom.Atom]bool{
	atom.P:          true,
	atom.Div:        true,
	atom.Section:    true,
	atom.Article:    true,
	atom.Main:       true,
	atom.Aside:      true,
	atom.Header:     true,
	atom.Footer:     true,
	atom.Nav:        true,
	atom.Table:      true,
	atom.Tr:         true,
	atom.Ul:         true,
	atom.Ol:         true,
	atom.Dl:         true,
	atom.Dt:         true,
	atom.Dd:         true,
	atom.Figure:     true,
	atom.Figcaption: true,
}

// extractHTML converts an HTML document into a cleaned single-line title and
// readable markdown/text, completely dropping scripts, styles, comments,
// raw-text fallback tags, embedded frames, and unsafe link schemes.
func extractHTML(ctx context.Context, raw []byte, baseURL *url.URL) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	title := findHTMLTitle(doc, 0)
	extractor := &htmlExtractor{ctx: ctx, baseURL: baseURL, limit: maxExtractedHTMLBytes}
	extractor.walk(doc, 0)
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	return title, collapseWhitespaceLines(extractor.buf.String()), nil
}

func findHTMLTitle(node *html.Node, depth int) string {
	if node == nil || depth > maxHTMLDepth {
		return ""
	}
	if node.Type == html.ElementNode && node.DataAtom == atom.Title {
		var buf strings.Builder
		collectPlainText(node, &buf, depth+1)
		title := strings.Join(strings.Fields(buf.String()), " ")
		return truncateUTF8(title, maxHTMLTitleBytes)
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := findHTMLTitle(child, depth+1); found != "" {
			return found
		}
	}
	return ""
}

func collectPlainText(node *html.Node, buf *strings.Builder, depth int) {
	if node == nil || depth > maxHTMLDepth || buf.Len() >= maxHTMLTitleBytes*4 {
		return
	}
	if node.Type == html.TextNode {
		buf.WriteString(node.Data)
		return
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		collectPlainText(child, buf, depth+1)
	}
}

type htmlExtractor struct {
	ctx        context.Context
	baseURL    *url.URL
	buf        strings.Builder
	limit      int
	inPre      bool
	quoteDepth int
	atLineHead bool
}

func (e *htmlExtractor) full() bool {
	return e.limit > 0 && e.buf.Len() >= e.limit
}

func (e *htmlExtractor) writeText(s string) {
	if s == "" || e.full() {
		return
	}
	for i := 0; i < len(s); {
		if e.full() {
			return
		}
		if s[i] == '\n' {
			e.buf.WriteByte('\n')
			e.atLineHead = true
			i++
			continue
		}
		if e.atLineHead && e.quoteDepth > 0 {
			for q := 0; q < min(e.quoteDepth, maxQuoteDepth); q++ {
				if e.limit > 0 && e.buf.Len()+2 > e.limit {
					return
				}
				e.buf.WriteString("> ")
			}
			e.atLineHead = false
		}
		nextNL := strings.IndexByte(s[i:], '\n')
		var chunk string
		if nextNL < 0 {
			chunk = s[i:]
			i = len(s)
		} else {
			chunk = s[i : i+nextNL]
			i += nextNL
		}
		if e.limit > 0 && e.buf.Len()+len(chunk) > e.limit {
			chunk = truncateUTF8(chunk, max(0, e.limit-e.buf.Len()))
		}
		e.buf.WriteString(chunk)
		e.atLineHead = false
	}
}

func (e *htmlExtractor) walk(node *html.Node, depth int) {
	if node == nil || depth > maxHTMLDepth || e.full() {
		return
	}
	if e.ctx != nil && e.ctx.Err() != nil {
		return
	}
	switch node.Type {
	case html.CommentNode, html.DoctypeNode:
		return
	case html.TextNode:
		if e.inPre {
			e.writeText(node.Data)
			return
		}
		text := collapseInlineSpaces(node.Data)
		if text == "" {
			return
		}
		if text == " " {
			e.writeSpaceIfNeeded()
			return
		}
		if strings.HasPrefix(text, " ") {
			e.writeSpaceIfNeeded()
			text = strings.TrimLeft(text, " ")
		}
		e.writeText(text)
		return
	case html.ElementNode:
		if skippedHTMLElements[node.DataAtom] {
			return
		}
		if prefix, isHeading := headingPrefixes[node.DataAtom]; isHeading {
			e.ensureBlankLine()
			e.writeText(prefix)
			e.walkChildren(node, depth+1)
			e.ensureBlankLine()
			return
		}
		switch node.DataAtom {
		case atom.Br:
			e.writeText("\n")
			return
		case atom.Hr:
			e.ensureBlankLine()
			e.writeText("---")
			e.ensureBlankLine()
			return
		case atom.Li:
			e.ensureNewline()
			e.writeText("- ")
			e.walkChildren(node, depth+1)
			e.ensureNewline()
			return
		case atom.Blockquote:
			// Track quote depth in-place on a single buffer rather than
			// allocating a new buffer per nesting level (prevents O(N*depth)
			// memory amplification on deeply nested blockquotes).
			e.ensureBlankLine()
			e.quoteDepth++
			e.walkChildren(node, depth+1)
			e.quoteDepth--
			e.ensureBlankLine()
			return
		case atom.Pre:
			e.ensureBlankLine()
			e.writeText("```\n")
			wasPre := e.inPre
			e.inPre = true
			e.walkChildren(node, depth+1)
			e.inPre = wasPre
			if !strings.HasSuffix(e.buf.String(), "\n") {
				e.writeText("\n")
			}
			e.writeText("```")
			e.ensureBlankLine()
			return
		case atom.Code:
			if e.inPre {
				e.walkChildren(node, depth+1)
				return
			}
			sub := &htmlExtractor{ctx: e.ctx, baseURL: e.baseURL, limit: min(4096, max(0, e.limit-e.buf.Len()))}
			sub.walkChildren(node, depth+1)
			code := strings.TrimSpace(sub.buf.String())
			if code != "" {
				e.writeText("`" + code + "`")
			}
			return
		case atom.A:
			sub := &htmlExtractor{ctx: e.ctx, baseURL: e.baseURL, limit: min(2048, max(0, e.limit-e.buf.Len()))}
			sub.walkChildren(node, depth+1)
			label := strings.TrimSpace(collapseInlineSpaces(sub.buf.String()))
			if label == "" {
				return
			}
			href := resolveSafeHTTPSLink(e.baseURL, attrValue(node, "href"))
			if href != "" && href != label {
				e.writeText("[" + label + "](" + href + ")")
			} else {
				e.writeText(label)
			}
			return
		case atom.Td, atom.Th:
			e.walkChildren(node, depth+1)
			e.writeSpaceIfNeeded()
			return
		}
		if blockElements[node.DataAtom] {
			e.ensureBlankLine()
			e.walkChildren(node, depth+1)
			e.ensureBlankLine()
			return
		}
		e.walkChildren(node, depth+1)
	default:
		e.walkChildren(node, depth+1)
	}
}

func (e *htmlExtractor) walkChildren(node *html.Node, depth int) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if e.full() || (e.ctx != nil && e.ctx.Err() != nil) {
			return
		}
		e.walk(child, depth)
	}
}

func (e *htmlExtractor) writeSpaceIfNeeded() {
	if e.full() {
		return
	}
	s := e.buf.String()
	if s == "" {
		return
	}
	last := s[len(s)-1]
	if last != ' ' && last != '\n' && last != '(' && last != '[' {
		e.buf.WriteByte(' ')
	}
}

func (e *htmlExtractor) ensureNewline() {
	if e.full() {
		return
	}
	s := e.buf.String()
	if s == "" {
		e.atLineHead = true
		return
	}
	if !strings.HasSuffix(s, "\n") {
		e.buf.WriteByte('\n')
	}
	e.atLineHead = true
}

func (e *htmlExtractor) ensureBlankLine() {
	if e.full() {
		return
	}
	s := e.buf.String()
	if s == "" {
		e.atLineHead = true
		return
	}
	if strings.HasSuffix(s, "\n\n") {
		e.atLineHead = true
		return
	}
	if strings.HasSuffix(s, "\n") {
		e.buf.WriteByte('\n')
		e.atLineHead = true
		return
	}
	e.buf.WriteString("\n\n")
	e.atLineHead = true
}

func attrValue(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, key) {
			return strings.TrimSpace(attr.Val)
		}
	}
	return ""
}

func resolveSafeHTTPSLink(baseURL *url.URL, rawHref string) string {
	if rawHref == "" || strings.HasPrefix(rawHref, "#") {
		return ""
	}
	parsed, err := url.Parse(rawHref)
	if err != nil {
		return ""
	}
	if baseURL != nil {
		parsed = baseURL.ResolveReference(parsed)
	}
	if !parsed.IsAbs() || !strings.EqualFold(parsed.Scheme, "https") || parsed.User != nil || parsed.Hostname() == "" {
		return ""
	}
	return parsed.String()
}

func collapseInlineSpaces(s string) string {
	if s == "" {
		return ""
	}
	var out strings.Builder
	inSpace := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' {
			if !inSpace {
				out.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		out.WriteRune(r)
	}
	return out.String()
}

func collapseWhitespaceLines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blankCount := 0
	inCodeBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			blankCount = 0
			out = append(out, trimmed)
			continue
		}
		if inCodeBlock {
			out = append(out, strings.TrimRight(line, " \t"))
			continue
		}
		if trimmed == "" {
			if len(out) == 0 || blankCount >= 1 {
				continue
			}
			blankCount++
			out = append(out, "")
			continue
		}
		blankCount = 0
		out = append(out, strings.TrimRight(line, " \t"))
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

func truncateUTF8(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}
