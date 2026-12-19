package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckLinksValidCasesAndExclusions(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"README.md": strings.Join([]string{
			"# 项目首页",
			"",
			"## 章节标题",
			"",
			"## 章节标题",
			"",
			"查看 [引导](docs/guide.md#中文标题)、[重复](#章节标题-1)、[编码](docs/guide.md#%E4%B8%AD%E6%96%87%E6%A0%87%E9%A2%98)。",
			"图片 ![图](docs/assets/pic.png) 和目录 [文档目录](docs/)。",
			"带空格路径 [空格](<docs/with space.md#space-title>)。",
			"外链 [官网](https://example.com/a#b) 和 [邮件](mailto:test@example.com) 忽略。",
			"行内代码 `[假链接](missing.md)` 不应报错。",
			"转义 \\[非链接\\](missing.md) 不应报错。",
			"",
			"```markdown",
			"[代码块链接](missing.md#none)",
			"```",
			"",
			"~~~md",
			"[波浪线代码块](missing.md)",
			"~~~",
			"",
			"[ref-doc]: docs/guide.md#english-title \"参考标题\"",
			"[ref-ext]: https://example.com/ref",
			"",
		}, "\n"),
		"docs/guide.md": strings.Join([]string{
			"# Guide",
			"",
			"## 中文标题",
			"",
			"## English Title",
			"",
			"返回 [首页](../README.md#项目首页)。",
			"嵌套图片链接 [![图标](assets/pic.png)](../README.md)。",
			"代码标题 [方法](guide.md#foo_bar-说明)。",
			"",
			"## `foo_bar` 说明",
			"",
		}, "\n"),
		"docs/with space.md":               "# Space Title\n",
		"docs/assets/pic.png":              "png",
		".github/PULL_REQUEST_TEMPLATE.md": "参考 [开发指南](../docs/guide.md#english-title)。\n",
		"vendor/bad.md":                    "[坏链接](missing.md)\n",
		"bin/bad.md":                       "[坏链接](missing.md)\n",
		"dist/bad.md":                      "[坏链接](missing.md)\n",
		"tools/lint/testdata/bad.md":       "[坏链接](missing.md)\n",
		".hidden/bad.md":                   "[坏链接](missing.md)\n",
		"_scratch/bad.md":                  "[坏链接](missing.md)\n",
	}
	for name, content := range files {
		writeFileFixture(t, root, name, content)
	}
	require.NoError(t, checkLinks(root))
}

func TestCheckLinksReportsBrokenTargetsAndAnchors(t *testing.T) {
	root := t.TempDir()
	writeFileFixture(
		t,
		root,
		"README.md",
		strings.Join([]string{
			"# 标题",
			"",
			"[缺文件](docs/missing.md)",
			"[缺锚点](docs/guide.md#no-such-anchor)",
			"[缺页内锚点](#missing-here)",
			"[越界](../outside.md)",
			"[绝对](/docs/guide.md)",
			"[目录锚点](docs/#section)",
			"[引用坏链接]: docs/missing-ref.md",
			"",
		}, "\n"),
	)
	writeFileFixture(t, root, "docs/guide.md", "# 存在标题\n")

	err := checkLinks(root)
	require.Error(t, err)
	message := err.Error()
	require.Contains(t, message, "README.md:3:")
	require.Contains(t, message, "docs/missing.md")
	require.Contains(t, message, "README.md:4:")
	require.Contains(t, message, "#no-such-anchor")
	require.Contains(t, message, "docs/guide.md")
	require.Contains(t, message, "README.md:5:")
	require.Contains(t, message, "#missing-here")
	require.Contains(t, message, "README.md:6:")
	require.Contains(t, message, "越出仓库根目录")
	require.Contains(t, message, "README.md:7:")
	require.Contains(t, message, "相对路径")
	require.Contains(t, message, "README.md:8:")
	require.Contains(t, message, "目录链接")
	require.Contains(t, message, "README.md:9:")
	require.Contains(t, message, "docs/missing-ref.md")
	require.NotContains(t, message, root)
}

func TestCheckLinksRejectsSymlinkMarkdown(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 创建文件符号链接依赖额外权限")
	}
	root := t.TempDir()
	target := writeFileFixture(t, root, "docs/real.md", "# Real\n")
	linkPath := filepath.Join(root, "link.md")
	require.NoError(t, os.Symlink(target, linkPath))

	err := checkLinks(root)
	require.ErrorContains(t, err, "link.md")
	require.ErrorContains(t, err, "不是普通文件")
}

func TestCheckLinksPassesOnRepository(t *testing.T) {
	require.NoError(t, checkLinks(filepath.Join("..", "..")))
}

func TestCheckLinksDeterministicOrder(t *testing.T) {
	root := t.TempDir()
	writeFileFixture(t, root, "b.md", "[x](missing-b.md)\n")
	writeFileFixture(t, root, "a.md", "[x](missing-a.md)\n[y](missing-a2.md)\n")

	first := checkLinks(root)
	second := checkLinks(root)
	require.Error(t, first)
	require.EqualError(t, second, first.Error())
	require.Less(t, strings.Index(first.Error(), "a.md:1:"), strings.Index(first.Error(), "a.md:2:"))
	require.Less(t, strings.Index(first.Error(), "a.md:2:"), strings.Index(first.Error(), "b.md:1:"))
}

func writeFileFixture(t *testing.T, root, relative, content string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}
