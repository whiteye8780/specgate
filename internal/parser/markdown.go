package parser

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"gopkg.in/yaml.v3"
)

// Frontmatter holds parsed YAML frontmatter data and line metadata.
type Frontmatter struct {
	Present  bool
	Raw      string
	Values   map[string]string
	Lines    map[string]int // 1-based line number of each key
	ParseErr error
}

// Heading represents a Markdown heading node.
type Heading struct {
	Level int
	Title string
	Line  int
}

// BulletItem represents a list item under a section.
type BulletItem struct {
	Text string
	Line int
}

// TableRow represents a data row in a GFM table.
type TableRow struct {
	Line  int
	Cells []string
}

// Table represents a GFM table in a Markdown document.
type Table struct {
	Line         int
	SectionTitle string
	Headers      []string
	Rows         []TableRow
}

// CodeBlock represents a fenced code block.
type CodeBlock struct {
	Language     string
	Content      string
	Line         int
	SectionTitle string
}

// TextSpan represents a non-code text segment with its 1-based line number.
type TextSpan struct {
	Text string
	Line int
}

// Section groups AST elements under a heading.
type Section struct {
	Heading     Heading
	BulletItems []BulletItem
	Tables      []Table
	CodeBlocks  []CodeBlock
}

// MarkdownDoc is the structured AST representation of a Markdown specification file.
type MarkdownDoc struct {
	Path        string
	Raw         []byte
	Frontmatter Frontmatter
	Headings    []Heading
	Sections    []Section
	Tables      []Table
	CodeBlocks  []CodeBlock
	TextSpans   []TextSpan
}

// ParseMarkdownFile reads and parses a Markdown file from disk.
func ParseMarkdownFile(path string) (*MarkdownDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseMarkdown(path, data), nil
}

// ParseMarkdown parses Markdown bytes (with optional YAML frontmatter) into a MarkdownDoc.
func ParseMarkdown(path string, src []byte) *MarkdownDoc {
	// Strip UTF-8 BOM if present, then normalize CRLF/CR to LF for consistent line offsets.
	norm := bytes.TrimPrefix(src, []byte{0xEF, 0xBB, 0xBF})
	norm = bytes.ReplaceAll(norm, []byte("\r\n"), []byte("\n"))
	norm = bytes.ReplaceAll(norm, []byte("\r"), []byte("\n"))

	fm, body, bodyStartLine := extractFrontmatter(norm)

	md := goldmark.New(goldmark.WithExtensions(extension.Table))
	reader := text.NewReader(body)
	root := md.Parser().Parse(reader)

	newlines := computeNewlines(body)
	offsetToLine := func(offset int) int {
		if offset < 0 {
			return bodyStartLine
		}
		return bodyStartLine + sort.SearchInts(newlines, offset)
	}

	doc := &MarkdownDoc{
		Path:        path,
		Raw:         norm,
		Frontmatter: fm,
	}

	// Track current section while walking top-level / nested nodes.
	currentSectionIdx := -1
	inCode := 0

	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch node := n.(type) {
		case *ast.FencedCodeBlock:
			if entering {
				inCode++
				lang := ""
				if node.Info != nil {
					info := strings.TrimSpace(string(node.Info.Text(body)))
					if fields := strings.Fields(info); len(fields) > 0 {
						lang = strings.ToLower(fields[0])
					}
				}
				var buf bytes.Buffer
				line := bodyStartLine
				if node.Lines().Len() > 0 {
					// Opening fence is 1 line before first content line.
					line = offsetToLine(node.Lines().At(0).Start) - 1
					for i := 0; i < node.Lines().Len(); i++ {
						seg := node.Lines().At(i)
						buf.Write(seg.Value(body))
					}
				} else if node.Info != nil {
					line = offsetToLine(node.Info.Segment.Start)
				}
				secTitle := ""
				if currentSectionIdx >= 0 {
					secTitle = doc.Sections[currentSectionIdx].Heading.Title
				}
				cb := CodeBlock{
					Language:     lang,
					Content:      buf.String(),
					Line:         line,
					SectionTitle: secTitle,
				}
				doc.CodeBlocks = append(doc.CodeBlocks, cb)
				if currentSectionIdx >= 0 {
					doc.Sections[currentSectionIdx].CodeBlocks = append(doc.Sections[currentSectionIdx].CodeBlocks, cb)
				}
			} else {
				inCode--
			}
			return ast.WalkSkipChildren, nil

		case *ast.CodeBlock:
			if entering {
				inCode++
			} else {
				inCode--
			}
			return ast.WalkSkipChildren, nil

		case *ast.CodeSpan:
			if entering {
				return ast.WalkSkipChildren, nil
			}
			return ast.WalkContinue, nil

		case *ast.Heading:
			if entering {
				title := strings.TrimSpace(extractPlainText(node, body))
				line := nodeStartLine(node, body, offsetToLine, bodyStartLine)
				h := Heading{
					Level: node.Level,
					Title: title,
					Line:  line,
				}
				doc.Headings = append(doc.Headings, h)
				doc.Sections = append(doc.Sections, Section{Heading: h})
				currentSectionIdx = len(doc.Sections) - 1
			}
			return ast.WalkContinue, nil

		case *ast.ListItem:
			if entering && currentSectionIdx >= 0 {
				txt := strings.TrimSpace(extractPlainText(node, body))
				line := nodeStartLine(node, body, offsetToLine, doc.Sections[currentSectionIdx].Heading.Line)
				doc.Sections[currentSectionIdx].BulletItems = append(
					doc.Sections[currentSectionIdx].BulletItems,
					BulletItem{Text: txt, Line: line},
				)
			}
			return ast.WalkContinue, nil

		case *extast.Table:
			if entering {
				secTitle := ""
				fallbackLine := bodyStartLine
				if currentSectionIdx >= 0 {
					secTitle = doc.Sections[currentSectionIdx].Heading.Title
					fallbackLine = doc.Sections[currentSectionIdx].Heading.Line
				}
				tbl := extractTable(node, body, offsetToLine, fallbackLine, secTitle)
				doc.Tables = append(doc.Tables, tbl)
				if currentSectionIdx >= 0 {
					doc.Sections[currentSectionIdx].Tables = append(doc.Sections[currentSectionIdx].Tables, tbl)
				}
			}
			return ast.WalkContinue, nil

		case *ast.Text:
			if entering && inCode == 0 {
				val := string(node.Segment.Value(body))
				if val != "" {
					doc.TextSpans = append(doc.TextSpans, TextSpan{
						Text: val,
						Line: offsetToLine(node.Segment.Start),
					})
				}
			}
			return ast.WalkContinue, nil
		}
		return ast.WalkContinue, nil
	})

	return doc
}

func extractFrontmatter(src []byte) (Frontmatter, []byte, int) {
	fm := Frontmatter{
		Values: map[string]string{},
		Lines:  map[string]int{},
	}
	if !bytes.HasPrefix(src, []byte("---\n")) && !bytes.Equal(src, []byte("---")) {
		return fm, src, 1
	}

	lines := bytes.Split(src, []byte("\n"))
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(string(lines[i])) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return fm, src, 1
	}

	fm.Present = true
	rawLines := lines[1:endIdx]
	fm.Raw = string(bytes.Join(rawLines, []byte("\n")))

	var root yaml.Node
	if err := yaml.Unmarshal([]byte(fm.Raw), &root); err != nil {
		fm.ParseErr = fmt.Errorf("invalid frontmatter YAML: %w", err)
	} else if len(root.Content) > 0 && root.Content[0].Kind == yaml.MappingNode {
		m := root.Content[0]
		for i := 0; i+1 < len(m.Content); i += 2 {
			k := m.Content[i]
			v := m.Content[i+1]
			fm.Values[k.Value] = strings.TrimSpace(v.Value)
			// Line 1 is the opening "---", so YAML line 1 is file line 2.
			fm.Lines[k.Value] = k.Line + 1
		}
	}

	bodyLines := lines[endIdx+1:]
	body := bytes.Join(bodyLines, []byte("\n"))
	bodyStartLine := endIdx + 2
	return fm, body, bodyStartLine
}

func computeNewlines(b []byte) []int {
	var nl []int
	for i, c := range b {
		if c == '\n' {
			nl = append(nl, i)
		}
	}
	return nl
}

func extractPlainText(n ast.Node, src []byte) string {
	var buf strings.Builder
	_ = ast.Walk(n, func(cur ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := cur.(type) {
		case *ast.Text:
			buf.Write(t.Segment.Value(src))
			if t.SoftLineBreak() {
				buf.WriteByte(' ')
			}
		case *ast.String:
			buf.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return buf.String()
}

func nodeStartLine(n ast.Node, src []byte, offsetToLine func(int) int, fallback int) int {
	if n.Lines() != nil && n.Lines().Len() > 0 {
		return offsetToLine(n.Lines().At(0).Start)
	}
	found := -1
	_ = ast.Walk(n, func(cur ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || found != -1 {
			return ast.WalkContinue, nil
		}
		if t, ok := cur.(*ast.Text); ok {
			found = offsetToLine(t.Segment.Start)
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	if found != -1 {
		return found
	}
	return fallback
}

func extractTable(tbl *extast.Table, src []byte, offsetToLine func(int) int, fallbackLine int, secTitle string) Table {
	out := Table{
		Line:         fallbackLine,
		SectionTitle: secTitle,
	}
	lastLine := fallbackLine
	rowIdx := 0

	for child := tbl.FirstChild(); child != nil; child = child.NextSibling() {
		switch row := child.(type) {
		case *extast.TableHeader:
			out.Line = nodeStartLine(row, src, offsetToLine, fallbackLine)
			lastLine = out.Line + 1 // skip separator row
			for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
				out.Headers = append(out.Headers, strings.TrimSpace(extractPlainText(cell, src)))
			}
		case *extast.TableRow:
			rowLine := nodeStartLine(row, src, offsetToLine, lastLine+1)
			if rowLine <= lastLine {
				rowLine = lastLine + 1
			}
			lastLine = rowLine
			var cells []string
			for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
				cells = append(cells, strings.TrimSpace(extractPlainText(cell, src)))
			}
			out.Rows = append(out.Rows, TableRow{
				Line:  rowLine,
				Cells: cells,
			})
			rowIdx++
		}
	}
	return out
}
