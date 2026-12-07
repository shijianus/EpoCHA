# EpoCHA 开发接续

2026-12-07，R029。先读本文件、AGENTS.md、DECISIONS R029 和 R029-INTEGRATION.md。

## 源码关系

| 用途 | 分支 / 提交 | 处理方式 |
|---|---|---|
| 本轮产品接续 | `codex/r029-interactive-integration`，基线 `080a83d78d29823d5934853336223d17c61db5be` | 后续产品修改从此分支检查并接续 |
| 独立视觉实验 | `codex/visual-language-exploration`，`080a83d78d29823d5934853336223d17c61db5be` | 固定实验、报告和源码收据完整保留 |
| R027 完整产品 | `7bc9c3d4f17182a0672c75bba0d16dfc315106fe` | 8508 当前实例使用此轮源码，不替换 |
| 重启历史分支 | `codex/foundation-20261129` | 本地为 R027，远端目前仍为 `0aba9d6`；不能假设远端分支名已指向 R027 |
| 旧工程 | `origin/main`（检查时 `73f0bfd`） | 与 R029 无共同 Git 祖先；不强合并、不改默认分支 |

本地产品工作区 `C:/Users/Smart Kevin/.codex/worktrees/r029/epocha`。
外层 `D:/Users/Smart Kevin/OneDrive/Desktop/epocha` 的未提交改动没有迁移或覆盖。
内层 restart/20261129 和 visual-language worktree 同样保留。

## 接续操作

Windows 仅执行 Git、编辑与打包传输；以下 Git 操作先确认工作区，不覆盖未提交内容：

```sh
git status --short --branch
git remote -v
git worktree list
git fetch origin
git log --oneline -10 origin/codex/r029-interactive-integration
git switch codex/r029-interactive-integration
git merge --ff-only origin/codex/r029-interactive-integration
```

若远端有后续提交，核对差异再接续；发生分叉保留双方历史，不强推、硬重置或改写共享历史。
新检出可直接克隆该分支，不要从默认 main 新建产品工程。

从 Windows 打包给 Linux 时使用 Git 原始字节，避免 autocrlf 改写冻结文件和 shell：

```sh
git -c core.autocrlf=false archive --format=tar.gz -o r029-source.tar.gz HEAD
```

不要把 Windows 工作区的 CRLF 文件直接作为 Linux 冻结验收来源；先用 Git Blob 对账。

指定 Linux 主机已有 Go 1.27.3、锁定 vendor、Node、Chromium；不自动安装或升级。
在独立的新验收目录中执行：

```sh
export PATH=/data/home/.cache/epocha-go1.27.3/go1.27.3/bin:$PATH
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=vendor TMPDIR=/var/tmp
bash docs/r029-check.sh /absolute/new/r029-evidence
```

`r029-check.sh` 记录每条命令退出码，检查普通编译、完整单测、race、真实浏览器和实验像素对账。
overlay 仅用于把冻结 R028 算法映射进对账测试，公测服务正常编译、正常运行，不依赖 overlay。
浏览器测试进程将真实生成答案写入测试专用私有文件，由 Node 在浏览器之外读取；
没有替换 API、固定正确答案、跳过服务器判分或在部署二进制增加调试答案端点。

## 公测与证据

当前部署、实际提交/产物身份、Linux 日志与已知限制统一登记在 [R029-INTEGRATION](R029-INTEGRATION.md)。
8508（R027）和 8509（R028）为独立实例，不能停止、覆盖或复用其数据库、配置、日志和凭据。
后续长期产品主线迁移或更改 GitHub 默认分支需另行授权。
