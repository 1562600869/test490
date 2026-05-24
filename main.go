package main

import (
	"bufio"
	"flag"
	"fmt"
	"html"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Options struct {
	Input  string
	Output string
	Theme  string
	Watch  bool
}

type Parser struct {
	inList   bool
	listType string
	inQuote  bool
}

func main() {
	opts := parseFlags()

	if opts.Watch {
		watchMode(opts)
		return
	}

	if err := process(opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() *Options {
	opts := &Options{}
	flag.StringVar(&opts.Input, "input", "", "Input markdown file or directory")
	flag.StringVar(&opts.Output, "output", "", "Output HTML file or directory")
	flag.StringVar(&opts.Theme, "theme", "", "CSS theme file to embed")
	flag.BoolVar(&opts.Watch, "watch", false, "Watch input file for changes")
	flag.Parse()

	if opts.Input == "" {
		flag.Usage()
		os.Exit(1)
	}
	return opts
}

func process(opts *Options) error {
	info, err := os.Stat(opts.Input)
	if err != nil {
		return fmt.Errorf("input path error: %v", err)
	}

	if info.IsDir() {
		return processDirectory(opts)
	}
	return processFile(opts)
}

func processDirectory(opts *Options) error {
	if opts.Output == "" {
		return fmt.Errorf("output directory required when input is a directory")
	}

	if err := os.MkdirAll(opts.Output, 0755); err != nil {
		return fmt.Errorf("create output directory: %v", err)
	}

	files, err := filepath.Glob(filepath.Join(opts.Input, "*.md"))
	if err != nil {
		return fmt.Errorf("glob markdown files: %v", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no .md files found in %s", opts.Input)
	}

	for _, mdFile := range files {
		base := filepath.Base(mdFile)
		htmlName := strings.TrimSuffix(base, ".md") + ".html"
		htmlPath := filepath.Join(opts.Output, htmlName)

		fileOpts := &Options{
			Input:  mdFile,
			Output: htmlPath,
			Theme:  opts.Theme,
		}

		if err := processFile(fileOpts); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to process %s: %v\n", mdFile, err)
		} else {
			fmt.Printf("Converted: %s -> %s\n", mdFile, htmlPath)
		}
	}

	fmt.Printf("Converted %d file(s)\n", len(files))
	return nil
}

func processFile(opts *Options) error {
	mdContent, err := ioutil.ReadFile(opts.Input)
	if err != nil {
		return fmt.Errorf("read input: %v", err)
	}

	css := ""
	if opts.Theme != "" {
		cssBytes, err := ioutil.ReadFile(opts.Theme)
		if err != nil {
			return fmt.Errorf("read theme: %v", err)
		}
		css = string(cssBytes)
	}

	parser := NewParser()
	htmlBody := parser.Parse(string(mdContent))
	fullHTML := wrapHTML(htmlBody, css, filepath.Base(opts.Input))

	output := opts.Output
	if output == "" {
		output = strings.TrimSuffix(opts.Input, ".md") + ".html"
	}

	if err := ioutil.WriteFile(output, []byte(fullHTML), 0644); err != nil {
		return fmt.Errorf("write output: %v", err)
	}

	return nil
}

func watchMode(opts *Options) {
	info, err := os.Stat(opts.Input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if info.IsDir() {
		fmt.Fprintln(os.Stderr, "Watch mode not supported for directories")
		os.Exit(1)
	}

	fmt.Printf("Watching %s for changes... (Ctrl+C to exit)\n", opts.Input)

	var lastMod time.Time
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		stat, err := os.Stat(opts.Input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error stat'ing file: %v\n", err)
			continue
		}

		if stat.ModTime() != lastMod {
			lastMod = stat.ModTime()
			if err := processFile(opts); err != nil {
				fmt.Fprintf(os.Stderr, "Error converting: %v\n", err)
			} else {
				output := opts.Output
				if output == "" {
					output = strings.TrimSuffix(opts.Input, ".md") + ".html"
				}
				fmt.Printf("[%s] Converted -> %s\n", time.Now().Format("15:04:05"), output)
			}
		}
	}
}

func NewParser() *Parser {
	return &Parser{}
}

func extractCodeBlocks(md string) (string, []string) {
	var blocks []string
	var result strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(md))
	inBlock := false
	var currentBlock strings.Builder
	var lang string

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "```") {
			if !inBlock {
				inBlock = true
				lang = strings.TrimSpace(strings.TrimPrefix(line, "```"))
				currentBlock.Reset()
			} else {
				inBlock = false
				var codeHTML string
				if lang != "" {
					codeHTML = fmt.Sprintf("<pre><code lang=\"%s\">", html.EscapeString(lang))
				} else {
					codeHTML = "<pre><code>"
				}
				codeHTML += currentBlock.String() + "</code></pre>"
				blocks = append(blocks, codeHTML)
				result.WriteString(fmt.Sprintf("\x00CODE_%d\x00\n", len(blocks)-1))
			}
			continue
		}

		if inBlock {
			currentBlock.WriteString(html.EscapeString(line) + "\n")
		} else {
			result.WriteString(line + "\n")
		}
	}

	return result.String(), blocks
}

func restoreCodeBlocks(html string, blocks []string) string {
	result := html
	for i, block := range blocks {
		placeholder := fmt.Sprintf("\x00CODE_%d\x00", i)
		result = strings.Replace(result, placeholder, block, 1)
	}
	return result
}

func (p *Parser) Parse(md string) string {
	p.inList = false
	p.listType = ""
	p.inQuote = false

	processed, codeBlocks := extractCodeBlocks(md)

	var result strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(processed))

	for scanner.Scan() {
		line := scanner.Text()
		result.WriteString(p.parseLine(line))
	}

	if p.inList {
		result.WriteString("</" + p.listType + ">\n")
	}
	if p.inQuote {
		result.WriteString("</blockquote>\n")
	}

	htmlWithPlaceholders := result.String()
	return restoreCodeBlocks(htmlWithPlaceholders, codeBlocks)
}

func (p *Parser) parseLine(line string) string {
	if strings.HasPrefix(line, "\x00CODE_") {
		return line + "\n"
	}

	closeListIfNeeded := ""
	if p.inList && !isListItem(line) {
		closeListIfNeeded = "</" + p.listType + ">\n"
		p.inList = false
		p.listType = ""
	}

	closeQuoteIfNeeded := ""
	if p.inQuote && !strings.HasPrefix(line, ">") {
		closeQuoteIfNeeded = "</blockquote>\n"
		p.inQuote = false
	}

	if line == "" {
		return closeListIfNeeded + closeQuoteIfNeeded + "<br>\n"
	}

	if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "***") || strings.HasPrefix(line, "___") {
		if len(strings.TrimSpace(line)) >= 3 {
			return closeListIfNeeded + closeQuoteIfNeeded + "<hr>\n"
		}
	}

	if match := regexp.MustCompile(`^(#{1,6})\s+(.*)$`).FindStringSubmatch(line); match != nil {
		level := len(match[1])
		content := parseInline(match[2])
		return closeListIfNeeded + closeQuoteIfNeeded + fmt.Sprintf("<h%d>%s</h%d>\n", level, content, level)
	}

	if strings.HasPrefix(line, ">") {
		content := strings.TrimPrefix(line, ">")
		content = strings.TrimPrefix(content, " ")
		content = parseInline(content)
		if !p.inQuote {
			p.inQuote = true
			return closeListIfNeeded + "<blockquote>\n" + content + "\n"
		}
		return content + "\n"
	}

	if match := regexp.MustCompile(`^(\s*)([-*+])\s+(.*)$`).FindStringSubmatch(line); match != nil {
		content := parseInline(match[3])
		if !p.inList || p.listType != "ul" {
			openTag := "<ul>\n"
			if p.inList {
				openTag = "</" + p.listType + ">\n<ul>\n"
			}
			p.inList = true
			p.listType = "ul"
			return closeQuoteIfNeeded + openTag + "<li>" + content + "</li>\n"
		}
		return "<li>" + content + "</li>\n"
	}

	if match := regexp.MustCompile(`^(\s*)(\d+)\.\s+(.*)$`).FindStringSubmatch(line); match != nil {
		content := parseInline(match[3])
		if !p.inList || p.listType != "ol" {
			openTag := "<ol>\n"
			if p.inList {
				openTag = "</" + p.listType + ">\n<ol>\n"
			}
			p.inList = true
			p.listType = "ol"
			return closeQuoteIfNeeded + openTag + "<li>" + content + "</li>\n"
		}
		return "<li>" + content + "</li>\n"
	}

	return closeListIfNeeded + closeQuoteIfNeeded + "<p>" + parseInline(line) + "</p>\n"
}

func isListItem(line string) bool {
	if match, _ := regexp.MatchString(`^\s*[-*+]\s+`, line); match {
		return true
	}
	if match, _ := regexp.MatchString(`^\s*\d+\.\s+`, line); match {
		return true
	}
	return false
}

func parseInline(text string) string {
	text = parseImages(text)
	text = parseLinks(text)
	text = parseInlineCode(text)
	text = parseBold(text)
	text = parseItalic(text)
	return text
}

func parseImages(text string) string {
	re := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	return re.ReplaceAllStringFunc(text, func(m string) string {
		matches := re.FindStringSubmatch(m)
		alt := html.EscapeString(matches[1])
		src := html.EscapeString(matches[2])
		return fmt.Sprintf(`<img src="%s" alt="%s">`, src, alt)
	})
}

func parseLinks(text string) string {
	re := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	return re.ReplaceAllStringFunc(text, func(m string) string {
		matches := re.FindStringSubmatch(m)
		text := matches[1]
		href := html.EscapeString(matches[2])
		return fmt.Sprintf(`<a href="%s">%s</a>`, href, text)
	})
}

func parseInlineCode(text string) string {
	var result strings.Builder
	i := 0
	for i < len(text) {
		if i+1 < len(text) && text[i] == '`' {
			end := strings.Index(text[i+1:], "`")
			if end != -1 {
				code := text[i+1 : i+1+end]
				result.WriteString("<code>")
				result.WriteString(html.EscapeString(code))
				result.WriteString("</code>")
				i = i + 1 + end + 1
				continue
			}
		}
		result.WriteByte(text[i])
		i++
	}
	return result.String()
}

func parseBold(text string) string {
	result := text
	result = regexp.MustCompile(`\*\*([^*]+)\*\*`).ReplaceAllString(result, "<strong>$1</strong>")
	result = regexp.MustCompile(`__([^_]+)__`).ReplaceAllString(result, "<strong>$1</strong>")
	return result
}

func parseItalic(text string) string {
	result := text
	result = regexp.MustCompile(`\*([^*]+)\*`).ReplaceAllString(result, "<em>$1</em>")
	result = regexp.MustCompile(`_([^_]+)_`).ReplaceAllString(result, "<em>$1</em>")
	return result
}

func wrapHTML(body, css, title string) string {
	var styleBlock string
	if css != "" {
		styleBlock = fmt.Sprintf("<style>\n%s\n</style>\n", css)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
%s</head>
<body>
%s</body>
</html>
`, html.EscapeString(title), styleBlock, body)
}

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Markdown to HTML Converter (Go standard library only)\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s --input <file.md> [--output <file.html>] [--theme <style.css>] [--watch]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --input <dir> --output <dir> [--theme <style.css>]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nSupported Markdown:\n")
		fmt.Fprintf(os.Stderr, "  # H1 - ###### H6    Headings\n")
		fmt.Fprintf(os.Stderr, "  **bold** / __bold__\n")
		fmt.Fprintf(os.Stderr, "  *italic* / _italic_\n")
		fmt.Fprintf(os.Stderr, "  `inline code`\n")
		fmt.Fprintf(os.Stderr, "  ```lang ... ```   Fenced code blocks with language\n")
		fmt.Fprintf(os.Stderr, "  - / * / +         Unordered lists\n")
		fmt.Fprintf(os.Stderr, "  1. / 2.           Ordered lists\n")
		fmt.Fprintf(os.Stderr, "  [text](url)       Links\n")
		fmt.Fprintf(os.Stderr, "  ![alt](url)       Images\n")
		fmt.Fprintf(os.Stderr, "  > text            Blockquotes\n")
		fmt.Fprintf(os.Stderr, "  --- / *** / ___   Horizontal rules\n")
	}
}
