# 模板升级

模板版本在 `.template-version`，当前为 0.6.0，与应用发布版本独立；同版本内的调整还须按来源提交识别。
初始化只对原始模板改名，不升级既有业务。新副本的 `.template-origin.json` 记录原模板、版本、目标身份和可确认的来源提交；
未知来源使用 unknown，同参数初始化保留来源字节，不拿派生项目 HEAD 冒充来源。无元数据的旧项目仍可构建检查。

## 升级前完成旧事务

在旧 checkout、旧工具和原参数下，先完成所有未终结的 `.template-init/` 事务，涵盖所有历史支持格式，
包括 format 2；不能仅因为新旧都叫 format 2 就用新工具续做。迁移受管文件路径会使旧 journal
不再对应新白名单。格式 1 同样先用旧工具恢复。备份业务及恢复现场，确认终态清理完成再合并升级。

相同参数重试先恢复；参数不同、摘要冲突、人工修改、未知内容或损坏日志会停下并保留现场。
命令目录移动只接受受管入口文件；额外文件、既有目标目录和不明确目录状态均拒绝，不覆盖或猜测。
不要删除锁或 journal 绕过保护。`.template-init.lock` 是常驻锁文件，是否占用取决于系统锁；
单文件同目录临时替换不等于跨文件/断电原子性。持久化提交完成或回滚完成终态后才逐个清备份，
最后删 journal；清理中断可继续，未知内容保留。临时路径由受管 journal 唯一推导，不能按前缀批量删文件。

## 历史布局迁移

历史版本曾移动入口、配置、测试及开发包。合并到当前模板时以这些最终位置为准：

| 职责                     | 当前位置                                                    |
| ------------------------ | ----------------------------------------------------------- |
| 程序入口、源码运行与安装 | `cmd/<name>/`                                               |
| 应用业务与公共机制       | `internal/app/`、`internal/base/`                           |
| 运行时外部进程           | `internal/command/`                                         |
| 开发工具与私有共享包     | `tools/<领域>/`、`tools/internal/`                          |
| 配置、集成测试与机器契约 | `configs/`、`test/integration/`、`test/testdata/contracts/` |

同步导入、静态入口识别、受管文件清单、GoReleaser main 和测试，不为迁移重建已移除的中间目录。
源码运行和安装使用 `cmd/<name>`；命令名限制见 [README](../README.md#创建新项目)。
历史快照缺失可读取旧 Git 路径，损坏文件和 Git 错误不能当作“没有基线”。

## 迁移到集中消息目录和英文默认值

对仍采用分散 JSON 消息或默认 zh-CN 的派生项目：

1. 默认语言改为 en。需要保留中文时显式使用 `--lang zh-CN` 或 `<PREFIX>_LANG=zh-CN`，flag 优先于非空环境变量；zh 仍为别名，不读取系统区域。核对依赖帮助、结果正文和 schema `lang.default` 的脚本，机器字段和退出码保持。
2. 将模块双语 JSON 迁入 `internal/locales/active.en.toml` 和 `active.zh-CN.toml`，使用完整消息 ID、同时维护两种语言，删除旧 Catalog 接线。通过 `locales.LoadBundle()` 加载共享只读 Bundle，每次调用创建 Localizer；帮助和成功结果使用严格 Format，Text/Render 仅作诊断兜底。
3. 自行维护的应用配置使用受管 TOML 和统一加载入口；工具配置、JSON 数据及协议保留原格式。不增加运行时翻译覆盖或 `[i18n]` 配置。
4. 核对显式中文和默认英文，并按[验证矩阵](development.md#实现与检查)检查。参阅[兼容记录](compatibility/changes/2026-11-02-i18n-config.json)，同步调用方和部署环境。

## 迁移到 0.3.0

先备份业务与来源记录，用旧工具完成未终结事务，再选择已审查的模板提交人工合并：

1. 按上面的当前布局迁移代码与测试；不要只搬目录而遗漏调用校验、Session 生命周期或受管清单。
2. 将旧 `config.yaml` 的 `log_level` 改为唯一 `config.toml` 的 `[logging] level`，归档示例改为 `config.example.toml`。不再自动读取、合并或转换 YAML；加载拒绝未知键、弱转换和非法范围，显式 flag > 非空环境变量 > TOML > 默认值。旧 `<PREFIX>_LOG_LEVEL` 优先于新 `<PREFIX>_LOGGING_LEVEL`，flag 最优先。
3. 默认日志由 warn/stderr 改为 info/file。需旧出口时显式配置：

   ```toml
   [logging]
   level = "warn"
   output = "stderr"
   ```

   none 关闭日志，Trace 默认 none、file 仅本地诊断 JSON。合并 Session 的登记、等待和收尾顺序，借用 logger/IO 不 Sync/Close。

4. 核对 XDG、Application Support/Caches、APPDATA/LOCALAPPDATA 等私有路径。`GO_CLI_STARTER_HOME` 必须为绝对根，改名 mycli 后使用 `MYCLI_HOME`；配置在根下，data/state/cache 分开。测试和示例同时隔离父子进程的此变量。
5. 早期 0.3.0 的默认 zh-CN 和模块 JSON 消息继续按上一节迁到当前实现。[CLI 基础记录](compatibility/changes/2026-10-30-cli-foundations.json)中的应用 v0.1.0→v0.2.0 是兼容决策，不代表已发布；模板来源和事务格式不因布局调整升级。

当前 API、配置和资源所有权见[设计指南](design-guidelines.md)，不运行 init 覆盖业务。

## 补全、帮助与 doctor 入口

合并四个 completion shell 子命令、独立 help/schema 和双语示例，保留 `completion <shell>`。
补全使用当前命令树，未完成的语言参数按有效参数、环境、en 兜底，普通调用仍严格校验；不读应用配置或创建诊断资源。
合并 app/doctor、Dependencies.Doctor 和结果 schema：空入口返回空数组并成功，真实检查由派生项目扩展，
已完成报告按 RequiredAvailable 决定 0/1，执行或渲染失败保持空 stdout。具体契约见[设计指南](design-guidelines.md#扩展-doctor)。

## 统一项目工具入口

将旧 `mise.agent.toml` 的固定版本 gopls 移入 `mise.toml`，删除旧配置和专用任务。
`setup:agent`、`doctor:agent` 改用 `mise run setup`、`mise run doctor`；gopls 使用 `mise exec -- gopls`。
同步工具入口、CI 缓存键和受检版本声明；不改用户级工具、凭据或个人配置。
统一 setup 和 doctor 的当前范围见[开发说明](development.md#协作与环境)，产品 CLI 的 doctor 与机器契约不变。

## 按领域整理开发任务

旧任务不保留别名，调用脚本改用当前名称：

| 原任务           | 当前任务        |
| ---------------- | --------------- |
| `i18n:check`     | `lint:i18n`     |
| `config:check`   | `lint:config`   |
| `doc:check`      | `lint:doc`      |
| `versions:check` | `lint:versions` |
| `rules:check`    | `lint:test`     |
| `init`           | `template:init` |

移除 `tools/dev` 总入口和 `tools/init`，检查归入 `tools/lint`，初始化与副本验收归入 `tools/template`。
同步自定义 CI 的工具测试路径、受管清单和包文档；共享能力只放在 `tools/internal`。
只读格式和版本检查纳入 lint，规则自测、契约、构建与模板验收纳入 check；漏洞扫描、发布和安全检查独立。
最终按[验证矩阵](development.md#实现与检查)执行对应检查；涉及发布验收时在最终提交后生成 snapshot，再 release:verify。

## 按需文本工具

从 mise 工具清单移除 npm/PyPI 文本包，将准确版本移到 `[vars]`；同步 npx/uvx task、Prettier 插件解析、doctor 和版本检查。
删除旧包安装布局探测及其测试，保留有效格式、语法、排除规则与只读回归。既有用户级安装无需卸载，不修改个人工具配置。
setup 继续显式准备 mise 工具与 Go 模块；npx/uvx 可在外部缓存按需下载，不再要求预热或禁止安装。
不在项目中生成 node_modules、.venv、package.json 或 npm 锁文件，检查不改写源码和配置。

## 迁移到 0.4.0：诊断契约

本节对应模板 0.4.0；准确来源提交以已审查 PR 或 Release 的完整提交 SHA 为准，不能仅凭版本号认定已同步。
先按本文完成旧初始化事务并备份业务，再人工合并；不对既有项目运行 template:init，不拿派生项目 HEAD 冒充模板来源。

1. 同步 fault 的 Diagnostic/Recovery、快照和敏感原因保护，再同步消息呈现、日志与 telemetry.RecordError 接线。原始原因仍能 errors.Is/As；对外文本会省略敏感解析值。字段与未知副作用语义见[错误规则](design-guidelines.md#错误保留结构文案在边界渲染)。
2. 同步 CLI JSON 模式预选、JSONL 诊断、Session RunID、收尾后最终错误及 Schema 发现。--json 的 stderr 从文本改为 JSONL，属于破坏变更：原有正则和整段 JSON 解析须改为逐行解析，按 type 选择 error/warning；普通日志仍用 event 等字段。成功 stdout、doctor 完成负向报告和退出码不变。
3. 同步领域阶段事件、错误诊断、双语消息、测试与契约工具。greet 阶段结束事件由 debug 改为 info，日志增加 error_details；使用日志过滤的消费者须核对流量和字段。保留自己的业务字段、配置及检查，不覆盖凭据来源或恢复逻辑。
4. 同步本次 AGENTS、设计与开发规范，参考脱敏 doctor 和部分完成夹具接入派生业务；空 doctor 默认仍不读配置、不联网、不创建诊断资源。
5. 更新契约快照和本项目兼容记录，隔离应用 HOME 后按[验证矩阵](development.md#实现与检查)运行对应检查。纯文档部分可单独同步，运行时错误类型、呈现、观测、双语资源和协议须作为一组验收。

应用兼容决策 v0.3.1→v0.4.0 与模板版本独立；实际发布由 v0.1.0 跳至 v0.4.0，升级旧程序还须检查本文前述 TOML、语言、路径和默认日志迁移。
来源记录与初始化事务格式保持，不把用户配置或诊断数据复制到模板。

## 迁移到 0.4.1：开发约束自动检查

此版本保持产品 CLI、配置、诊断协议和退出码，增加开发门禁；既有项目可能因原有旁路调用或缺失消息而不再通过 lint。

1. 人工合并 .golangci.yml 的入口规则、精确豁免及说明，保留目标项目自己的边界；改名模块需同步既有 loggercheck/depguard 身份。
2. 同步 tools/lint 的引用检查、目录解析、入口和回归夹具，以及 mise.toml 的任务说明。x/tools 继续固定 v0.51.0，仅改为直接依赖；按模块变更流程 setup、doctor。
3. 业务改用注入的环境、IO、logger、tracer；直接 Span.RecordError 改为 telemetry.RecordError。基础设施确需新入口时审查精确豁免并增加正反例，不关闭整类检查。
4. 为 DIAG001 报告的常量消息 ID 同步补齐两种语言。动态 ID、诊断继承及无 Code 的归一化包装保持原行为，仍须提供行为测试。
5. 同步协作、设计和开发说明；规则范围集中在[静态规则](static-rules.md)。运行完整 check 和宿主 race，核对改名副本同样执行规则和消息检查。

无需重新运行 template:init 或覆盖业务文件。同步时以 v0.4.1 标签的准确提交作为来源，人工记录本次合并范围；
不把派生项目 HEAD 写作模板来源，也不改写既有 .template-origin.json。

## 迁移到 0.4.2：工具版本与项目门禁

此版本保持产品 CLI、配置、诊断协议、机器接口和退出码不变，更新工具版本和静态门禁。

1. 按工具维护要求同步 Go 1.27.4、gopls、mise 工具及版本声明，运行 setup 和 doctor。
2. 同步项目命令规则、根级身份文档门禁、隐藏文件审计命令、模板删除前暂存说明和旧工作流清理规则。
   项目以 GitHub Issues 记录可执行工作；如删除本地 backlog，同步移除 `.github/PULL_REQUEST_TEMPLATE.md` 中的旧文件和编号引用，并在删除前由维护者处理仍有价值的条目。
3. 更新文本后运行 `fmt:text` 与 `lint:text`，最终运行完整 `check` 和 `mise exec -- go test -race ./...`，最后核对平台 CI。

无需重新运行 `template:init` 或用 `0.4.2` 覆盖业务文件。升级来源以 `v0.4.2` 标签的准确提交为准；
不把派生项目 HEAD 写作模板来源，也不改写既有 `.template-origin.json`。

## 迁移到 0.5.1：CI 关键路径与工具链边界

此版本保持产品 CLI、配置、诊断协议、机器接口和退出码不变，调整 CI 门禁位置并集中说明工具链所有权。

1. 同步 `.github/workflows/ci.yml`、`security.yml` 和 `release.yml`：需要工具子集的 job 通过 mise action 的
   `install_args` 只安装所需工具，随后下载 Go 模块，不再重复运行完整 setup；各 job 的工具范围见
   [工具链边界](toolchain.md#本地验证映射)，`platforms` job 仍安装全部 `[tools]`。
2. 采用新的 PR 门禁位置，作业分工见[维护清单](maintenance.md#本地验证与验收证据)；派生项目须同步
   Windows 的 `platform-tests`、`platforms` 作业（doctor、`lint:text` 和构建）。
3. 合并 `UV_TOOL_DIR`、文本工具外部缓存、浅 checkout 及契约基准按需获取等配置。
4. 增加并同步 `docs/toolchain.md`，并在 README 与 `docs/development.md` 登记工具链入口；按系统工具、用户工具、
   项目 mise、npx/uvx、Go 模块和仓库 Go 工具划分职责；不复制用户级工具、凭据、权限或个人配置。
5. 修改后运行 `fmt:text`、`lint:text`、`lint:workflow`、`lint:versions` 和完整 `check`。
   按维护清单在发布前验证 CI、snapshot 和归档；创建并推送标签后由 Release workflow 生成来源证明，
   发布后再校验。

无需重新运行 `template:init` 或用 `0.5.1` 覆盖业务文件。升级来源以 `v0.5.1` 标签的准确提交为准；
不把派生项目 HEAD 写作模板来源，也不改写既有 `.template-origin.json`。

## 迁移到 0.5.2：修正 0.5.1 升级说明

此版本不改变产品 CLI、配置和模板生成行为，也未新增迁移步骤，仅修正上一节的工作流与工具链描述。

已按 0.5.1 升级的项目只需重新核对上一节的作业、工具范围和来源证明时序，无需重复迁移、重新运行 `template:init`
或用 `0.5.2` 覆盖业务文件。升级来源以 `v0.5.2` 标签的准确提交为准，
不把派生项目 HEAD 写作模板来源，也不改写既有 `.template-origin.json`。

## 迁移到 0.6.0：移除客户端与工具集成配置并改为本地验证

此版本保持产品 CLI、配置、诊断协议、机器接口和退出码不变，移除开发客户端、MCP、工程技能工作流及固定 worktree
目录约定；保留 Linux、macOS、Windows 的跨平台实现和 amd64/arm64 六目标发布配置，删除 GitHub Actions 验证与发布工作流，
改由本地 mise 任务完成验证，且当前只保证 Linux 验证通过；固定 Go 版本升至 1.27.5，修复 Go 1.27.4 标准库漏洞。

1. 删除项目级客户端、MCP 和领域文档适配目录及文件：`.codex/`、`.opencode/`、`.serena/`、`.graphifyignore`、
   `tools/mcp/`、`tools/lint/opencode.go`、`tools/lint/opencode_test.go`、`docs/agents/`、`docs/adr/` 和根目录 `GLOSSARY.md`。
2. 从 `mise.toml` 删除相关任务、版本变量和 `taplo` 工具：`lint:opencode`、`mcp:check`、`mcp:serve`、`mcp:serve:opencode`、
   `graphify`、`graphify:build`、`graphify:update`、`graphify:serve`、`serena_version`、`serena_python_version`、
   `graphify_version`、`graphify_python_version`；同时移除 `actionlint`、`lint:workflow` 及工作流版本检查，新增或同步
   `test:race`、`test:fuzz`、`test:bench`、`security`、`release:snapshot`、`release:check` 和 `ci` 本地任务；同步 README 工具表、
   doctor、`tools/internal/toolchain`、`tools/lint/versions*` 和测试。
3. 删除 `.github/workflows/ci.yml`、`security.yml` 和 `release.yml`，GitHub 只保留代码管理；同步移除 `.github/CODEOWNERS.example`
   的 workflows 条目、`renovate.json` 的 `github-actions` 管理器和 `helpers:pinGitHubActionDigests`，以及
   `tools/internal/scaffold/scaffold.go` 的 workflow 受管条目。`release:verify` 恢复为六目标归档校验，`.goreleaser.yaml` 保留
   Linux/macOS/Windows 的 amd64/arm64 目标；从历史恢复 macOS 路径布局、`darwin` build tag、测试夹具和发布目标，保留现有
   Windows 实现、测试与错误消息，不删除多平台代码。当前只保证 Linux 验证通过，macOS/Windows 原生运行未验证。
4. 删除 `tools/internal/scaffold/scaffold.go` 的 `managedFiles` 中 `GLOSSARY.md`、`.serena/project.yml` 和 `tools/mcp/*`
   条目，移除相关测试夹具；同步 `.gitignore` 中 `/.worktrees/`、`/graphify-out/`、`/.serena/*` 与
   `!/.serena/project.yml` 条目。
5. 同步 `AGENTS.md`、`README.md`、`docs/development.md`、`docs/toolchain.md`、`docs/maintenance.md`、`docs/design-guidelines.md`，并拆出 `docs/static-rules.md` 与 `docs/ide-nesting.md`；
   将“安装发布程序”归入 `docs/maintenance.md`，`AGENTS.md` 明确外部 worktree 的 `MISE_TRUSTED_CONFIG_PATHS="$PWD"`、提交标题/尾注格式、分级验证门槛及 `rg` 归属。
6. 新增 `mise run lint:links` 检查受控 Markdown 本地相对链接与标题锚点（纳入 `lint` 与 `check`），并扩展 `lint:i18n` 检查 `Localizer.Format`/`Localizer.Text` 的静态常量消息 ID。
7. 修改文本后运行 `fmt:text`、`lint:text`、`lint:links` 和 `lint:versions`；常规 Go 变更运行 `check` 与 `test:race`，涉及工具链、发布或发版前终验在 Linux 运行完整 `mise run ci`。

无需重新运行 `template:init` 或用 `0.6.0` 覆盖业务文件。升级来源以 `v0.6.0` 标签的准确提交为准；
不把派生项目 HEAD 写作模板来源，也不改写既有 `.template-origin.json`。
