# GO-NETCORE 项目脚手架 nctool

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/tools/cmd/nctool.svg)](https://pkg.go.dev/github.com/go-netcore/tools/cmd/nctool)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/tools/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/tools.svg?style=flat-square)](https://github.com/go-netcore/tools/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

`nctool` 是 GO-NETCORE 的项目脚手架工具，用于生成可直接运行的 API 或 MVC/View 工程。模块路径为 `github.com/go-netcore/tools`，命令入口位于 `cmd/nctool`。

## 使用要求

- Go 1.21 或更高版本。
- 生成工程前，当前目录必须可写，且目标项目目录不能已经存在。
- 生成的工程默认使用 production 环境；本地开发可通过 `GNC_ENVIRONMENT=development` 启用开发配置。

## 安装

发布后通过模块命令路径安装：

```bash
go install github.com/go-netcore/tools/cmd/nctool@latest
```

从源码仓库开发安装：

```bash
go install ./cmd/nctool
```

确认 `$(go env GOPATH)/bin` 或 `GOBIN` 已加入 `PATH` 后运行：

```bash
nctool help
```

## 快速开始

生成基础 API 工程：

```bash
nctool init -n myapp
cd myapp
go mod tidy
go run .
```

生成包含 MVC 页面和静态资源的 View 工程：

```bash
nctool init -n myapp -view
```

查看命令和选项帮助：

```bash
nctool help
nctool init -h
```

## 命令

| 命令 | 说明 |
| --- | --- |
| `nctool init -n <name>` | 在当前目录创建 API 工程 |
| `nctool init -n <name> -view` | 创建包含页面视图和静态资源的工程 |
| `nctool help` | 列出可用命令 |
| `nctool init -h` | 显示 `init` 选项帮助 |

`-n` 是必需参数。工程名不能为空、不能是绝对路径，不能包含路径分隔符、`..`、空白、NUL 或 Windows 保留名。

## 生成内容

- 基础工程包含 `main.go`、`go.mod`、`app.json`、`internal/startup.go`、用户控制器和数据模型。
- `-view` 额外生成 HomeController、`views/home/index.html`、CSS、JavaScript 和 favicon。
- 生成过程先写入同目录 staging，全部模板成功后再原子发布；失败不会留下半成品工程。
- 项目级 JWT 密钥在生成时随机创建；生产部署应通过 `GNC_JWT_SIGNING_KEY` 覆盖。
- 示例登录凭据由 `GNC_DEMO_USERNAME` 和 `GNC_DEMO_PASSWORD` 提供，未设置时禁用演示登录。

## 开发与验证

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
go install ./cmd/nctool
```

模块根目录不包含 `package main`；正确的安装目标是 `github.com/go-netcore/tools/cmd/nctool`。

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。
