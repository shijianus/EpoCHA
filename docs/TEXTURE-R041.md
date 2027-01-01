# Texture R041 修改与验收状态

> 2027-01-01 续测：指定 Linux 已恢复，候选 `6c8d8eb` 已部署并由 Linux 浏览器验证公开 URL。L1/L2 PASS，L3/L4 FAIL；见 [最新部署收据、实际数值与公网链接](DEPLOYMENT-R041-2027-01-01.md)。下方 2026-12-31 BLOCKED 记录按原时点保留。

2026-12-31，修改对象：r040 工作树中 `text-recognition / hell / texture`。**源码候选，未验收、未部署。**

指定 SSH 入口多次在握手阶段关闭/重设。最后执行：

```text
ssh -o BatchMode=yes -o ConnectTimeout=20 -o ConnectionAttempts=1 -p 2222 ibssh_ddxbqgy4mxfqnrtm4e6kpqpoc4@ssh.instabox.sh 'uname -a; go version; node --version'
Connection closed by 198.18.1.36 port 2222
SSH_RC=255
```

本轮没有进入远端 shell，未测得当前主机 OS/架构/工具链；没有执行构建、格式/静态/语法检查、单测、race、PNG 导出、浏览器或 L1–L4。Windows 仅编辑和 Git/SSH。不能提供本轮产物哈希、Linux 样本或已通过的统计值，不能继承旧部署证据。源码需先推送新 GitHub 分支，再由指定主机拉取检出；禁止在目标机修改源码，包括格式修复。格式差异须从 Linux 输出带回本地修改后再次提交。

## 最终候选参数（配置值，非实测值）

| 参数 | 动态主轨 | 静态实验轨（仅离线） |
|---|---|---|
| 尺寸 | 264×96，原尺寸显示；窄框按比例缩小 | 264×96 |
| 字元 | `34679ACDEFGHJKMNPQRTUVWXY`，25 个，固定六位 | 同左 |
| 判分 | ASCII 转大写，整串精确；保留已签发旧含 8 答案 | 只生成对照，不签发线上题 |
| 字体 | 内嵌 Go Bold / Go Mono Bold 无衬线 | 同左 |
| 字高 | 62px，64.6% 画布高；有轻微旋转包络 | 基础 62px |
| 配色 | `#888888` / `#C8C8C8`；灰差 64 | 同一色对，字与干扰同色 |
| 纹理 | 独立公平二值样本，2×2 原生像素颗粒；不固定交错 | 线框与 95 条 4–14px 短弧 |
| 运动 | 30FPS 目标；背景左移 2px/帧；六字右/下/上交替，同速 | 无 |
| 寿命 | 每场每帧 20% 概率重抽；实际位翻转期望约 10% | 无 |
| 旋转/错落 | ±5° / ±2px，0.7px 轻波浪 | ±14° / ±7.44px，0.7px 轻波浪 |
| 线宽/缺口 | 不适用，二值概率覆盖平滑轮廓 | 2.2px 平头描边；弧长缺口目标 15–20%，7–11px 随机间隔 |
| 图集 | 服务端 30 帧，4×8 格；两格填独立噪声；PNG 既有 64KiB 上限 | 单帧另导出，不附在动态 API 中 |
| 生命周期 | rAF 按经过时间选帧，1 秒循环；后台停播；暂停清图；销毁取消 | 离线函数，独立随机布局 |

2×2 颗粒内部必然有空间相关性。实现不声称逐像素 i.i.d.，也不声称任何单帧严格零互信息、阻止光流/帧差、0.5 秒真人秒读或无眩晕。32 格图集中只播放前 30 格，循环存在时间周期。完整图集是攻击者公开材料。

UI 的原「静态实验模式」按钮原本是禁用的状态标签。本轮保留按钮结构，改为播放/暂停隐藏，不增加同题静态切换。原因是把同答案线框送给浏览器会直接破坏动态主轨的研究目标。减少动态偏好先隐藏题图，用户可主动播放；非视觉等价通道仍未实现。

## 门禁与实际结果

实现了原生 Go 诊断（无新依赖），固定 6 个合成样本 × 连续 15 帧；同样本不冒充独立 15 题。结果文件见 [blocked JSON](r041-blocked.json)。

| 门禁 | 检查/界限 | 本轮数据 | 状态 |
|---|---|---|---|
| L1 | σ4 高斯模糊，内外均值差 <1.5 | null | BLOCKED |
| L2 | `sqrt(Gσ(I²)-Gσ(I)²)`，内外均值差 <1.5 | null | BLOCKED |
| L3 | 每帧 FFT 双峰能量占比 <1%；8 方向 Gabor（3.2px 波长）与 mask/轮廓相关 <0.15；2×2 棋盘核绝对响应及 1/2/4px 单元的有符号相位解调相关均 <0.15 | null | BLOCKED |
| L4 | 内外二值分布差 <3%；归一化二值熵 >0.98 bit；2/4px 滞后相关绝对值 <0.06；相邻帧变化率差 <2 个百分点；10 帧均值图 σ4 后内外差 <1.5 | null | BLOCKED |
| 轮廓不可见 | 人工检查滤波图，不能从上述相关阈值直接推出 | null | NOT_RUN |
| 人类辨读/眩晕 | 需真人记录时间、准确率与不适 | null | NOT_RUN |
| 实际 FPS/真机/辅助技术 | Linux 浏览器与实机记录 | null | BLOCKED / NOT_RUN |
| OCR/VLM/光流成本 | 需独立模型、脚本与留出集 | null | NOT_RUN |

1% 与 0.15 是明确的诊断阈值，不是已验证的安全门槛。检查保留原生 mask 包含边缘的区域，不用腐蚀掉边界隐藏问题。L1/L2 有实心字负对照，FFT 有周期载波负对照，棋盘核有 BPSK 反相字形负对照，差分有静止背景负对照；超标写 FAIL 并退出非零，不调整断言掩盖失败。真人可读性不能由字体高度或目标 FPS 自动判 PASS。

## Linux 上的执行入口

先将本地提交推送 GitHub，目标机拉取并检出同一提交。使用已有 Go 1.27.3、已批准缓存及浏览器，输出到仓库外空目录：

```sh
cd /path/to/checkout
bash docs/texture-check.sh /tmp/epocha-texture-r041-run
```

脚本记录当前提交、`git archive HEAD` SHA-256、工具链、OS、命令与退出码；执行格式、vet、专项/全量/race、Node、Linux 浏览器集成及 CGO_ENABLED=0 构建并记录二进制哈希。0=已执行检查通过；1=存在失败；3=工具缺失/跳过外部检查。没有人工/M4 总通过结论。输出含 `diagnostics/metrics.json`、15 帧、10 帧均值、独立静态 PNG 和完整动态图集。测试夹具固定为合成题，线上答案、mask、verifier 和种子没有新增出口。

## 文件与改动

- `texture_visual.go`：移除棋盘、相位反相、粗格轮廓及对应质量门禁；改为逐像素字形与七个同速随机运动场、等概率二值刷新、有界取消及图集。
- `texture_static.go`：独立 marching squares 平滑轮廓、路径连续打断、同宽同色短弧；仅离线。
- `letters_veil.go`、`engine.go`：新生成字元池与旧题含 8 响应相容，仍用既有精确 HMAC 判分。
- `visual_modes.go`、`render_telemetry.go`：Texture 独立版本 `r041.1` 与 animated 声明。
- `web/texture-playback.js`、`web/letters-frame.js`、`web/letters-frame.html`、`web/letters.css`、`server.go`：原 UI 内播放、暂停隐藏、减少动态偏好、比例显示与静态资源挂载。
- `texture_visual_test.go`、`texture_readability_test.go`、`texture_luminance_test.go`、`texture_spectrum_test.go`、`texture_contract_test.go`、`texture_diagnostics_test.go`：替换旧 4×4 相位假设，新增字元、布局、刷新、协议、兼容与 L1–L4 门禁。
- `texture-playback.test.mjs`、`docs/r029-browser.mjs`、`r032_modes_contract_test.go`、`visual_integration_test.go`、`Makefile`：播放器、Linux 浏览器播放/暂停/换题、版本与尺寸回归。
- `docs/texture-check.sh`：Linux 自动化入口和证据收据。
- `docs/{DECISIONS,DESIGN,TEXTURE-R041}.md`、`docs/r041-blocked.json`、外层 `docs/{DECISIONS,DESIGN}.md`：设计、限制与阻塞记录。
