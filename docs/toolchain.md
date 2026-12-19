# 工具链边界

本文说明系统工具、用户工具、mise、按需执行的 npx/uvx 工具和 Go 生态之间的安装与运行关系。
准确版本以 [README 工具表](../README.md#本地环境) 和 [mise.toml](../mise.toml) 为唯一来源；
本地检查与发布使用同一组声明，不在不同入口维护第二份版本清单。

## 分层模型

| 层                | 所有者与版本来源                      | 安装位置                            | 项目中的用途                                       |
| ----------------- | ------------------------------------- | ----------------------------------- | -------------------------------------------------- |
| 系统与宿主工具    | 操作系统或开发机                      | 系统 PATH                           | Git、shell、C 编译器等基础能力；项目只检查必需能力 |
| 用户工具          | 用户自行安装和维护                    | 用户 PATH、用户级安装目录           | mise、gh、可选的 rg                                |
| 项目 mise 工具    | 仓库通过 `mise.toml [tools]` 精确声明 | mise 数据目录，按 checkout 激活     | Go、固定开发 CLI 和语言运行时                      |
| 按需 npx/uvx 工具 | 仓库通过 `mise.toml [vars]` 精确声明  | npm、uv 和 Python 外部缓存          | Prettier、文本检查及插件                           |
| Go 模块依赖       | `go.mod` 声明、`go.sum` 校验          | Go 模块缓存                         | 产品程序、测试和仓库 Go 工具的库依赖               |
| 仓库 Go 开发工具  | 与产品代码同仓库、同模块              | 由 Go 临时编译并通过 mise task 调用 | 配置检查、契约、模板、发布和文档规则               |

系统、用户和项目工具的边界按“谁负责升级”划分。项目不安装或复制用户级工具、技能、模型、凭据和权限，
也不把个人路径写入模板。`mise` 自身是用户工具；仓库只声明最低版本。
当前本地验证以 Linux 开发环境为准；macOS/Windows 保留实现与发布配置，原生运行未验证。

## 安装与激活

```text
Git + 用户安装的 mise
  -> 读取当前 checkout 的 mise.toml
     -> [tools]：安装 Go、固定 CLI、Node、Python、uv 等
     -> [vars]：为 npx/uvx 选择准确包版本
  -> mise run <task>
     -> 原生工具直接执行
     -> go run ./tools/... 编译仓库开发工具
     -> npx/uvx 在外部缓存准备临时工具环境
```

`mise.toml` 关闭锁文件、任务自动安装和 exec 自动安装。首次准备、工具版本变化或 Go 模块变化后显式运行
`mise run setup`；它安装 `[tools]` 并下载 Go 模块。声明未变且环境已准备时不重复安装，普通任务不会因缺少工具而隐式下载，
失败会直接报告。`GOTOOLCHAIN=local` 阻止 Go 命令下载另一套工具链。基础检查不依赖用户级开发客户端或技能。

隔离 worktree 位于主仓库路径之外时，mise 已安装的工具与 Go 模块缓存会自动复用，但新目录路径默认未受信任。
执行项目命令时传入 `MISE_TRUSTED_CONFIG_PATHS="$PWD"` 临时信任当前 worktree，不要写入用户的持久信任配置。

`[tools]` 和 `[vars]` 都使用准确版本。区别是生命周期的控制点：

- `[tools]` 中的条目由 mise 安装，适合需要稳定 PATH、跨任务复用或原生版本探测的工具。
- `[vars]` 中的条目由 npx/uvx 按调用准备，适合文本格式器、检查器和插件。
- `npx` 与 `uvx` 可以按需联网，但缓存和隔离工具环境位于用户的外部目录，不创建项目内 `node_modules`、`.venv` 或 npm 工程。

## Go 生态

Go 工具链、应用依赖和 Go 开发工具属于三个不同范围：

- Go 工具链由 mise 固定；产品与开发工具都在同一 Go 版本下编译。
- 产品依赖由 `go.mod` 和 `go.sum` 管理，随程序和测试编译。
- gopls、govulncheck 等通过 `go:` 后端由 mise 安装。它们是开发 CLI，不写入产品 `go.mod`，也不成为发布程序依赖。
- `tools/` 下的检查器是仓库 Go 代码，可以复用运行时包；运行时代码和测试不反向依赖开发包。
- GoReleaser 编译六个发布目标（Linux、macOS、Windows 的 amd64/arm64），Syft 生成 SPDX；最终二进制不依赖 Go、mise、Node、Python 或 uv。
- 源码安装 `go install <module>/cmd/<name>@<version>` 只要求调用者提供兼容的 Go 工具链。

常用关系如下：

| 工具         | 归属             | 直接消费者                                                                                                                                     |
| ------------ | ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| Go           | 项目 mise 工具   | 构建、测试、`go run ./tools/...`、源码安装                                                                                                     |
| gopls        | 项目 mise 工具   | 当前 checkout 的 Go CLI 查询                                                                                                                   |
| govulncheck  | 项目 mise 工具   | 本地 security 任务和发布前漏洞扫描                                                                                                             |
| GoReleaser   | 项目 mise 工具   | 本地 snapshot、归档验收和人工发布                                                                                                              |
| Syft         | 项目 mise 工具   | GoReleaser 发布流程中的 SBOM                                                                                                                   |
| Node.js      | 项目 mise 工具   | npx 和 Markdown 文本检查                                                                                                                       |
| Python 与 uv | 项目 mise 工具   | uvx 入口和文本检查                                                                                                                             |
| gh           | 用户工具         | Issue、PR 查询或人工发布管理                                                                                                                   |
| rg           | 用户工具（可选） | 精确文本检索：优先使用宿主 `rg`，缺失时复用用户经 `mise` 安装的 `rg`（不写入项目 `mise.toml` 或 `doctor` 必需清单），均不可用时回退 `git grep` |

## 本地验证映射

GitHub 仅用于代码管理，不运行 Actions、远端 CI 或发布工作流。本地验证通过 mise task 组织：

| 本地任务                                                | 主要工具与验收                                                                |
| ------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `ci`                                                    | 聚合 doctor、check、test:race、test:fuzz、test:bench、release:check、security |
| `doctor`                                                | 全部 `[tools]` 与用户工具状态；环境与固定版本检查                             |
| `check`                                                 | Go、lint、文本工具、GoReleaser 配置；源码、契约和模板副本完整检查             |
| `lint:links`                                            | Go；受控 Markdown 本地相对链接与标题锚点（已纳入 `lint` 与 `check`）          |
| `test:race`                                             | Go、Node、Python、uv；竞态测试及测试内调用的文本任务                          |
| `test:fuzz` / `test:bench`                              | Go；短时 fuzz 和 benchmark                                                    |
| `release:snapshot` / `release:check` / `release:verify` | Go、GoReleaser、Syft；六目标 snapshot、归档验收及宿主安装                     |
| `security`                                              | Go、govulncheck；联网漏洞扫描                                                 |

开发者个人工具不进入基础验证必需工具集。当前只保证 Linux 验证通过；macOS/Windows 保留实现、build tag、
测试和发布目标，原生运行不在本地保证范围内。缓存只复用 mise、Go、lint、npx 和 uvx 的下载、工具环境或编译产物，
命中缓存不会跳过任何检查；缓存不包含应用状态、诊断文件或发布资产。

## 新增或升级工具

先按职责选择归属，再修改版本：

| 需求                                     | 应放置的位置                             |
| ---------------------------------------- | ---------------------------------------- |
| 跨平台、跨任务执行且需要稳定版本的 CLI   | `mise.toml [tools]`                      |
| 偶尔执行的 npm 或 PyPI CLI、格式器、插件 | `mise.toml [vars]`，通过 npx/uvx 调用    |
| 产品、测试或仓库 Go 工具使用的库         | `go.mod` / `go.sum`                      |
| 仅本仓库使用的静态检查、验收或生成逻辑   | `tools/` 下的 Go 命令，由 mise task 编排 |
| 个人编辑器、模型或凭据                   | 用户级安装；项目不配置或复制             |

升级项目工具时同步 README 受检版本表、doctor 预期和对应测试，再运行 `mise run setup`、
`mise run doctor`、`mise run lint:versions` 以及验证矩阵要求的检查。不得通过放宽版本、关闭自动安装检查
或把用户配置复制进仓库来绕过依赖问题。

## 诊断入口

```sh
mise current
mise run doctor
mise run lint:versions
```

`mise current` 显示当前 checkout 激活的版本；`doctor` 区分必需工具和可选的用户工具；
`lint:versions` 核对 TOML、README 和 Go 声明的一致性。
