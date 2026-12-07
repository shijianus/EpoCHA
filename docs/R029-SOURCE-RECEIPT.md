# R029 源码与运行身份收据

日期 2026-12-07。分支 `codex/r029-interactive-integration`。
基线 `080a83d78d29823d5934853336223d17c61db5be`；集成代码与验收证据提交
`b86efd177c158358ac6443196df01a5c56d06719`。本收据后续提交只补交付身份，不改变运行代码。

| 对象 | SHA-256 |
|---|---|
| 从 b86efd1 导出的运行源码/测试/工具快照 | `70d658661d931ff4a10aa54389b94b675cb41525f274cc857229196bb75b2ae8` |
| 8510 实际运行二进制（12,050,592 B） | `69d1a3ec20cf4ed7ad7a09ace8db7116fd8af22c64866bc5610f9227fff67b31` |
| 独立无机密 Linux 证据归档 | `b44d2ae850339373a1eae54530560a803a3d52ccb8de3f8e9271f45685bf3fa2` |

Linux `/data/home/epocha-r029-20261207/runtime-source.tar.gz` 对应首行。
快照包含全部运行 Go/web、测试与 testdata、go.mod/go.sum、Makefile、shell/Node 工具、
相关接续文档与实验源码；大型固定实验 PNG 和证据目录由 Git 提交与独立证据归档保存，
它们不参与产品构建。vendor 为目标机已有锁定依赖，另从已验证构建目录复制，未下载依赖。

快照以 `git -c core.autocrlf=false archive` 直接导出 Git 原始字节。
在新的 Linux `source-receipt/` 解包目录执行：

```sh
GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=vendor CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o ../release/source-rebuild .
cmp ../release/source-rebuild ../release/epocha-foundation
```

两条实际退出均 0，重建产物与 8510 运行产物逐字节相同。构建前另对照 84 个 Git 运行源码 Blob，零差异。
日志见 [source-rebuild.tsv](r029-evidence/source-rebuild.tsv)、[source-and-binary.sha256](r029-evidence/source-and-binary.sha256)
与 [runtime-blob-audit.json](r029-evidence/runtime-blob-audit.json)。

公测入口、文件修改清单、命令退出码、原服务保留状态与未测项见 [R029-INTEGRATION](R029-INTEGRATION.md)。
继续开发见 [CONTINUITY](CONTINUITY.md)。源码、运行目录、配置和数据库各自独立。
此处 checksum 表示文件身份，不是签名或生产安全资格认证。
