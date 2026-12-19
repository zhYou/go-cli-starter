# 维护清单

本文记录目标仓库须由维护者落实的托管、本地验证、发布和诊断操作。配置文件存在不代表平台功能已启用。
日常开发见[开发说明](development.md)，工作区和交付遵循[协作约定](../AGENTS.md)。

## 责任与审查

维护责任人：**待填写实际团队或账号**。发布负责人和安全报告接收人：**待填写**。

填写 [.github/CODEOWNERS.example](../.github/CODEOWNERS.example) 后复制为 CODEOWNERS，确认团队有仓库访问权限；
默认不启用占位账号。为 CLI 契约、初始化事务、本地验证和发布流程指定审查责任。

## 仓库管理员设置

- 为 main 设置规则集，要求 PR、审查和分支更新；远端不执行 CI，交付前核对本地验证结果。
- 保护 `v*` 标签，限制创建和修改权限；发布资产由维护者本地验收后人工处理。
- 按 [SECURITY](../SECURITY.md) 填写私密报告入口，启用对应功能，公布支持版本和响应安排。
- 安装或授权 Renovate。现有配置覆盖 Go、mise 工具及 npm/PyPI 版本变量，禁用自动合并及预发布更新；工具升级方法见[开发说明](development.md#修改模板与升级工具)。
- 不配置 GitHub Actions 权限、OIDC、attestations 或定时安全扫描接收人；GitHub 仅用于代码管理，不运行远端验证或发布工作流。

配置完成后记录实际设置及证据，不仅凭仓库文件宣称托管设置生效。

## 本地验证与验收证据

GitHub 不运行远端 CI、安全扫描或发布工作流；验证命令在本地执行。`mise run ci` 是完整本地验证入口，依次执行 `doctor`、`check`、`test:race`、`test:fuzz`、`test:bench`、`release:check` 和 `security`；各任务也可单独运行。
日常改动按[验证矩阵](development.md#实现与检查)分级执行：纯文字改动运行 `lint:text`、`lint:links` 与 `git diff --check`；
常规 Go/测试/配置改动运行 `check` 与 `test:race`（`go.mod`/`go.sum` 依赖变更另运行 `security`）；工具链或 Go 版本升级、打包发布改动或发版终验运行完整 `mise run ci`。

`mise run check` 包含 `lint`（含 `lint:links`）、测试、vet、模块元数据、构建、机器契约和模板副本验收；`mise run doctor` 检查环境与固定工具版本；
`test:race`、`test:fuzz`、`test:bench` 分别执行竞态测试、短时 fuzz 和 benchmark；`security` 联网扫描 Go 漏洞；
`release:check` 生成六目标 snapshot 并运行 `release:verify`。缓存与按需下载边界见[工具链边界](toolchain.md)。

契约比较在本地按交付基线显式执行：`mise run contract:check -- --against <基线>`；`check` 内已包含无基线契约检查。
交付前应在最终工作区运行完整验证，失败项不得以配置存在或启动成功替代。

当前只保证 Linux 验证通过；Linux、macOS、Windows 的 amd64/arm64 实现与发布配置保留，macOS/Windows 原生运行未在本地验证保证范围内。
交叉编译和归档结构校验不能替代对应平台的原生运行证据。

交付分别列出已完成的 Linux 本地验证、六目标发布构建和宿主安装结果；其他平台写明未原生验证。

## 升级和发布

升级模板先按[旧事务恢复要求](template-upgrades.md#升级前完成旧事务)完成恢复，再人工合并；
机器接口变化按[兼容性规则](compatibility.md)维护记录。模板版本与应用发布版本独立，记录本身不创建标签。

发布前按[示例隔离要求](development.md#测试与示例隔离)设置本次验证的应用 HOME，在最终提交后执行完整本地验证：

```sh
mise run ci
```

`ci` 已包含构建 snapshot 与归档验收；如仅需在后续提交后重新生成并验证发布产物，运行 `mise run release:check`。
核对 Linux/macOS 的 tar.gz、Windows 的 zip，共六目标归档及根目录配置示例、SPDX 和最终 checksums。
Syft 关闭 enrichment、远程许可证查询和更新检查，SBOM 完成后才生成最终摘要。
release:verify 核对版本、HEAD、归档清单和字节，使用隔离 mise 验证错误 SHA 失败、正确 SHA 安装成功，
再从绝对安装路径运行二进制；不改全局 mise，不把应用 HOME 当安装目录。后续提交须重建用于发布验收的 snapshot。

维护者确认后按需创建并推送版本标签，例如 `git tag v0.1.0`、`git push origin v0.1.0`；版本号按本次发布确定。
目标仓库须先配置自己的 GitHub origin。模板不包含远端发布或来源证明工作流；本地 snapshot 和校验结果由维护者人工分发。
解包前可在归档所在目录用 `sha256sum -c checksums.txt` 或 macOS 的 `shasum -a 256 -c checksums.txt` 核对摘要。
SPDX 描述构建依赖，不等于许可证合规结论；目标项目自行选择许可证。

## 安装发布程序

源码安装入口是 `go install <module>/cmd/<name>@<version>`，安装产物与命令目录同名。
直接解包前先核对同一发布批次的 `checksums.txt` 和 SPDX。发布程序本身无需 mise/Go。
应用 HOME 只存运行数据，独立于 `go install`、解包或 mise 的二进制安装目录。

若用 mise 管理，参照其 [HTTP 后端](https://mise.jdx.dev/dev-tools/backends/http.html)，
把下列占位符替换为选定版本、目标归档固定 URL 和该归档的真实最终 SHA-256，再显式安装。
本地归档可使用绝对 `file:///...` URL；每个目标归档的摘要分别填写，不要复用：

```toml
[settings]
auto_install = false
exec_auto_install = false

[tools."http:mycli"]
version = "<version>"
url = "<fixed-release-archive-url>"
checksum = "sha256:<archive-sha256>"
```

```sh
mise install http:mycli@<version>
mise which mycli
MYCLI_HOME="$(mktemp -d)" mise exec -- mycli version --json
```

安装 URL 的 version 只是选择标签，不能替代实际二进制 version/commit 验证。
`release:verify` 先核对六目标归档和 SPDX 最终清单，再在两个独立 mise data/cache 中验证错 SHA 明确失败与
正确 SHA 安装成功，解析绝对安装路径并运行 version/commit/help/schema/TOML。归档必须属于最终清单、
版本一致且 `metadata.commit` 等于当前 HEAD；发布验收在最终提交后生成 snapshot，后续提交须重建，旧产物会被拒绝。
以上占位安装示例是人工部署流程；自动验收使用实际 URL 和摘要，不会修改全局 mise 配置。

## 诊断排查

日志与 Trace 的格式、轮转和清理规则见[资源所有权](design-guidelines.md#日志trace-和异步工作的所有权)。
告警时检查路径、权限和空间，保留业务退出码，不为消除告警清空用户状态目录。
调查只收集必要且脱敏的事件字段，不公开密钥、完整 argv、环境或工具原始输出。
