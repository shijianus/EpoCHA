# 2026-12-31 Instabox 公测部署收据

用户明确授权 `git push origin --all`、在指定 Instabox 部署并提供公网入口，并选择把尚未提交的 Texture R037.6 一并验证、提交和部署。

- [完整试玩首页](https://8543-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/)
- [Texture R037.6](https://8543-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=texture)
- [手电寻字 R040](https://8543-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=flashlight)
- [滑动显字 R039](https://8543-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=slide)

## 部署身份

| 项目 | 本次实际值 |
|---|---|
| 分支 | `codex/wip-r040-flashlight` |
| 被测、编译及运行源码 | `80f64a0084585c047cd18300191e8a1de5854f1b`，干净检出 |
| 源码快照 SHA-256 | `02cc8d3f1d6e06666ad9b28accf9469342f6efa69f1d83522928c7025c5d81c4`，`git archive --format=tar HEAD` |
| 二进制 | 12,394,656 B，`CGO_ENABLED=0`，`vcs.modified=false` |
| 二进制 SHA-256 | `be681f92a70a0f499fe446172c07dd31a9e2cdc815cda00a8a42e07fa59399a1` |
| 目标 | 指定 SSH 入口的 `instabox-epocha`，Debian 13.7 / Linux 6.18.60-instabox / x86_64，UID:GID 1000:1000 |
| 工具链 | Go 1.27.3、Node v22.23.3、Chromium 154.0.8037.57、Git 2.47.3 |
| 独立根目录 | `/data/home/epocha-r0376-release.uMeHoG61` |
| 监听与进程 | `127.0.0.1:8543`，PID `1949586`，由 `instabox-port` 发布公开 HTTPS |
| 运行数据 | 独立 `runtime/config.json` 与 `runtime/data/api.db`，随机新身份、精确新 Origin，未重用旧库 |
| 历史研究资产 | 只读使用 `/data/home/epocha-r032-restored-20261211/runtime/research`；历史结果未改标为本版测量 |

源码均在 Windows 本地工作树修改、提交并推送；Linux 从 GitHub 拉取并检出提交。Linux 仓库文件没有远程编辑或覆盖。构建缓存、临时文件、浏览器资料、运行数据和日志均在仓库外。没有删除旧部署、旧数据或占用进程，也未新增依赖或升级工具链。

本文件与接入文档在验证后追加，不为文档提交重建已验证二进制；运行版本始终以上述完整源码 OID 为准。

## Linux 实际检查

环境：`GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS=-mod=readonly`；固定 Go 1.27.3；复用已批准的模块与独立工程构建缓存；`TMPDIR` 指向本次根目录的 `tmp/`。以下命令在 Linux 检出根执行，`$r` 为上表独立根目录。

| 命令 | 实际结果 | 退出码 |
|---|---|---:|
| `gofmt -l -- *.go`，并断言输出为空 | PASS | 0 |
| `go vet ./...` | PASS | 0 |
| 逐个 `node --check web/*.js` | PASS | 0 |
| `node --test linux-policy.test.mjs r032-ui-contract.test.mjs docs/r032-score.test.mjs docs/r030-score.test.mjs experiments/visual-language/ocr/score.test.mjs` | 19 项 PASS，0 跳过；只测评分器逻辑，未运行 OCR | 0 |
| `CGO_ENABLED=0 go test -count=500 -run '^TestR037TextureLive$' .` | 500 次新题生成 PASS | 0 |
| `CGO_ENABLED=0 go test -count=1 -v -timeout=15m ./...` | 120 项顶层测试 PASS，0 跳过 | 0 |
| `CGO_ENABLED=1 go test -race -count=1 -v -timeout=15m ./...` | 120 项顶层测试 PASS，0 跳过 | 0 |
| `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$r/release/epocha-foundation" .` | PASS，Linux amd64 | 0 |
| `node docs/r040-binary.mjs "$r/release/epocha-foundation"` | 两个隔离实例，模式授权和内嵌资源检查 PASS | 0 |
| `instabox-port publish 8543 --public --name epocha-r0376-latest` | 公开 HTTPS URL | 0 |
| `node docs/r035-init.mjs "$r" "$base"` | 新配置与独立站点，11 种地狱档模式 | 0 |
| `curl -fsS --retry 3 --max-time 30 "$base/healthz"` | `foundation-preview` | 0 |
| `node docs/r031-http.mjs "$base" "$r/evidence"` | 15 组有效组合、49 组拒绝组合，替换保留及重放拒绝 PASS | 0 |
| `node docs/r029-browser.mjs "$base" "$r/evidence/browser-public" --public-ui` | Linux Chromium 公开 URL：15 组模式/难度、7 种显示条件、单选/换题/错答 PASS | 0 |

运行命令：`GOMAXPROCS=1 nohup "$r/release/epocha-foundation" -listen 127.0.0.1:8543 -config "$r/runtime/config.json" -db "$r/runtime/data/api.db" -research-dir /data/home/epocha-r032-restored-20261211/runtime/research`，标准输入为 `/dev/null`，日志写入 `$r/logs/server.log`。启动后核对 `/proc/1949586/exe` 等于本次产物路径。

普通与竞态两轮的真实 Chromium 回环测试均覆盖 Texture 小写答案正确兑换、业务核验和旧模式；正确答案仅来自隔离测试夹具。公网浏览器覆盖 entry/hold 真实闭环及文字题错答与换题；公网文字题人工正答为 **NOT_RUN**。

## 初次失败与本次边界

最初的未提交 WIP 已先保存为 `23ed73d`，Linux 专项红测失败：格式差异、旧 R037.5 断言、新字母集夹具不匹配、窄槽生成拒绝。先补 `d92691f` 契约红测，再修复旋转包络、四像素间距、相位缺口整数边界、诱饵与原始字形隔离及 J 的高度。保留至多四次生成与失败关闭规则。首轮全量还因稀疏检出漏了 `testdata/entry-brand-r006.html` 而 FAIL；从 GitHub 补齐 `testdata` 后，对最终产品提交完整重跑普通与竞态两轮，未跳过测试。

旧版“字内增强对比”、2×2 单元、小写高度差断言与 R037.6 大写纯相位契约冲突，已明确替换。旧版低频和频谱阈值未被记为本版通过。专项中观测到 25 个字符样本的模糊平均亮度差最大 0.8411、原尺寸偏离最大 18.1081；32 题的四像素重复指标最大 0.7734。这些观测没有构成本版统计验收。新版本二阶局部标准差专项、OCR/VLM、真人可读性、真机与辅助技术均 **NOT_RUN**；不宣称背景/字形的全部局部统计已经相等，不宣称抗自动化或生产准入。

工程测试 **PASS**；公开 URL 的 Linux 浏览器可达性 **PASS**；人工需求验收与抗 AI/OCR 未通过本轮验收。`experimental-visual`、`production_ready:false` 与正式 Linux/arm64 支持边界不变；未打完成标签。临时 Instabox URL 随该机器及服务存活，不承诺永久在线。

## 原始记录位置

Linux 上的 `$r/evidence/` 包含主机、命令与退出码、普通/竞态日志、两轮浏览器 `result.json`、公网 `http-result.json`、`browser-public/public-ui.json`、截图与 SHA256SUMS。整理包 `$r/deployment-evidence.tar.gz` 的 SHA-256 为 `1a056425675ac85d9767b16926c06ff4779e867f0c35017115018fe050c95ca4`。不包含配置、数据库、密钥或私有答案记录。

交付时追加状态：公网浏览器在 2026-12-31 10:55 UTC 已输出 PASS、退出码 0。随后取回证据包及最后存活复查时，指定 SSH 入口在握手前持续返回 `Connection closed`；普通 SSH、SCP 和既有代理路径均未恢复。因此本地没有原始证据包副本，最终存活复查记 **BLOCKED**。上述工程与公开 URL 的实际通过记录保留原时点，不据此承诺交付后持续在线，也未回退 Windows 接口或浏览器测试。
