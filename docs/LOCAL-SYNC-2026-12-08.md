# 2026-12-08 本地完整源码保存与产品分支关系

用户要求：将本地完整成果进一步更新到远端，禁止覆盖已有版本。

## 当前可运行产品

最新产品分支为 `codex/r031-hell-visual`，提交 `2149595948d876ecf39aed586007055f4b2aab51`。
检出目录 `C:/Users/Smart Kevin/.codex/worktrees/r030/epocha`，Linux 公测端口8512。
其目录根就是独立产品源码根，包含全部Go源码、web、检查脚本、文档与公开Linux证据；不是旧工程下的子目录。
完整产品入口、工程验证及产物身份在该分支的 `docs/R031-DELIVERY.md`。
当前分支的普通单测、完整race、静态构建、跨来源SDK与Linux公网浏览器已通过；这次Git同步没有改变运行代码。

历史产品依次保留：`codex/foundation-20261129`（R027）、`codex/visual-language-exploration`（R028）、
`codex/r029-interactive-integration`、`codex/r030-adaptive-visual`，各自原分支和部署不被替换。

## 旧工程尚未提交的本地成果

外层旧工程与独立产品的Git祖先不同。原工作区父提交为
`36e52762cafbe16e53543ac5abe433de51bef313`（`p0-p1-production-hardening-next`）。
已有修改包含 text-image-v4 的渲染、注册、管理/API/dispatch接入、开发命令、测试和设计文档。
另保存原有两张参考PNG及 `internal/generator/textimage_v4_test.go`。

上述成果保存在 `codex/wip-local-sync-20261208`，仅作为完整源码WIP快照：
不改旧功能分支指针，不并入main或R031，不宣称它通过了本轮工程验收。
旧工程这批改动本轮未运行构建、单测、race或视觉评测，状态为NOT_RUN。
R031的测试结论不能用于这批旧代码，也不能把旧代码的32字符题型当成R031的62字符题型。

## 本地文件边界

`.playwright-mcp/` 是浏览器临时会话输出，`cookies.txt` 是本地Cookie文件，`artifacts/` 是传输归档和临时评测产物。
它们完整保留在本地但不进入Git。正式公开证据已在产品分支的docs证据目录保存。
`restart/20261129` 是已有独立Git检出及其worktree主仓，不将它作为旧工程的嵌套gitlink或复制品再次提交。
密钥、配置、数据库和凭据继续沿用既有排除规则；本次不删除任何本地文件。

同步只使用普通push、已证明为快进的本地分支更新和远端OID回读；不强推、不重置、不移动或删除既有标签。
