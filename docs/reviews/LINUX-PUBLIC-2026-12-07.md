# Linux 重新公测 · 2026-12-07

用户要求“严格禁止任何Windows测试、禁止任何Windows部署展示”并重新部署 Linux 公测。本轮工程检查和
公开交互检查通过，**视觉需求仍待用户验收**。没有因此认定题型效果或生产准入通过。

- [公测首页](https://8506-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [雾纹字母五档](https://8506-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters-veil)
- [旧 R024 对照](https://8505-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters-veil)

## 环境与发布身份

指定目标为原 Linux 实例：Linux 6.18.60-instabox x86_64，UID:GID 1000:1000，Go 1.27.3
linux/amd64，Node 22.23.3，已有 Chromium。未新增依赖、未安装系统组件、未升级工具链。
Node 22 是本公测检查脚本实测环境，不声称已执行外层发布门禁要求的 Node 24 / Linux arm64 完整验收。

部署目录 `/data/home/epocha-linux-public-20261207/`，源码在 `app/`，产物在 `release/`，
独立配置/数据库在 `runtime/`，命令及浏览器证据在 `evidence/`。使用新端口 8506，经平台 HTTPS
入口公开；旧实例、数据和端口保留。入口随目标实例运行，不是项目自有域名/TLS 或开机自启验收。

本次发布为 `restart/20261129` 当前 R024 工作树快照加 Linux 平台守卫；没有修改视觉参数。
工作树含既有未提交开发，不能把 HEAD 当成本次完整源码身份，使用源码包哈希绑定：

冻结发布快照后仅更新公测链接与交付文档；这些文档回填不代表重新构建或改变已运行二进制。

| 产物 | SHA-256 / 大小 |
|---|---|
| `source-final.tar.gz` | `76522d396bc688cc43c58458eb8b89dfb87a3fd332c5c48d767f328e811ee623` |
| `epocha-foundation` | `f87793dbbe4750070645f3b71f60fb46a21de3b3153d6a09fd00bdbe7ee14003`；11,976,864 B |

部署二进制 `CGO_ENABLED=0`。二进制哈希与 R024 相同：本轮只改变文档和开发/部署入口的 Linux
守卫，不改变内嵌运行时代码。公开 HTTP 检查逐字节对账首页、雾纹页、`hold.js` 和
`letters-frame.js` 与快照源码；进程 `/proc/PID/exe` 与二进制哈希再次核实。

## 检查结果

| 检查 | 状态 | 证据 / 原始退出码 |
|---|---|---|
| Linux 平台规则红测 | FAIL（预期红测） | 外层与公测工程旧入口均真实返回 1；随后守卫实现转绿，旧失败保留 |
| 外层 Node 工具回归 | PASS | 27 项，0 skip；`root-regression.txt`，命令 0 |
| 公测完整 `make check` | PASS | gofmt、vet、单测、`CGO_ENABLED=1 go test -race -count=1 ./...`、前端语法及平台回归；make 0 |
| 独立模块与 shell 语法 | PASS | `node --check` / `bash -n`，0 |
| 静态构建 | PASS | `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' ...`，0 |
| Linux 公网 HTTPS | PASS | 健康与源码对账、五档 PNG/大小写契约、旧通道拒绝、管理路径 404；确认发布命令 0 |
| Linux Chromium 公网交互 | PASS | 五档、375×667 与 667×320、焦点恢复、减少动效、暂停/恢复、换题、错答拒绝；最终 0 |
| 正确作答与业务闭环 | PASS | 地狱档按公开图片读取后通过正常键盘输入；redeem 200 + demo/verify 200，入口 accepted |
| 用户对视觉需求的验收 | 待用户验收 | 本轮不以工程 PASS 代替用户意见 |
| 真人盲测、真机、现代 OCR/多模态 M4 | NOT_RUN | 未因重新部署继承历史数字 |
| 正式 arm64、完整发布门禁与生产批准 | NOT_RUN | 本轮仅 Linux amd64 工程公测，`production_ready:false` |

所有执行均发生在 Linux，包括 HTTP 探测、浏览器及截图。Windows 只编辑、Git、打包、SSH 与回收证据。
浏览器按公开 HTTPS URL 访问，未向页面或浏览器下发凭据，也未读取私有答案/verifier。

## 失败与复跑

保留首次完整检查、发布和两轮浏览器的失败记录：

1. 新平台回归错误假定嵌套 make 不打印目录提示；修正测试命令的输出选项后完整 `make check` 重跑成功。
2. 初次启动检查在 `nohup` 完成 exec 前读取进程身份而失败。实例实际上已启动；随后核对真实可执行路径、
   二进制哈希及健康后才发布公网，未重启或覆盖配置。
3. 浏览器测试先于模态显示发送 Escape，焦点恢复超时；工装增加“模态可见 + 输入已获焦”检查后重跑成功。
4. 下一轮按图片误读的答案被真实服务器拒绝。保留该失败；最终重新取题、正常输入后兑换和业务核验成功。
   这不是真人可读性测量，不据此推算人类通过率。

## 宪法与防复发

外层与公测独立工程 `AGENTS.md` 均写入原句；ADR-042 / R025 覆盖旧 Windows 诊断许可。
Windows CI 已从工作流源码撤销，外层 Make、Node 测试/发布入口和公测 Make、启动/部署/shell、浏览器
入口加入 Linux 平台检查。负向测试在 Linux 模拟非 Linux 平台，不在 Windows 实际执行测试。
本轮未核验远端 CI 运行结果，不能把工作流文件改好或 push 成功说成 GitHub 已运行通过。

已推送并用 `git ls-remote` 回读：公测快照 `40034acdab50283946d7016687f8ecf794f71c24`
位于 `codex/foundation-20261129`；外层宪法与平台守卫首提交
`2af81d3f48f515fb4ce37e7df792fc7d942bb978` 位于 `p0-p1-production-hardening-next`。
公测工程工作树已清洁；外层其他既有开发改动保持未提交，未夹带进本次政策提交。未改 main 或阶段标签。

## 可追溯证据

回收包只含非机密日志、摘要、哈希与 Linux 截图，不含配置、数据库、答案输入文件或凭据。
原始日志在 Linux 上复制为 `.txt` 供 Git 保存，内容不改；`SHA256SUMS` 核对这些副本，
`SHA256SUMS-RAW` 保留目标机原 `.log` 路径的清单。

- [机器可读汇总](linux-public-evidence/2026-12-07/summary.json)
- [命令起止与退出码](linux-public-evidence/2026-12-07/commands.tsv)
- [完整工程检查](linux-public-evidence/2026-12-07/check.txt)
- [最终浏览器记录](linux-public-evidence/2026-12-07/browser-final/browser.txt)
- [Linux 浏览器成功截图](linux-public-evidence/2026-12-07/browser-final/browser-verified.png)
- [证据 SHA-256 清单](linux-public-evidence/2026-12-07/SHA256SUMS)

哈希用于快照追溯，不是签名、生产批准或保密保证。
