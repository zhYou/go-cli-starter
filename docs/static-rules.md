# 静态规则与开发探测

本文说明仓库自动静态检查的架构边界、入口规则、资源校验和覆盖范围；Linter 与 `revive` 的完整启用清单以 [.golangci.yml](../.golangci.yml) 为唯一来源，本文不重复罗列规则名。

## 配置与 Go 代码检查

`mise run lint` 依次执行 `lint:i18n`、`lint:config`、`lint:doc`、`lint:style`、`lint:versions`、`lint:links`、`lint:text`，再检查 Go 格式并运行 `golangci-lint run`。

- 局部 `nolint` 须指明检查器并用中文解释原因。
- 稳定协议和状态使用语义常量；同值不同语义可各自命名，不强行合并。
- `koanf` 仅可在精确的 `internal/app/config/load.go` 导入，且仅整体解码；禁用 typed/Must getter、`Get`、`Raw`、`All` 等绕过结构体的入口。
- `zap` 仅允许在 `internal/base/logging`，OTel SDK/exporter 仅允许在 `internal/base/telemetry`。
- `internal/base` 不得导入 `app`、`command`、`tools` 或 Cobra；运行时代码及其测试不得导入 `tools`，开发包内部可复用。
- `.golangci.yml` 纳入模板初始化的身份文件白名单；模块路径变更后继续匹配架构边界和 logging 包装器。

### 可配置、可观测、可诊断边界

错误提示包含规则标识及应使用的入口：

| 原则   | 自动检查                                                                                                           | 行为测试继续保证                                       |
| ------ | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ |
| 可配置 | 既有 `koanf` 导入与逐键读取限制；`CFG001`/`CFG002` 限制直接读取或枚举进程环境                                      | 默认值、覆盖优先级、严格校验及副作用前校验             |
| 可观测 | 标准日志包导入限制；`OBS001`–`OBS004` 禁止全局输出、退出、zap logger 和 OTel 全局入口；`TRACE001` 统一安全错误记录 | 关键阶段、耗时、结果、`run_id`、取消和诊断资源收尾     |
| 可诊断 | `DIAG001` 检查 `fault` 与 `Localizer` 的静态消息引用，双语目录检查保持生效                                         | 阶段和副作用准确、敏感内容边界、恢复建议及 doctor 行为 |

上述新增入口规则仅约束 `internal/` 下的手写生产代码，测试、`cmd/` 和 `tools/` 不受这些新增规则约束；既有架构与导入边界范围不变。精确豁免均以规则和完整路径同时限定，不按同名文件或整包放开：

- `CFG001`（`os.Getenv`/`LookupEnv`/`ExpandEnv`）：仅豁免 `internal/app/config/load.go`、`internal/app/cli/language.go`、`internal/base/paths/paths.go` 和 `internal/base/telemetry/environment.go`。
- `CFG002`（`os.Environ`）：仅豁免 `internal/command/process.go`。
- `OBS001`–`OBS004`：分别约束 `os` 标准流与 `Exit`、`fmt.Print*` 与内建 `print`/`println`（显式 writer 的 `fmt.Fprint*` 仍可用）、`zap.L`/`S`/`ReplaceGlobals`、OTel 根包的全局 provider/Tracer/Meter/诊断处理器入口。业务使用注入的 IO、`logging.Logger`、tracer 和环境依赖。
- `TRACE001`：仅允许 `internal/base/telemetry/diagnostic.go` 直接调用 `trace.Span.RecordError`；其他调用使用 `telemetry.RecordError`。

自动检查阻断确定的违规，不证明每项业务都记录了正确阶段或恢复建议；对应行为证据见[能力验证与交付证据](development.md#能力验证与交付证据)。第三方组件的隐式输出仍须用真实进程验收；检查不执行敏感数据流分析，也不要求每项能力新增配置或恢复动作。

### 关键规则取舍

- `errcheck` 同时检查显式丢弃的错误和未检查的类型断言。清理失败应返回、告警或在测试中断言；已由资源所有者报告的诊断错误可加精确中文说明。
- `Context` 放在首个参数，测试辅助函数也遵守；`thelper` 检查 `t`/`b`/`tb` 命名，不强制测试参数居首。
- `containedctx` 约束结构体保存 `Context`；OTel 固定接口与 Session 生命周期之间的桥接保留局部例外。
- `loggercheck` 检查 `Infow`、`Errorw`、`Debugw`、`Warnw` 和 `With` 的成对键值，键须为字符串。
- `revive` 的 `indent-error-flow` 保留原变量作用域；`import-shadowing` 防止局部声明遮蔽导入包名。
- `testifylint` 关闭 `float-compare` 以精确比较 JSON 解码的 `float64` 整数码与计数；`modernize` 关闭 `omitzero` 以保留 JSON 零值、`nil` 和空容器的省略行为。

完整参数与 `govet`/`funcorder`/`goconst` 等细项配置以 [.golangci.yml](../.golangci.yml) 为准。

## 仓库专用 Go 检查器

### 源码风格与规则自测

- `mise run lint:style` 直接解析所有平台的 Go AST，检查具名、匿名、泛型结构体和外部测试包中的字段逐项声明，不限制函数参数或返回值的合并声明。扫描跳过 `testdata`、`vendor`、隐藏或下划线开头的目录与源码、根 `bin`/`dist` 和生成代码，拒绝符号链接 Go 源文件。
- `mise run lint:test` 在临时模块运行真实类型分析，验证架构、`koanf`、日志键值、错误处理、入口边界和 `revive` 规则的违规与合规 fixture；模板改名后的副本也运行该检查。它仅纳入 `check`，不作为普通 `lint` 依赖。

### 双语消息与静态引用（`lint:i18n`）

`mise run lint:i18n` 检查 `internal/locales/active.en.toml` 与 `active.zh-CN.toml`：

- 目录非空，消息 ID 不重复，字段与消息内容有效，模板语法正确；两种语言的 ID 和模板参数集合一致，复数形式的参数按并集比较。每条消息必须有 `other`，允许 `description` 和 `zero`、`one`、`two`、`few`、`many`。
- 支持直接字段、根别名、括号、`if`/`with`/`range`、被调用的非递归命名模板，以及根对象上字符串字面量或可静态确定的字面量变量 `index`（管道字面量键也可识别）。`and`/`or` 仅在各值均可确定为根对象时视为根别名。
- 根对象的动态 `index` 键、无法确定的字段/链/模板上下文、控制结构或其分支内的变量赋值，以及嵌套管道中的变量声明或赋值会报错；子对象上的动态键不引入额外根参数。
- 通过固定版本 `go/packages` 的类型信息检查当前 Go 构建上下文中 `cmd/` 与 `internal/` 生产代码的静态消息引用（`DIAG001`）：
  - `fault.Definition.Code` 与 `fault.Recovery.Code`（显式结构体初始化、无键初始化、普通字段赋值、提升字段、导入别名、类型别名、字符串常量拼接及类型转换）；省略或空 `Definition.Code` 的归一化包装不新增引用，`Recovery.Code` 不能为空。
  - `(*messages.Localizer).Format` 与 `(*messages.Localizer).Text` 的编译期字符串常量消息 ID 参数（支持方法调用、嵌套提升接收者、类型别名和方法表达式）；动态值与无关同名方法跳过，空字符串常量报错。
- 测试、`testdata`、生成代码和非当前构建文件不检查引用；模块以只读模式加载，不执行产品逻辑，也不重写 `go.mod`/`go.sum`。动态值、跨函数传播及业务语义由领域测试保证。

### 受管应用配置（`lint:config`）

`mise run lint:config` 递归检查 `configs/` 应用配置、`internal/locales/` 语言资源，以及根目录登记的 `config.toml`、`config.example.toml` 和同名 JSON/YAML 变体。

- `configs/config.example.toml` 必须存在；`configs/` 仅接受 TOML，`internal/locales/` 接受 TOML 和 Go 文件。两处直接子目录 `testdata/` 会跳过；其他受管文件须为普通文件，拒绝符号链接，扩展名不区分大小写。
- 应用 TOML 禁用环境变量覆盖并经 `config.Load` 校验语法、未知键、类型和值域；语言 TOML 检查语法，消息语义由 `lint:i18n` 检查。
- 新增应用配置放入 `configs/` 并经 `internal/app/config/load.go` 加载；确需其他路径时先登记到 `tools/lint/config.go`。工具配置及业务/测试/契约 JSON 不纳入扫描。

### Markdown 本地链接与锚点（`lint:links`）

`mise run lint:links` 用纯 Go 检查受控 Markdown 文件的本地相对链接、图片路径、引用式链接定义与标题锚点：

- 扫描跳过 `.git`、`vendor`、根 `bin`/`dist`、`tools/lint/testdata`、下划线目录以及除 `.github` 外的隐藏目录，显式覆盖 `.github/*.md`；拒绝符号链接 `.md` 文件。
- 跳过围栏代码块（` ``` ` 与 `~~~`）、行内代码、转义方括号、外链协议（`http://`、`https://`、`mailto:` 等）和空目标（空链接由 `markdownlint` 的 `MD042` 检查）。
- 相对路径不得越出仓库根目录，也不接受以 `/` 开头的仓库绝对路径；带 `#anchor` 的 `.md` 目标校验 GitHub 风格中英文标题锚点（大小写归一化，同名标题支持 `-1`、`-2` 后缀，支持 URL 百分号解码）。
- 该任务独立于 `lint:text`（保持 `lint:text` 可在无 `go.mod` 的纯文本夹具中运行），已纳入 `lint` 与 `check`。纯文字改动需同时运行 `lint:text` 与 `lint:links`。

## 维护说明

所有上述检查均为只读，不会自动安装工具或改写源码；`fmt:go` 使用 `golangci-lint fmt`（gofumpt、goimports、golines）显式格式化。本地验证与平台覆盖边界见[维护清单](maintenance.md#本地验证与验收证据)。
