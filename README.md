# Markdown to HTML Converter

一个使用 Go 标准库编写的 Markdown 转 HTML 命令行工具，无需任何第三方依赖。

## 功能特性

- **完整的 Markdown 语法支持**：标题（H1-H6）、粗体、斜体、行内代码、围栏代码块、无序列表、有序列表、链接、图片、引用块、分割线
- **代码块语言标注**：支持 `` ```go `` 语法，生成的 HTML 会给 `<code>` 元素添加 `lang` 属性
- **CSS 主题内嵌**：通过 `--theme` 指定 CSS 文件，将样式内嵌到生成的 HTML 中
- **Watch 模式**：监控输入文件变化，自动重新转换
- **批量转换**：支持将整个目录下的 `.md` 文件批量转换

## 安装使用

只需 Go 环境即可运行：

```bash
# 单文件转换
go run main.go --input doc.md --output doc.html

# 带 CSS 主题
go run main.go --input doc.md --output doc.html --theme style.css

# Watch 模式
go run main.go --input doc.md --output doc.html --watch

# 批量转换目录
go run main.go --input ./docs --output ./html --theme style.css
```

## 命令行参数

| 参数 | 说明 |
|------|------|
| `--input` | 输入 Markdown 文件或目录（必填） |
| `--output` | 输出 HTML 文件或目录（输入为目录时必填） |
| `--theme` | CSS 主题文件（可选） |
| `--watch` | 监控输入文件变化，自动重转换（仅支持单个文件） |

## 注意事项

### Watch 模式限制

Watch 模式依赖文件系统的**修改时间（ModTime）**来检测文件变化。在挂载了 `noatime` 或 `nodiratime` 选项的文件系统上，可能无法正确检测到文件修改。

如果遇到文件已修改但未触发重新转换的情况，请检查：
1. 文件系统是否禁用了 atime/mtime 更新
2. 尝试使用 `touch` 命令手动更新文件时间戳
3. 避免在网络文件系统（NFS/SMB）上使用 Watch 模式，可能存在时间同步延迟

## 支持的 Markdown 语法

```
# H1 - ###### H6    标题
**bold** / __bold__  粗体
*italic* / _italic_  斜体
`inline code`        行内代码
```lang ... ```      围栏代码块（带语言）
- / * / +            无序列表
1. / 2.              有序列表
[text](url)          链接
![alt](url)          图片
> text               引用块
--- / *** / ___      分割线
```

## 实现说明

转换处理顺序：
1. 先扫描并提取所有围栏代码块，使用占位符（`\x00CODE_N\x00`）替换
2. 处理所有其他 Markdown 语法
3. 最后将占位符还原为代码块 HTML

这样可以保证代码块内的内容不会被其他 Markdown 规则错误解析。
