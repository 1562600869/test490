# 使用指南

## 安装

只需安装Go环境即可运行：

```bash
go run main.go --input doc.md --output doc.html
```

## 快速开始

1. 准备你的 Markdown 文件
2. 运行转换命令
3. 查看生成的 HTML

### 基本转换

```bash
go run main.go --input README.md
```

### 带主题

```bash
go run main.go --input README.md --theme style.css
```

> 提示：主题文件会被内嵌到生成的 HTML 中，方便分享。
