# R029 · 实时视觉候选集成

2026-12-07。开发基线 `080a83d78d29823d5934853336223d17c61db5be`，分支
`codex/r029-interactive-integration`。R027 `7bc9c3d` 是产品基线，R028 是独立静态研究；
旧 `main` 无共同祖先，不合并、不改默认分支。原工作区与两个现有服务保留。

## 实现契约

- 正式公开题型仍为 entry、hold、text-recognition；历史素材只作档案。
  核查发现旧 issue 路径可签发 catalog 中的素材；R029 增加引擎允许列表，归档仍可独立生成，禁止签发。
- text-recognition 增加可选 `render_mode`，缺省或 `r027` 保持原十二帧链。
  六种候选使用正常 Go 源文件，保留实验渲染算法与守卫；不依赖 overlay、样本、manifest、OCR 或真值表。
- 全局配置 `experimental_visual_modes` 与每站点 `visual_modes` 必须同时明确允许候选。
  空列表只允许 R027。未知模式拒绝；不复用 `mode` 的 visual 语义。
  站点模式策略改变会使该站点既有挑战和凭证失效。
- 候选为静态 264×96 PNG；`presentation:"static"`，不复制十二帧。
  R027 维持 1056×288、十二帧；仍限 65536 字节。SDK 可选 `renderMode`，旧调用缺省行为保持。
- 每次实时采样六位完整混合大小写数字及独立 CSPRNG 渲染 seed，最多四次守卫重采样；失败明确拒绝，
  不回退其他模式。答案只用于现有版本化 HMAC verifier，不出网、不落明文。
  实测发现同一宽字组合可能连续拒绝，因此每次重试重新抽取整题与 seed；算法和守卫本身不变。
- 复用原 PoW、挑战/凭证有效期、站点/Origin、原子替换及一次性兑换路径。
- 首页、第一题冻结文件和长按交互保持；文字试玩页增加允许模式选择、导航与静态说明。
  实验室、机器结果、真人盲测仍在独立 8509；盲测内容不修改。

## 验收记录

所有构建、检查、race、浏览器、公网验收仅在指定 Linux 执行。
本轮工程测试、公网可达性、用户需求验收、真人可读性及机器效果分别报告。
历史 R028 识别率不继承为新实时链路测量；真人、真机、辅助技术与新链路 M4 为 NOT_RUN。

## 代码提取与实验保护

| 职责 | 接续实现 |
|---|---|
| 六位字符输入 | 从原 `generateTextRecognition` 提取 `sampleTextAnswer`，保留 62 字符、三类混排及 24 次有界抽样 |
| 构成、五档与 PNG 前像素 | `visual_candidates.go` 的 candidateRender/Blend/Morph；仅移入实际字形合成和私有中间层 |
| 几何与像素守卫 | candidateValidate，保留 R028 阈值；不把守卫称为人群可读性验收 |
| 实时选择、随机重试、编码 | 新 `visual_modes.go`，使用现有模块的字体池、正常构建与 64KiB PNG 上限 |
| 实验数据导出、拼图、私有真值 | 原 export_test.go.txt 保留在实验目录，未导入服务 |
| 实验负向测试与行为对账 | 原 check_test.go.txt 保留；Linux 对账测试临时映射冻结算法，与正常编译模块比较像素/私有几何/指标/守卫 |
| 机器结果与盲测 | 原 REPORT、固定证据、gallery、识别器和私有真值目录均保持；服务不读取它们 |

采用现有 main 包内的正常 Go 模块文件，避免为同一字体池再建重复实现。
生产实现没有测试导出、静态清单、真值表、样本路径、OCR 程序或调试答案端点。

## 实际公测

- [完整产品首页](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [实时二维扰字：七模式、五档](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?render_mode=negative&level=classic)
- [简单确认](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/play)
- [变速长按](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/play/hold)
- [R027 动画基准](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?render_mode=r027)
- [历史素材](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/materials)
- [R028 静态对照](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [机器评估](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/results.html)
- [独立真人盲测](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/blind.html)

部署根 `/data/home/epocha-r029-20261207`，端口 8510，独立 runtime/config.json、
runtime/data/preview.db、logs/server.txt。运行 GOMAXPROCS=1；原 8508/8509 进程继续监听，
旧运行二进制 SHA-256 在发布前后逐项相同。未停止或修改旧服务、数据库、凭据。
当前为随指定主机运行的公测进程，未配置开机自启或永久托管。

## Linux 实测结果

Debian GNU/Linux 13，Linux 6.18.60-instabox x86_64，UID:GID 1000:1000；
Go 1.27.3 / GOTOOLCHAIN=local / GOPROXY=off / 锁定 vendor；Node 22.23.3，Chromium 154.0.8037.57。
生产构建 CGO_ENABLED=0；race 使用 Linux 已有工具链。

| 项目 | 结果 | 证据 |
|---|---|---|
| 格式、vet、完整单测、完整 race、JS/shell、Linux 守卫 | PASS | `evidence/full-check-release/commands.tsv`，每项实际退出 0，Go 使用 `-count=1` |
| 静态构建 | PASS | 12,050,592 B；SHA-256 `69d1a3ec20cf4ed7ad7a09ace8db7116fd8af22c64866bc5610f9227fff67b31` |
| 冻结 R028 与提取模块 | PASS | 360 组像素、私有几何、指标与守卫相同；另跑原 62 字符×六模式×五档及损坏负测 |
| 实时链 35 组服务端闭环 | PASS | 实际随机生成答案、严格判分、一次性兑换、错误 secret 不消费、业务确认 |
| 安全回归 | PASS | 模式/站点/题型/等级/Origin 允许列表、大小写与错答、过期、两句柄并发、撤销/替换、响应与挑战重放、私有字段 |
| 测试夹具真实 Linux 浏览器 | PASS | 单测与 race 中各执行一次 35 组正确作答；三题、素材、刷新、动画、横竖屏及成功回勾 |
| 跨来源 SDK | PASS | entry 真实 siteverify/重放；hold/候选真实取题与弹窗；错误消息、reset/destroy、应用 Origin |
| 公网 HTTP | PASS | 页面源码逐字节对账；35 个独立身份/图片；私有路径 404、非法 Origin 403、素材签发拒绝 |
| 公网 Linux 浏览器 | PASS | 35 组模式×档位、375×667 / 667×320、错答与刷新、第一/第二题闭环；公开实时题面读图输入后 redeem/demo verify 成功 |
| R028 公网入口 | PASS | 140 组模式/档位/视口，样本、机器页与盲测 UI；写入真人记录 0 |
| 用户视觉需求、真人可读性/难度标定 | NOT_RUN | 未用 agent 一次读图代替人群测试或用户验收 |
| 新链路 M4、其他浏览器、真机、辅助技术 | NOT_RUN | 保留 R028 历史结果，不继承安全结论 |

35 组浏览器自动正确作答使用测试服务内的真实生成器，在测试进程专用私有文件记录答案；
浏览器正常调用实际 API。公网运行二进制没有该夹具，公网成功题由 agent 阅读公开像素后正常输入。
单次读图仅验证工程闭环，不能计入真人盲测或抗机器测量。

短时批次：GOMAXPROCS=1，七模式各 25 题（共 175），全部成功。R027 最大 PNG 45,461B、
生成 p95 39.299ms；六候选最大 10,624B、各模式 p95 1.290–9.047ms。
发布后一次进程采样 VmRSS 23,876kB、VmHWM 28,484kB、Threads 6。
这些只是此主机此批次/时点，不是 1GiB 限额、长期稳态、满负载或容量验收。
Linux amd64 公测不扩大外层正式 arm64 支持范围。

## 失败与修正保留

初始缺模块缓存时明确失败，复用已有锁定 vendor 后得到预期红测；没有下载依赖。
CRLF 传输先触发冻结/品牌守卫，后恢复 Git 原始字节（没有更新冻结哈希）；
历史 shell 的 CRLF 同样由原始 Git Blob 修复。最终构建目录与 84 个暂存运行源码 Blob 全部相同。
首次 race 发现浏览器测试夹具在初始化前监听，改为同步就绪后处理请求；
同批发现轮廓宽字组合耗尽同一 seed 家族重试，改为四次整题/seed 重采样，不改守卫或降级体系。
跨站工装初次等待不足的失败记录保留，诊断及最终完整单测/race 成功。
所有初次失败日志保留在独立 Linux evidence 中，没有计入 PASS。

## 修改范围与接续

修改既有：.gitattributes（证据原字节/原空白保留）；README.md；api_contract_test.go；docs/API-INTEGRATION.md、DECISIONS.md、DESIGN.md；
engine.go、httpapi.go、letters_veil.go、server.go、sites.go；
web/hold-page.css、hold-page.js、hold.js、letters-frame.js、library.html、text-recognition.html。

新增：visual_candidates.go、visual_modes.go；visual_integration_test.go、visual_browser_test.go、visual_sdk_test.go；
docs/CONTINUITY.md、R029-INTEGRATION.md、R029-SOURCE-RECEIPT.md、r029-check.sh、r029-publish.sh、r029-browser.mjs、
r029-http.mjs、r029-sdk.mjs、r029-equivalence_test.go.txt；无机密交付证据另放 docs/r029-evidence。

删除文件 0。第一题冻结九文件、长按题面/服务算法、questions.go 的三题和历史 catalog、
实验目录的全部文件、旧样本/报告/资产、go.mod/go.sum 都没有修改。
共用宿主只为文字题转发可选 renderMode；默认长按流程不变。

已知限制：六候选为静态；五档没有真人标定；不承诺永久无重复或通用抗 OCR；
非视觉等价通道、真机与辅助技术未完成。没有新增依赖/系统安装/模型调用，没有完成标签。
后续接续命令及分支/实例关系见 [CONTINUITY](CONTINUITY.md)。

集成代码提交、源码快照/证据归档 SHA-256 以及从 Git 快照在 Linux 重建逐字节相同的运行产物，
见 [R029-SOURCE-RECEIPT](R029-SOURCE-RECEIPT.md)。
