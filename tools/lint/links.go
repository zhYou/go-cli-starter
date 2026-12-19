package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const markdownExtension = ".md"

var (
	uriSchemePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	htmlTagPattern   = regexp.MustCompile(`<[^>]+>`)
)

type markdownDocument struct {
	relative string
	absolute string
	anchors  map[string]bool
	links    []markdownLink
}

type markdownLink struct {
	line   int
	column int
	target string
}

type linkProblem struct {
	file    string
	line    int
	column  int
	message string
}

// checkLinks 检查受控 Markdown 文件的本地相对路径链接与标题锚点。
// 扫描跳过 .git、vendor、bin、dist、tools/lint/testdata、下划线目录以及除 .github 外的隐藏目录，并拒绝符号链接文件。
func checkLinks(root string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf(resolveRepositoryError, err)
	}

	var docs []*markdownDocument
	anchorsByPath := map[string]map[string]bool{}
	var problems []linkProblem

	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf(readPathError, path, walkErr)
		}
		name := entry.Name()
		relative, err := filepath.Rel(absRoot, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if shouldSkipMarkdownDir(absRoot, path, name, relative) {
				return filepath.SkipDir
			}
			return nil
		}
		if !isCheckedMarkdownFile(name) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("检查 %s: %w", relative, err)
		}
		if !info.Mode().IsRegular() {
			problems = append(problems, linkProblem{
				file:    relative,
				line:    1,
				column:  1,
				message: fmt.Sprintf("%s 不是普通文件", relative),
			})
			return nil
		}
		doc, err := parseMarkdownDocument(path, relative)
		if err != nil {
			return err
		}
		docs = append(docs, doc)
		anchorsByPath[doc.absolute] = doc.anchors
		return nil
	})
	if err != nil {
		return err
	}

	for _, doc := range docs {
		for _, link := range doc.links {
			if problem := validateMarkdownLink(absRoot, doc, link, anchorsByPath); problem != nil {
				problems = append(problems, *problem)
			}
		}
	}

	if len(problems) == 0 {
		return nil
	}
	slices.SortFunc(problems, compareLinkProblems)
	errs := make([]error, len(problems))
	for i, problem := range problems {
		errs[i] = fmt.Errorf("%s:%d:%d: %s", problem.file, problem.line, problem.column, problem.message)
	}
	return errors.Join(errs...)
}

func shouldSkipMarkdownDir(root, path, name, relative string) bool {
	if path == root {
		return false
	}
	if name == ".git" || name == "vendor" || strings.HasPrefix(name, "_") {
		return true
	}
	if strings.HasPrefix(name, ".") && name != ".github" {
		return true
	}
	return relative == "bin" || relative == "dist" || relative == "tools/lint/testdata"
}

func isCheckedMarkdownFile(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return false
	}
	return strings.EqualFold(filepath.Ext(name), markdownExtension)
}

func parseMarkdownDocument(absolute, relative string) (*markdownDocument, error) {
	//nolint:gosec // G304：路径来自受控目录遍历，调用方已拒绝非常规文件与符号链接。
	data, err := os.ReadFile(absolute)
	if err != nil {
		return nil, fmt.Errorf(readPathError, relative, err)
	}
	normalized := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	doc := &markdownDocument{
		relative: relative,
		absolute: filepath.Clean(absolute),
		anchors:  map[string]bool{},
	}
	fenceChar := byte(0)
	fenceLen := 0

	for i, rawLine := range lines {
		line := strings.TrimSuffix(rawLine, "\r")
		if fenceChar != 0 {
			if isClosingFence(line, fenceChar, fenceLen) {
				fenceChar = 0
				fenceLen = 0
			}
			continue
		}
		if ch, length, ok := parseOpeningFence(line); ok {
			fenceChar = ch
			fenceLen = length
			continue
		}
		if heading, ok := parseATXHeading(line); ok {
			slug := uniqueHeadingSlug(heading, doc.anchors)
			if slug != "" {
				doc.anchors[slug] = true
			}
		}
		doc.links = append(doc.links, extractLineLinks(line, i+1)...)
	}
	return doc, nil
}

func parseOpeningFence(line string) (byte, int, bool) {
	trimmed := trimLeadingSpaces(line, 3)
	if trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0, false
	}
	ch := trimmed[0]
	count := countPrefix(trimmed, ch)
	if count < 3 {
		return 0, 0, false
	}
	info := trimmed[count:]
	if ch == '`' && strings.ContainsRune(info, '`') {
		return 0, 0, false
	}
	return ch, count, true
}

func isClosingFence(line string, fenceChar byte, fenceLen int) bool {
	trimmed := trimLeadingSpaces(line, 3)
	if trimmed == "" || trimmed[0] != fenceChar {
		return false
	}
	count := countPrefix(trimmed, fenceChar)
	if count < fenceLen {
		return false
	}
	return strings.Trim(trimmed[count:], " \t") == ""
}

func parseATXHeading(line string) (string, bool) {
	trimmed := trimLeadingSpaces(line, 3)
	level := countPrefix(trimmed, '#')
	if level < 1 || level > 6 {
		return "", false
	}
	rest := trimmed[level:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return "", false
	}
	text := strings.TrimSpace(rest)
	text = stripClosingHashes(text)
	return strings.TrimSpace(text), true
}

func stripClosingHashes(text string) string {
	trimmed := strings.TrimRight(text, " \t")
	end := len(trimmed)
	for end > 0 && trimmed[end-1] == '#' {
		end--
	}
	if end == len(trimmed) {
		return text
	}
	if end == 0 {
		return ""
	}
	if trimmed[end-1] == ' ' || trimmed[end-1] == '\t' {
		return strings.TrimRight(trimmed[:end], " \t")
	}
	return text
}

func uniqueHeadingSlug(raw string, seen map[string]bool) string {
	base := slugifyHeading(raw)
	if base == "" {
		return ""
	}
	if !seen[base] {
		return base
	}
	for suffix := 1; ; suffix++ {
		candidate := fmt.Sprintf("%s-%d", base, suffix)
		if !seen[candidate] {
			return candidate
		}
	}
}

func slugifyHeading(raw string) string {
	text := stripHeadingMarkup(raw)
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), unicode.IsMark(r), r == '_', r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

func stripHeadingMarkup(raw string) string {
	text := flattenHeadingLinks(raw)
	text = htmlTagPattern.ReplaceAllString(text, "")
	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) {
			b.WriteByte(text[i+1])
			i += 2
			continue
		}
		if text[i] == '`' {
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

func flattenHeadingLinks(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] == '`' {
			spanLen := countPrefix(raw[i:], '`')
			end := findClosingBackticks(raw, i+spanLen, spanLen)
			if end >= 0 {
				b.WriteString(raw[i+spanLen : end])
				i = end + spanLen
				continue
			}
		}
		if raw[i] == '[' && !isEscaped(raw, i) {
			labelEnd := findMatchingBracket(raw, i)
			if labelEnd >= 0 && labelEnd+1 < len(raw) && raw[labelEnd+1] == '(' {
				if _, destEnd, ok := parseLinkDestination(raw, labelEnd+1); ok {
					b.WriteString(flattenHeadingLinks(raw[i+1 : labelEnd]))
					i = destEnd + 1
					continue
				}
			}
		}
		b.WriteByte(raw[i])
		i++
	}
	return b.String()
}

func extractLineLinks(line string, lineNumber int) []markdownLink {
	if link, ok := parseReferenceDefinition(line, lineNumber); ok {
		return []markdownLink{link}
	}
	return scanInlineLinks(line, lineNumber, 0)
}

func parseReferenceDefinition(line string, lineNumber int) (markdownLink, bool) {
	trimmed := trimLeadingSpaces(line, 3)
	lead := len(line) - len(trimmed)
	if !strings.HasPrefix(trimmed, "[") {
		return markdownLink{}, false
	}
	labelEnd := findMatchingBracket(trimmed, 0)
	if labelEnd < 0 || labelEnd+1 >= len(trimmed) || trimmed[labelEnd+1] != ':' {
		return markdownLink{}, false
	}
	pos := labelEnd + 2
	for pos < len(trimmed) && (trimmed[pos] == ' ' || trimmed[pos] == '\t') {
		pos++
	}
	if pos >= len(trimmed) {
		return markdownLink{}, false
	}
	dest, next, ok := readDestinationToken(trimmed, pos, false)
	if !ok || dest == "" {
		return markdownLink{}, false
	}
	rest := strings.TrimSpace(trimmed[next:])
	if rest != "" && !isValidLinkTitle(rest) {
		return markdownLink{}, false
	}
	return markdownLink{
		line:   lineNumber,
		column: lead + pos + 1,
		target: dest,
	}, true
}

func isValidLinkTitle(rest string) bool {
	if len(rest) < 2 {
		return false
	}
	first := rest[0]
	last := rest[len(rest)-1]
	return (first == '"' && last == '"') || (first == '\'' && last == '\'') || (first == '(' && last == ')')
}

func scanInlineLinks(segment string, lineNumber, baseColumn int) []markdownLink {
	var links []markdownLink
	for i := 0; i < len(segment); {
		if segment[i] == '`' && !isEscaped(segment, i) {
			spanLen := countPrefix(segment[i:], '`')
			end := findClosingBackticks(segment, i+spanLen, spanLen)
			if end >= 0 {
				i = end + spanLen
				continue
			}
			i += spanLen
			continue
		}
		if segment[i] == '[' && !isEscaped(segment, i) {
			labelEnd := findMatchingBracket(segment, i)
			if labelEnd >= 0 && labelEnd+1 < len(segment) && segment[labelEnd+1] == '(' {
				dest, destEnd, ok := parseLinkDestination(segment, labelEnd+1)
				if ok {
					links = append(links, scanInlineLinks(segment[i+1:labelEnd], lineNumber, baseColumn+i+1)...)
					if dest != "" {
						links = append(links, markdownLink{
							line:   lineNumber,
							column: baseColumn + labelEnd + 3,
							target: dest,
						})
					}
					i = destEnd + 1
					continue
				}
			}
		}
		i++
	}
	return links
}

func findMatchingBracket(text string, open int) int {
	depth := 0
	for i := open; i < len(text); {
		if text[i] == '`' && !isEscaped(text, i) {
			spanLen := countPrefix(text[i:], '`')
			end := findClosingBackticks(text, i+spanLen, spanLen)
			if end >= 0 {
				i = end + spanLen
				continue
			}
			i += spanLen
			continue
		}
		if text[i] == '[' && !isEscaped(text, i) {
			depth++
		} else if text[i] == ']' && !isEscaped(text, i) {
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

func parseLinkDestination(text string, openParen int) (string, int, bool) {
	pos := openParen + 1
	for pos < len(text) && (text[pos] == ' ' || text[pos] == '\t') {
		pos++
	}
	if pos >= len(text) {
		return "", -1, false
	}
	if text[pos] == ')' {
		return "", pos, true
	}
	dest, next, ok := readDestinationToken(text, pos, true)
	if !ok {
		return "", -1, false
	}
	for next < len(text) && (text[next] == ' ' || text[next] == '\t') {
		next++
	}
	if next < len(text) && text[next] != ')' {
		endTitle, ok := skipOptionalTitle(text, next)
		if !ok {
			return "", -1, false
		}
		next = endTitle
		for next < len(text) && (text[next] == ' ' || text[next] == '\t') {
			next++
		}
	}
	if next >= len(text) || text[next] != ')' {
		return "", -1, false
	}
	return dest, next, true
}

func readDestinationToken(text string, start int, inParens bool) (string, int, bool) {
	if text[start] == '<' {
		end := start + 1
		for end < len(text) {
			if text[end] == '>' && !isEscaped(text, end) {
				return unescapeMarkdown(text[start+1 : end]), end + 1, true
			}
			end++
		}
		return "", -1, false
	}
	parenDepth := 0
	end := start
	for end < len(text) {
		ch := text[end]
		if ch == ' ' || ch == '\t' {
			break
		}
		if inParens {
			if ch == '(' && !isEscaped(text, end) {
				parenDepth++
			} else if ch == ')' && !isEscaped(text, end) {
				if parenDepth == 0 {
					break
				}
				parenDepth--
			}
		}
		end++
	}
	if parenDepth != 0 {
		return "", -1, false
	}
	return unescapeMarkdown(text[start:end]), end, true
}

func skipOptionalTitle(text string, start int) (int, bool) {
	if start >= len(text) {
		return -1, false
	}
	var closing byte
	switch text[start] {
	case '"':
		closing = '"'
	case '\'':
		closing = '\''
	case '(':
		closing = ')'
	default:
		return -1, false
	}
	for i := start + 1; i < len(text); i++ {
		if text[i] == closing && !isEscaped(text, i) {
			return i + 1, true
		}
	}
	return -1, false
}

func unescapeMarkdown(value string) string {
	if !strings.ContainsRune(value, '\\') {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			i++
		}
		b.WriteByte(value[i])
	}
	return b.String()
}

func validateMarkdownLink(
	root string,
	doc *markdownDocument,
	link markdownLink,
	anchorsByPath map[string]map[string]bool,
) *linkProblem {
	target := strings.TrimSpace(link.target)
	if target == "" || strings.HasPrefix(target, "//") || uriSchemePattern.MatchString(target) {
		return nil
	}

	rawPath, rawAnchor, hasAnchor := strings.Cut(target, "#")
	rawPath, _, _ = strings.Cut(rawPath, "?")
	decodedPath, err := url.PathUnescape(rawPath)
	if err != nil {
		return &linkProblem{
			file:    doc.relative,
			line:    link.line,
			column:  link.column,
			message: fmt.Sprintf("本地链接路径 %q 编码无效：%v", target, err),
		}
	}
	decodedAnchor, err := url.PathUnescape(rawAnchor)
	if err != nil {
		return &linkProblem{
			file:    doc.relative,
			line:    link.line,
			column:  link.column,
			message: fmt.Sprintf("本地链接锚点 %q 编码无效：%v", target, err),
		}
	}

	var targetAbs string
	isDir := false
	if decodedPath == "" {
		targetAbs = doc.absolute
	} else {
		if strings.HasPrefix(decodedPath, "/") {
			return &linkProblem{
				file:    doc.relative,
				line:    link.line,
				column:  link.column,
				message: fmt.Sprintf("本地链接 %q 请使用相对路径", target),
			}
		}
		targetAbs = filepath.Clean(filepath.Join(filepath.Dir(doc.absolute), filepath.FromSlash(decodedPath)))
		relToRoot, err := filepath.Rel(root, targetAbs)
		if err != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
			return &linkProblem{
				file:    doc.relative,
				line:    link.line,
				column:  link.column,
				message: fmt.Sprintf("本地链接 %q 越出仓库根目录", target),
			}
		}
		info, err := os.Stat(targetAbs)
		if err != nil {
			return &linkProblem{
				file:    doc.relative,
				line:    link.line,
				column:  link.column,
				message: fmt.Sprintf("本地链接目标 %q 不存在", target),
			}
		}
		isDir = info.IsDir()
	}

	if !hasAnchor || decodedAnchor == "" {
		return nil
	}
	if isDir {
		return &linkProblem{
			file:    doc.relative,
			line:    link.line,
			column:  link.column,
			message: fmt.Sprintf("目录链接 %q 不支持锚点 #%s", target, decodedAnchor),
		}
	}
	if !strings.EqualFold(filepath.Ext(targetAbs), markdownExtension) {
		return nil
	}
	anchors, ok := anchorsByPath[targetAbs]
	if !ok {
		return nil
	}
	normalizedAnchor := strings.ToLower(decodedAnchor)
	if !anchors[normalizedAnchor] {
		relTarget, err := filepath.Rel(root, targetAbs)
		if err != nil {
			relTarget = targetAbs
		}
		return &linkProblem{
			file:    doc.relative,
			line:    link.line,
			column:  link.column,
			message: fmt.Sprintf("本地链接锚点 #%s 在 %s 中不存在", decodedAnchor, filepath.ToSlash(relTarget)),
		}
	}
	return nil
}

func trimLeadingSpaces(line string, maxSpaces int) string {
	i := 0
	for i < len(line) && i < maxSpaces && line[i] == ' ' {
		i++
	}
	return line[i:]
}

func countPrefix(text string, ch byte) int {
	count := 0
	for count < len(text) && text[count] == ch {
		count++
	}
	return count
}

func findClosingBackticks(text string, start, length int) int {
	for i := start; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		run := countPrefix(text[i:], '`')
		if run == length {
			return i
		}
		i += run
	}
	return -1
}

func isEscaped(text string, index int) bool {
	backslashes := 0
	for i := index - 1; i >= 0 && text[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func compareLinkProblems(a, b linkProblem) int {
	if a.file != b.file {
		return strings.Compare(a.file, b.file)
	}
	if a.line != b.line {
		return a.line - b.line
	}
	if a.column != b.column {
		return a.column - b.column
	}
	return strings.Compare(a.message, b.message)
}
