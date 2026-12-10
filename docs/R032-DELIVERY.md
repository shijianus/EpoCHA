# R032 · 地狱档曲面留白交付

[实时试玩：曲面留白](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell&render_mode=relief) · [原版地狱档](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell) · [完整产品](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/)

R031 基线 `2149595948d876ecf39aed586007055f4b2aab51`；产品分支 `codex/r032-text-finalization`。R032 只新增一个地狱档静态实验候选 `relief/r032.1`。一条连续冷色曲面横过字身，浅色区域显示实笔画，深色区域留白；沿用字形保护、读序、264×96 尺寸及 64 KiB 上限。只允许有界重试，不回退到别的模式。前四档固定 R027，默认增强；地狱档不传模式也仍是 R027。历史候选折叠在进阶区，可用原链接进入。未改判分或缩小字符集。

## 实物

[24 张候选原尺寸拼图](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/research/r032/sheets/relief-gallery-24.png) · [逐张地址及哈希](r032-evidence/linux-delivery/visuals/development-24-index.json) · [24 行 R027／R030.2／R032 同尺寸对照](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/research/r032/sheets/development-24-three-modes.png) · [62 字符](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/research/r032/sheets/charset-62-three-modes.png) · [易混淆组合](https://8513-agrddwzirdph7xgmckzvdett74.instabox.tech/research/r032/sheets/ambiguities-three-modes.png)。这是与留出集隔离的开发样本；不是 24 次真人作答。

指定 Linux Chromium 公网截图：[桌面](r032-evidence/linux-delivery/visuals/final-desktop.png)、[375px](r032-evidence/linux-delivery/visuals/final-375.png)、[320px](r032-evidence/linux-delivery/visuals/final-narrow.png)、[横屏](r032-evidence/linux-delivery/visuals/final-landscape.png)。采集前等待图像就绪、弹窗不透明及布局稳定。窄视口不等于真机；截图不是正确兑换的证据。

## 验收

- **工程脚本 PASS；公网正确作答闭环未通过验收。** 首次调用用了 Go 1.27.1，在 vet 前置条件失败（rc=1）；切回批准的 Go 1.27.3 后，格式、vet、Linux／JS／Shell 守卫、评分器、UI 契约、全量单测、完整 race、静态构建及历史像素对账均 rc=0。未在 Windows 测试或部署。[实际命令](r032-evidence/linux-delivery/engineering/commands.txt)／[各项退出码](r032-evidence/linux-delivery/engineering/commands.tsv)。
- 两轮隔离测试（单测与 race 中的 Linux Chromium）均走真实服务端：14 个有效组合、7 个显示环境，候选换题、正确兑换和业务核验成功。测试侧使用私有作答工装，不是公网正确作答或真人数据。[浏览器原始结果](r032-evidence/linux-delivery/engineering/browser-unit.json)。
- 公网 HTTP：14 个合法组合，36 个非法组合被拒，非法替换不消费旧挑战；原有三个题型、素材和研究入口保留。[HTTP](r032-evidence/linux-delivery/public/http-result.json)／[研究与盲测探测](r032-evidence/linux-delivery/public/research-probes.json)。两次公网 Chromium 到达最后的读图检查点；均因未在时限内收到输入退出 1，未取得该题公网正确作答、兑换及业务核验的完整收据。[首次](r032-evidence/linux-delivery/public/browser-public.log)／[重试](r032-evidence/linux-delivery/public/browser-public-retry.log)。不将这两次超时解释成服务端拒绝正确答案。
- **视觉：交付候选，主观验收待用户试玩。** 500 个连续混合大小写／数字答案全部生成，500 次尝试，无剔除、无回退；含编码 p50 2.891 ms、p95 3.062 ms、最大 59.229 ms，最大 PNG 2,513 B。[稳定性原始摘要](r032-evidence/linux-delivery/machine/stability-summary.json)。
- **正式真人、现代视觉模型、辅助技术、非视觉等价和真机：NOT_RUN。** 不宣称 95% 首次识别率或 8 秒作答时间，不升级为 production-ready。

## 一次配对机器评估

100 个配对答案，每组 100 题，400/400 成功生成。每个答案配 R027 地狱档 A、R030.2 曲面 B、新候选 C、清晰对照 D。A 的 12 个公开帧全部纳入，共 1,500 个公开帧，固定模板 1,500 次、断网 Tesseract 5.3.4 两种配置共 3,000 次。生成／识别执行失败均为 0；畸形输出留在分母。下表为全帧投票、大小写严格的整题命中数：

| 配置 | A 原版 | B 旧曲面 | C 曲面留白 | D 清晰对照 | C 的 CER／位置大小写错／畸形串 |
|---|---:|---:|---:|---:|---|
| 固定模板 | 0 | 0 | 0 | 100 | 98.2%／11／0 |
| Tesseract PSM7 | 6 | 0 | 0 | 71 | 113.5%／2／94 |
| Tesseract PSM13 | 3 | 0 | 0 | 53 | 115.0%／1／92 |

C 的各配置 0/100 的 Wilson 95% 区间为 0–3.70%；不是零风险。B/C 整题成败没有不一致配对，逐配置 McNemar 精确 p=1。CER 含插入错误，可超过 100%；清晰对照也暴露出 Tesseract 的盲点。**没有证据说明 R032 比 R030.2 更抗 OCR。** 含编码生成 p95：A 40.031、B 1.957、C 3.059、D 0.477 ms；新曲面比旧曲面增加 1.102 ms（约 56%）。不据短样本宣称长期性能达标。[全量指标、置信区间与配对表](r032-evidence/linux-delivery/machine/ocr-summary.json)／[测量退出码](r032-evidence/linux-delivery/machine/measure-commands.tsv)。

## 交付身份与停止条件

指定主机 Debian 13.7、Linux x86_64，Go 1.27.3、Node 22.23.3、Chromium 154.0.8037.57。独立根 `/data/home/epocha-r032-20261209`；8513 的配置、数据库和日志独立，8508–8512 原实例保留。公测仅在沙箱和公开端口持续运行期间可用，不扩大正式平台支持范围。

| 对象 | SHA-256 |
|---|---|
| 冻结的 Git 原始源码归档 | `d055c317d804e7d6f8207b2ca8231d7af9e85b1c15bc15812ce1dc8199cb0842` |
| 与门禁实际输入对齐的源码归档 | `82197c703e2b8ca3c06708ffac9f5d15670e836b4d3e070cb9ece54ad09dc105` |
| 8513 运行的 CGO_ENABLED=0 二进制 | `64596f415fb978fe5f321934bb5a858632f6794d9a20653ea9c9771793edb793` |

复现时两份已测脚本采用 CRLF，其中页面脚本参与 embed；126 份输入逐字节对账，Linux 重建产物与最终门禁产物相同。[复现详情](r032-evidence/linux-delivery/engineering/reproduction.json)／[归档及二进制 SHA](r032-evidence/linux-delivery/engineering/reproduction.sha256)／[45 份 Linux 收据索引](r032-evidence/linux-delivery/SHA256SUMS)。

到此停止第三题视觉开发，不做第三轮参数修改，不重跑冻结留出集。保留实验身份与 R027 默认。正式收尾还需要公网正确作答收据及用户视觉确认；其后按 [CONTINUITY](CONTINUITY.md) 接续第四题图形计数，本次不开放 count。
