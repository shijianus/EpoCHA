# EpoCHA 开发接续

2026-12-08 R031 接续：用户已纠正分类，视觉候选只可在 `hell` 选择，前四档固定原版。
以 DECISIONS R031 和 API-INTEGRATION 的 R031 章节为准，不能照历史 R030 五档候选矩阵重新开放。
本轮在现有 R030 工作区接续，上一轮已暂存成果保存为 `2b802d3`，新分支 `codex/r031-hell-visual`。
保留全部原部署，独立 Linux 根为
`/data/home/epocha-r031-20261208`、端口8512。本轮日志及交付见 R031-DELIVERY.md。

2026-12-08，R031。先读本文件、AGENTS.md、DECISIONS R031 与 R031-DELIVERY.md。
R030 与 R029 的源码、测量及收据完整保留。

## 源码关系

| 用途 | 分支 / 提交 | 处理方式 |
|---|---|---|
| 本轮产品接续 | `codex/r031-hell-visual`，基线 `2b802d3` | 仅地狱档允许视觉候选，其余四档保持原版 |
| R030 完整产品 | `codex/r030-adaptive-visual` / `2b802d3` | 从 R029 `dafa203` 接续；8511原实例保留 |
| R029 完整产品 | `codex/r029-interactive-integration` / `dafa203`；运行代码 `b86efd1` | 8510 保留，不替换 |
| 独立视觉实验 | `codex/visual-language-exploration`，`080a83d78d29823d5934853336223d17c61db5be` | 固定实验、报告和源码收据完整保留 |
| R027 完整产品 | `7bc9c3d4f17182a0672c75bba0d16dfc315106fe` | 8508 当前实例使用此轮源码，不替换 |
| 重启历史分支 | `codex/foundation-20261129` | 2026-12-07 回读远端已为 R027 `7bc9c3d`；R029 所记远端落后状态已过时 |
| 旧工程 | `origin/main`（检查时 `73f0bfd`） | 与 R029 无共同 Git 祖先；不强合并、不改默认分支 |

本轮产品工作区 `C:/Users/Smart Kevin/.codex/worktrees/r030/epocha`。R029 工作区保持干净且保留。
外层 `D:/Users/Smart Kevin/OneDrive/Desktop/epocha` 的未提交改动没有迁移或覆盖。
内层 restart/20261129 和 visual-language worktree 同样保留。

## 接续操作

Windows 仅执行 Git、编辑与打包传输；以下 Git 操作先确认工作区，不覆盖未提交内容：

```sh
git status --short --branch
git remote -v
git worktree list
git fetch origin
git log --oneline -10 origin/codex/r031-hell-visual
git switch codex/r031-hell-visual
git merge --ff-only origin/codex/r031-hell-visual
```

若远端有后续提交，核对差异再接续；发生分叉保留双方历史，不强推、硬重置或改写共享历史。
新检出可直接克隆该分支，不要从默认 main 新建产品工程。

从 Windows 打包给 Linux 时使用 Git 原始字节，避免 autocrlf 改写冻结文件和 shell：

```sh
git -c core.autocrlf=false archive --format=tar.gz -o r031-source.tar.gz HEAD
```

不要把 Windows 工作区的 CRLF 文件直接作为 Linux 冻结验收来源；先用 Git Blob 对账。

指定 Linux 主机已有 Go 1.27.3、锁定 vendor、Node、Chromium；不自动安装或升级。
在独立的新验收目录中执行：

```sh
export PATH=/data/home/.cache/epocha-go1.27.3/go1.27.3/bin:$PATH
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=vendor TMPDIR=/var/tmp
bash docs/r030-check.sh /absolute/new/r031-evidence
```

`r030-check.sh` 是本轮复用的完整门禁，记录每条命令退出码，检查普通编译、完整单测、race、真实浏览器和实验像素对账。
overlay 仅用于把冻结 R028 算法映射进对账测试，公测服务正常编译、正常运行，不依赖 overlay。
浏览器测试进程将真实生成答案写入测试专用私有文件，由 Node 在浏览器之外读取；
没有替换 API、固定正确答案、跳过服务器判分或在部署二进制增加调试答案端点。

## 公测与证据

当前 R031 部署、源码与产物身份、Linux 日志及限制登记在 [R031-DELIVERY](R031-DELIVERY.md)。
Linux 根为 `/data/home/epocha-r031-20261208`，独立8512；`runtime` 内含私密配置/库，禁止入 Git 或放进 research。
8508（R027）、8509（R028）、8510（R029）和8511（R030）为独立实例，不能停止、覆盖或复用其数据库、配置、日志和凭据。
R031的研究页只读复用R030公开数据，R030交付记录见 [R030-DELIVERY](R030-DELIVERY.md)。
`holdout-v2/public` 为 r030.2 的公开研究资料，`private` 永不发布。初轮 `holdout`、`development` 与稳定性 FAIL 仅属 r030.1。
新链五档未标定；动态候选被现有机器较容易识别，负空间零命中不构成通用安全结论。
`challenge_renders` 只存非敏感身份。回滚切旧二进制并保留附表，不回滚旧数据库快照；旧行身份未知。
聚合日志每分钟输出并在重启后清零；旧链 Attempts=1 仅表示已知下界，新链记录实际尝试数。
后续长期产品主线迁移或更改 GitHub 默认分支需另行授权。
