# EpoCHA — 从零开始的基础验证框

> R037.5 · 2026-12-29。地狱档 `texture` 采用平直弱底纹、半周期反相与放大的粗体字形，见 [DECISIONS R037.5](DECISIONS.md)。以下旧版测量不代表本版。真人首读、真机、辅助技术与抗 AI/OCR 未验收。
>
> 指定 Linux 主机从 GitHub 检出本版后，在隔离的 Go 1.27.3 环境执行 `EPOCHA_R037_SHEET_DIR="$run" go test -count=1 -run '^TestR037TextureContrastSheet$' .`，`$run` 为仓库外全新临时目录。输出 `texture-contrast.png`，从上到下是底纹强度 0.5/1/1.5 倍，从左到右是笔画强度 0.8/1/1.1 倍，中央用签发渲染器原图逐像素核对。只使用固定合成样例，不替换实验室的历史题图。
>
> 本轮使用指定 Linux 主机独立检出，工程结果以实际检出提交为准。人工验证项未完成。

> R037.2 · 2026-12-28。仅地狱档 `texture` 静态实验改为 2×2 单元内逐行、逐列配平，新增原生模糊图最大局部偏差与分块检查，见 [DECISIONS R037.2](DECISIONS.md)。下方 `0154b22` 为旧版实测，不能作为本版 OCR、模型或真人验收结果。
>
> 本版尚未同步到指定 Linux 主机，工程检查、L1/L2、断网 OCR 与固定模板复测 **BLOCKED**。`instabox-epocha`（Debian 13 / Linux x86_64）可用，已核对独立 Go 1.27.3 工具链与 Tesseract 5.3.4 镜像；未构建本版产物。L3/L4 缺获准的模型与训练环境 **BLOCKED**；真人辨读、真机和辅助技术 **NOT_RUN**。

> R037 · 2026-12-28。仅地狱档 `texture` 静态实验采用同一纸墨色与等占空比的半周期错位纹理，见 [DECISIONS R037](DECISIONS.md)。低频亮度、识别率和真人辨读分别验收，旧结果不继承。

<details>
<summary>R037 · Texture 静态纹理实测（仅 0154b22）</summary>

指定 `instabox-epocha`，Debian 13 / Linux 6.18.60-instabox x86_64，Go 1.27.3（`GOTOOLCHAIN=local`）、Node v22.23.3、Docker 29.8.2。源码 `0154b225d3754bc95cac7859373e2da564633469`，`git archive --format=tar HEAD` 的 SHA-256 `2b523949a5d7ca99d17e24beb4892768dfe45144e0533123a57c689201ff9d25`。全程在独立临时检出与缓存执行，非公网部署，不扩展正式支持范围。

`gofmt -l -- *.go` 无差异，`CGO_ENABLED=0 go vet ./...`、`CGO_ENABLED=0 go test -count=1 -v ./...`、`CGO_ENABLED=1 go test -race -count=1 -v ./...` 均退出 0（`GOFLAGS=-mod=readonly`）。两轮各 101 个顶层用例，无跳过，浏览器矩阵均覆盖 13 个模式/档位组合；两份 `result.json` 的 SHA-256 分别为 `fae6e97709e93c093ccb3ae4845f394daf07d0e9098bc8df01d7e24cc7707eed`、`4b320836eebf00b7f994088980c442bad9cb2e398053a2a1c60fdb79e71c3da6`。

生产构建 `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$run/epocha-0154b22" .` 退出 0，12,345,504 字节，二进制 SHA-256 `b24ce7e6377a489fb537cd6e1dd50859354d0415240223fcf816da5db95fd9ba`，`go version -m` 确认 `linux/amd64`、`vcs.modified=false`。`go test -mod=readonly -count=20 -run '^TestR029LiveMatrixAndPrivateBoundary$/^texture$/^hell$' .` 退出 0；逐文件 `node --check` 及 `node --test linux-policy.test.mjs r032-ui-contract.test.mjs experiments/visual-language/ocr/score.test.mjs` 退出 0（12 项，无跳过）。

`go test -mod=readonly -count=1 -run '^TestR037' -v .` 退出 0。旧版在 `234abed` 上因非双色图及版本不符退出 1；`76b448c` 的内缘损失率测试也曾退出 1。修正后，50 组几何样本的八邻域内缘融合率在 15%–20%，全字符集 62 张图的 L1 最大差 0.1103。L2 固定 6 张图的最强共轭峰对占比至多 1.50%，八方向能量分组与字形的最大绝对相关系数 0.2790。仅为数值回归，不判定人眼能否辨认滤波轮廓。

`go test -mod=readonly -count=500 -run '^TestR037TextureLive$' -json .` 单独写入临时结果文件后核对 500/500 次通过，无跳过，退出 0。首轮将输出直接送计数管道时因计数端引号错误退出 141，废弃该轮，不算作生成失败或有效样本。该抽测与 OCR 配对集分开。

`bash docs/r037-ocr.sh "$run/paired-0154b22"` 退出 0。300 组随机配对、300 次新图生成、无缺样、旧版首图守卫拒绝 0 次；新 PNG 最大 2,288 B。σ=4 高斯模糊后缩至 25%，最大字内外亮度均值差 0.1615。另测完整、不重叠 14×14 / 16×16 块相对中灰的绝对亮度偏差 p95 为 2.97 / 2.27；排除 16 px 外缘，模糊缩图局部偏差 p95 为 0.70、最大 2.66。**亮度接近不等于每个像素恒定，也不是视觉编码器测试。**

| 六位大小写精确命中 / 各 300 组 | 新图 | 新图二值 | 旧版首图 | 清晰对照 | 新图 CPU p95 |
|---|---:|---:|---:|---:|---:|
| Tesseract 5.3.4 eng OEM 1，PSM 7 | 0 | 0 | 0 | 188 | 80 ms |
| Tesseract 5.3.4 eng OEM 1，PSM 13 | 0 | 0 | 94 | 153 | 80 ms |
| 既有 `fixed-template-v2` | 0 | 0 | 271 | 300 | 7.09 ms |

OCR 容器断网、1 CPU、512 MiB，仅挂载只读样本及独立输出。2,400 次调用无工具失败，去分隔符后新图也无命中。新原图 PSM 7 空输出 300 次，PSM 13 空输出 253 次、长度错误 47 次，均计入分母，不能据此估计逐字分类能力。固定模板单独运行 `./experiments/visual-language/recognize` 的编译产物，传入同批公开清单和图目录，退出 0；1,200 次预测无失败，独立按位置计分，新原图 38/1,800，旧版 1,771/1,800。不能将各配置或同题变体合并扩大样本量。

OCR 镜像 SHA-256 `591bd3cad345c960626a79bd92b3fff223ada7588efddc742a105a3d20bddf3d`，eng 4.1.0 模型 `7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2`。本批公开清单、调用记录、OCR 汇总及模板汇总 SHA-256 依次为 `e9237eaab525d58e10887b3ee66433b5bc279c24d603eae4a48989f4a9479468`、`92a4f60d54c1f099cfcf44087ddb9021e349806935e793a053d190d99307f369`、`bb2bea58bcf8a932e3a3b5cc98c93ac387b3d5c75de82e18e3a4a902e1868f65`、`90a0abf5af86681956641feb97ae0741441ea61d2786388634014d867b3f3dc1`。

Linux Chromium 154.0.8037.57 在 375×667 视口从目录选择 `hell / texture`，换题后提交测试夹具持有的正确答案，业务核验成功。浏览器记录中的 `humanTrials` 和 `realMobile` 均为 `NOT_RUN`；不是人眼识别结果。`texture-375.png`（单测轮）SHA-256 `c09aba89dc7b319ef94d7f9a510d6cc76212917167b37dff150eec4ad2c35f45`。

L3 多模型零样本与 L4 灰盒微调 **BLOCKED**：指定主机未提供获准的离线视觉模型和训练环境。未外发题面。人工验证项未完成，真人首读、真机与辅助技术 **NOT_RUN**。不据此宣称通用抗 OCR/AI 或生产可用。

</details>

> R036 · 2026-12-23。仅地狱档 `contour` 使用静态空心轮廓，仍是实验模式。`r036.3` 在描边和开口后检查每对字符的投影重叠及缩小显示的独立笔画，三条曲线在字身内减弱。保留旧版作离线对照，验收约束见 [DECISIONS R036](DECISIONS.md)。`r036.2` 的二值图 PSM 13 命中 1/300，未通过；当前候选待回归和独立复测，人工验证项未完成。

> R035 · 2026-12-23。二维扰字试玩页的「视觉模式」与「题目难度」使用相同的单选下拉框。地狱档一次选一种，换题和答错不切模式。此项取代下方 R033 的试玩页多选规则，见 DECISIONS R035。

> 公测与旧实例分离。发布配置模板、程序与检查工装仅在本地修改并经 GitHub 同步；Linux 只检出并运行，凭据由 `-init` 现场生成，运行数据不进仓库。`docs/r029-browser.mjs` 的 `--public-ui` 只验证公开入口与交互，单独输出 `public-ui.json`，不代替真人读题、正确作答和业务核验的完整收据。

> R032 · 2026-12-11 接续：按用户指定的新 Linux 主机恢复同一实验候选，独立目录与8513，不修改旧主机服务。
> 当前研究入口直达 `/research/r032/`，历史研究与匿名盲测保留。冻结机器评估不重跑，新主机构建及公网闭环另存收据。
>
> R032 · 2026-12-09。地狱档新增一个静态「曲面留白」实验候选 `relief/r032.1`，保留历史渲染器。
> 默认增强与地狱缺省仍为 R027；其余四档只用原版。有限样本、一次冻结配对评估与独立公测分别留证，
> 真人、现代模型及无障碍不随工程交付通过。第三题收尾后待用户确认接续第四题 `count`。见 DECISIONS R032。

> R031 · 2026-12-08。二维扰字的视觉模式只属于地狱档，其它四档保留原版。页面按 API `text_profiles`
> 先选难度，再展示地狱档候选；接口与 SDK 拒绝跨档候选。见 DECISIONS R031。

> R029 · 实时视觉候选作为第三题内部模式集成，双重允许列表、单帧协议与验收边界见 [R029-INTEGRATION](R029-INTEGRATION.md)。

> R028 · 2026-12-07。独立视觉实验分支，六种结构明确不同的字形体系；五档每体系各 24 题，R027 配对基准、Linux 浏览器尺寸证据、质量守卫与独立离线评测。生产代码及 R027 部署保持原样。见 DECISIONS R028 与 experiments/visual-language/README.md。

> R026 · 2026-12-07。两版文字题合并为单一“文本识别”，五档难度；新题覆盖 A–Z、a–z、0–9。旧地址和 SDK 仅作同一题型别名，新 verifier 与旧题隔离。设计与随机空间见 DECISIONS R026。

> R025 · 2026-12-07。严格禁止任何 Windows 测试、部署和展示；所有工程检查与公测在指定 Linux 主机执行。守卫与独立公测部署见 DECISIONS R025，视觉需求仍待用户验收。

> R024 · 雾纹新增暖纸色简单档和冷钢蓝地狱档。文字辅助题从题库及新题签发移除。[设计决策](DECISIONS.md#r024--2026-12-06--雾纹新增原版简单和地狱档)

> R023 · 雾纹字母加入大小写敏感的字母数字组合、逐字柔边与双层前景雾带。[设计决策](DECISIONS.md#r023--2026-12-06--雾化字形与混合字符)

> R021 · 雾纹字母采用原创 A–Z 笔画和逐题随机的整字变化。[决策记录](DECISIONS.md)

> R020 · 雾纹字母以同色系明暗曲纹、逐字形变和扫过笔画的遮盖构成进阶题面。R019 和 R020 可独立签发。[设计决策](DECISIONS.md#r020--2026-12-05--雾纹字母) · [对照验收](QUESTION-UI.md#r020-雾纹字母对照验收)

> R019 · 流动字母采用独立字形形变、漂移纸纹和穿过笔画的动态套印，保留较轻形变帧。见 DECISIONS R019。

> R018 · 实际题库第三题「流动字母」位于 /play/letters。六个 A–Z 字母在一题内保持顺序，字形、背景纹理和穿过字面的细线循环运动。见 DECISIONS R018。

> R017 · 2026-12-04。直接采用用户提供的 epocha-icon.svg 与 epocha-logo.svg，保留原始路径和配色，按竖式比例适配。详见 DECISIONS R017 与 UI-R017-ACCEPTANCE.md。

> R016 · 2026-12-03。标志简化为方形机器头与圆形人头，双色、四个几何形状。详见 DECISIONS R016 与 UI-R016-ACCEPTANCE.md。

> R015 · 2026-12-03。统一为单一人机识别头像，深浅五档蓝色分层，大小图采用同一轮廓。详见 DECISIONS R015，实测与失败记录见 UI-R015-ACCEPTANCE.md。

> R014 · 2026-12-03。优化可辨认的人像，统一两题入口、题库和弹窗标志。第一题仅允许最新授权的品牌子树/favicon 变更；其余内容通过还原品牌后的原始哈希保护。见 DECISIONS R014。

> R013 · 2026-12-03。白色紧凑弹窗与蓝色强调；横屏题面/操作并排；新增原创人机交互标志套件和 /brand。新题 shell 接入约定见 QUESTION-UI.md，决策见 DECISIONS R013。第一题继续冻结。

> R012 · 完整题面与蓝色人机图案，修正读屏文字造成的溢出，题目准备后整体显现。见 DECISIONS R012。

> R011 · 有题时从勾选入口打开品牌弹窗，成功反馈后回原位画勾。见 DECISIONS R011。

> R010 · 首页和 /library 列出点选确认、变速长按。/materials 保留旧素材。第二题改用折纸帆船插画。见 DECISIONS R010。

> R009 · 第二题从按下到反馈按毫秒计时，三档蓝条分别用 2850、3450、4000ms 走完全程。成功或可重试结果限时 6000ms。见 DECISIONS R009。

> R008 · 第二题的蓝条按浏览器帧时间连续移动。服务端采样校准位置与速度，满格判定仍由服务端给出。见 DECISIONS R008。

> R007 · 2026-12-02。第二题按影片 1:28–2:33 改为品牌验证面板，按钮显示可回退的蓝色填充、满格短勾和等待点。公测页自动调用业务核验。依据见 DECISIONS R007。

> 2026-12-01 当前范围：第一题冻结在 c7476da，新增第二题 EpoCanvas 变速长按，入口 `/play/hold`。使用可选 SDK `/hold.js` 的 `EpoCHA.mountHold` 与真实 challenge/hold/redeem/siteverify。布局和品牌见 DECISIONS R006；接入见 API-INTEGRATION，验收见 HOLD-ACCEPTANCE。以下各轮设计和失败记录保留。

> 2026-11-29 最新范围：第一题按截图在横框内完成、不弹窗，详见 DECISIONS R003。以下 Foundation 01 与 API 题库文档保留为历史。

> 精修索引：DECISIONS R004 记录影片逐帧与原页面实测，修正为 315×76、渐淡加载弧和 400ms 画勾；验收见 ENTRY-DETAIL-ACCEPTANCE.md。

> 加载动画修正：DECISIONS R005 改为分段转速的半圆弧与独立旋转/淡出的遮罩，取代固定渐变；验收见 SPINNER-ACCEPTANCE.md。

> Foundation 01 历史记录保留。当前 API 公测设计见 [API-REBUILD](API-REBUILD.md)、[题目筛选](QUESTION-SELECTION.md)、[接入](API-INTEGRATION.md)。2026-11-29 用户授权从独立界面原型推进为完整 API 框架。

日期：2026-11-29。授权：用户要求全部重新设计、保留旧成果与失败记录，并先在指定 VPS 交付基础框。

## 本次范围

这是一个独立的界面原型。新建 Go 模块、服务、HTML、CSS、JavaScript、测试和部署脚本，不导入旧项目任何包、不加载旧数据库或配置、不连接旧 API。

参考影片：https://www.youtube.com/watch?v=lW4tKkgOKeE 。已实际查看开场及 2、6、30、80、140、210、280、350、400 秒附近画面。参考的是紧凑验证框的交互层次：入口条 → 一句指令 → 操作区 → 重试/提交 → 完成反馈。没有完整逐秒观看，不复制视频、图片、品牌、文案或游戏代码。

## 基础框

- 页面留白，框宽 360 CSS px，窄屏减去两侧 16 px；不做后台或题库展示墙。
- 默认展示入口条。点击后在条下展开任务面板，焦点进入面板；关闭或 Escape 返回入口。
- 框分为指令区、操作区、工具栏。第一版只用“按住圆环”的交互示意检查指针、触屏、键盘、松开取消、重试和完成反馈。
- 达到 900 ms 后允许提交；所有变化仅属于浏览器 UI 状态。完成文案写“体验完成”，页面持续说明“界面原型，不提供身份验证”。没有认证 token、siteverify、PoW 或后台判分。
- 中文为默认，支持英文；浅色为默认，支持深色；不写浏览器存储。
- 操作控件至少 44 px；清晰焦点；状态使用 aria-live；减少动态效果偏好受尊重。

## 服务与部署

纯 Go 标准库内嵌静态文件，使用既有 Go 1.27.3、GOTOOLCHAIN=local、CGO_ENABLED=0 构建。每次部署使用独立 release 目录。只开放固定静态路由和健康检查；全局有界限流、请求超时、严格响应头。无凭据、数据写入、管理接口或外部资源。

新根目录 `/data/home/epocha-restart-20261129/`，独立端口 8500，经现有 VPS 平台发布 HTTPS。旧 `/data/home/epocha-unified/`、数据库、密钥、Git 历史、证据、图库与原公网端口均保留。不得为新原型停止旧进程。

## 验收

先写 HTTP 边界测试并观察失败，再实现。新模块执行格式、vet、Go 单测与 race；构建生产预览二进制禁用 cgo。真实浏览器检查入口/展开/取消/完成/重试/键盘/语言/主题/375 px。VPS 外部 HTTPS 返回 200，内容标识与本次构建一致。

抗 AI、抗 OCR、身份判定、性能容量、真机移动端、屏幕阅读器和正式生产资格均不属于本次交付，不继承旧测试结论。

## R027 · 二维扰字 / Fog Letters 2.2

当前显示名为「二维扰字」：二维字形形变、局部笔画遮断与分割干扰构成的实验视觉题。
仅地狱档采用 2.2 链，其余档与六位大小写字母数字契约沿用 R026。
技术设计、视觉扰动预算、A–G 对照及限制见 DECISIONS R027；实测结果见 FOG-LETTERS-2.2.md。
几何检查通过不代表人类可读性、OCR/AI 效果或 production_ready 通过。
> R030 · 独立冷蓝字形布局、动态/正负空间候选、逐帧显示质量守卫与内部有限观测。见 DECISIONS R030。
> 五档仅为未标定的视觉配置，真人与通用抗识别效果分别验收；完整产品及历史入口保留。

## R033 · 地狱档多选

见 DECISIONS R033。视觉模式支持单选或多选轮换，移除地狱档的原版，前四档保持独立。曲面正负空间静态图增加跨字身的绕色与笔画错位，仍是实验候选。工程结果、Linux 试玩、真人辨读与机器评估分别记录。

<a id="cold-blue-r034"></a>

## R034 · 冷蓝流形 · 动画

### r034.2 本地修订 · 验收 BLOCKED

之前首位仅出现两片，其他位置各出现三片。`hell / adaptive` 现在按顺序每位分配两片，常速每位 300 ms。第一片保留完整字形及两像素邻域，第二片按弯曲扫描边缘收起部分笔画。干扰短线可穿过局部片的边缘。逐字运动的相位让字形在显影的两片间发生位移。原几何检查保持不变，裁切与叠线后另查核心对比覆盖。完整片要求至少 88%，局部片要求 50% 至 95%。这是图像检查，真人能否在 1.8 秒读全六位仍需实测。

页面和离线采样共用 `web/cold-scan.js`。常速 1.8 秒，半速 3.6 秒。`docs/r034-ocr.sh` 对 100 组配对题按原条件评估，另用 Chromium 渲染每题 12 张 Canvas 过渡中点图，含末片至首片。分别对原始分片和 Canvas 过渡中点制作最小值图、中位数图。预期 2,900 张、5,800 次调用。两种配置下逐片、过渡帧和四组叠加图各自要求整串零命中，清晰对照各至少 40 题命中，无工具失败。逐片和过渡帧均按题计，任何一张完整命中即算该题命中。另统计 600 张完整单字片上原始识别结果恰为一个字符且与当前位大小写完全一致的数量，空输出、格式错误均在分母中。该项按题汇总认对 0 至 6 位的题数，同一配置对任意一题六位全部命中就判失败。图集和播放代码始终对客户端公开。

本地修改未获 WIP 推送授权，指定 Linux 无法从 GitHub 检出本版。工程、浏览器与 OCR 均 **BLOCKED**，人工验证项未完成。以下测量只适用于 `c68b82d`，不用于判定本地修改的效果。

### 2026-12-15 独立复测 · r034.1 / c68b82d

[OCR 汇总](r034-evidence/2026-12-15-focus-c68b82d/paired/r034-summary.json) · [工具指纹](r034-evidence/2026-12-15-focus-c68b82d/paired/ocr/tool-fingerprint.txt) · [单测浏览器](r034-evidence/2026-12-15-focus-c68b82d/unit2-browser/result.json) · [竞态浏览器](r034-evidence/2026-12-15-focus-c68b82d/race-browser/result.json)

本次在指定 `instabox-epocha` 的干净检出 `c68b82d9771218cded4c78d0975f27aeb8f3f334` 上重新抽取 100 组。Debian 13、Linux 6.18.60-instabox x86_64、Go 1.27.3、Node v22.23.3、Chromium 154.0.8037.57、Docker 29.8.2、Git 2.47.3。源码 `git archive --format=tar HEAD` 的 SHA-256 为 `97aeef30ab541046e51e3d7c965af8ebe6e439b181ff332124d3001a903ef943`，二进制 12,304,544 字节，SHA-256 为 `e63d5ab52ed8f894cfe71e84d68f55c316730233f77e477889e68a1344167a48`，`vcs.modified=false`。

`$run=/tmp/r034-focus.X3U8j4Nj`。执行环境设 `TMPDIR=$run`、`GOTOOLCHAIN=local`、`GOWORK=off`、`GOPROXY=off`、`GOFLAGS=-mod=readonly`，工具与缓存同主机隔离使用。全量两轮和竞态分别以 `EPOCHA_R029_BROWSER_OUT` 指向 `$run/unit-browser`、`$run/unit2-browser`、`$run/race-browser`。

| Linux 实际命令 | 退出码 | 记录 |
|---|---:|---|
| `gofmt -l -- *.go` 和 `go vet -mod=readonly ./...` | 0 / 0 | 无格式差异 |
| `node --check` 逐个检查 `web/*.js`，`node --test linux-policy.test.mjs r032-ui-contract.test.mjs experiments/visual-language/ocr/score.test.mjs` | 0 / 0 | 11 项通过，0 跳过 |
| `CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o "$run/epocha" .` | 0 | linux/amd64 |
| `go test -mod=readonly -count=1 -run '^TestR034' -v .` | 0 | 2 项通过 |
| `CGO_ENABLED=0 go test -count=1 -v ./...` 首轮 | 1 | **FAIL**，`TestR029CrossOriginSDK` 在入口阶段 `Timed out: entry response`，尚未进入文字题。未确定根因 |
| `CGO_ENABLED=0 go test -run '^TestR029CrossOriginSDK$' -count=1 -v .` | 0 | 独立复测通过 |
| `CGO_ENABLED=0 go test -count=1 -v ./...` 复跑 | 0 | 88 项通过，0 跳过 |
| `CGO_ENABLED=1 go test -race -count=1 -v ./...` | 0 | 88 项通过，0 跳过 |
| `EPOCHA_OCR_IMAGE=epocha-r033-ocr:rdmkumlh bash docs/r034-ocr.sh "$run/paired"` | 0 | 1,500 张图，3,000 次调用，0 次工具失败 |

两次全量复测中的 Chromium 均在 375×667 下完成 `hell / adaptive` 换题与服务端业务核验。答案来自测试夹具。评测使用断网 Tesseract 5.3.4、eng 4.1.0、OEM 1。各列按完整六位、区分大小写计分。记录每题全部工具调用的累计墙钟时间，含工具启动，同机有其他测试。M1–M3 和统计边界同下方同版本记录。

| 输入 | PSM 7 命中 | PSM 13 命中 | PSM 7 p50 / p95 ms | PSM 13 p50 / p95 ms |
|---|---:|---:|---:|---:|
| 每题 12 片 | 0/100 | 0/100 | 806.73 / 1057.50 | 795.31 / 1040.74 |
| 最小值 | 0/100 | 0/100 | 66.65 / 89.46 | 68.34 / 88.77 |
| 中位数 | 0/100 | 0/100 | 65.33 / 97.53 | 65.87 / 91.05 |
| 清晰对照 | 68/100 | 54/100 | 64.24 / 85.34 | 63.85 / 90.25 |

补充统计复用同批 OCR 输出，没有重新抽题。在 600 张偶数序号的完整单字片中，PSM 7 有 36 张输出恰好一个字母或数字，其中 7 张与显影字符完全一致。PSM 13 分别为 52 张和 1 张。按全部单字片计算为 7/600 和 1/600。按题汇总，PSM 7 有 93 题认对 0 位、7 题认对 1 位，PSM 13 分别为 99 题和 1 题。两种配置各自认对六位的题数均为 0/100。此项不计多字符输出中的局部匹配，也没有测专用单字模型。整串零命中不代表局部不可识别。

本批公开清单 SHA-256 为 `58932df33301d3bee4909a2f74b7464ceaedbd084e14268e98180d9072918825`，调用记录为 `a818ebf25ce16b41d6d9e9b3a99afd47d99a1a0446cd01ca2b0115db30c9ea3b`，OCR 汇总为 `1ecedf5c081398c4e57f296c88db4f064da7806911454643f427881078008fa7`。本批没有测 Canvas 过渡帧、针对性跨帧识别、现代模型或真人辨读。未部署公网服务。

### 同日前次记录 · r034.1 / c68b82d

[接入与版本识别](API-INTEGRATION.md) · [验收条件](DECISIONS.md) · [本轮 OCR 汇总](r034-evidence/2026-12-15/r034-summary/r034-summary.json) · [Linux Chromium 交互记录](r034-evidence/2026-12-15/unit-browser/result.json)

### 2026-12-15 指定 Linux 工程复测

`codex/wip-r034-cold-scan` 的 `c68b82d9771218cded4c78d0975f27aeb8f3f334` 已包含 R034 实现。本次复测使用该提交及新抽样本，保留 `adaptive/r034.1` 参数。下方实测仅对应该提交。静态 `adaptive-negative/r033.1`、前四档、题目授权和判分保持原有行为。

- `hell / adaptive` 只下发内联 PNG 分片图集，4 列 3 行，每片 264×96，编码上限 64 KiB。服务端逐字施加周期位移与形变。显影以外的字形像素被背景替换，另外绘制两层与笔画近色的运动短线。公开数据包含整轮分片，没有答案、逐字坐标表或完整的六位底图。
- Canvas 逐行采样、混合相邻分片，普通模式叠加微弱随机噪点。每次显影覆盖一至两位，整轮覆盖六位。末片回到首片时在两端交接。常速周期 1.8 秒，半速 3.6 秒，切速保留进度。「减少动态效果」默认半速，关闭额外行偏移和噪点。Canvas 和公开图集都可以被客户端读取。
- 单片的可见范围与运动由 `TestR034PublicScan` 和 `TestR034GlyphMotionLoops` 检查。前者比较五组样本解码后的 60 片与服务端字形，后者检查一组样本六位各自的垂直位移和首尾衔接。Node 在两档速度下以 25 ms 步长检查合成来源、循环及后台恢复。测试结果不能代替真人限时辨读。

### 离线 OCR 基线

**PASS**。按 R034 预定标准，新抽 100 组配对题，1,500 张图，共 3,000 次调用，工具失败 0 次。每个配置独立判定，清晰对照至少 40 题正确，其余三组整串零命中。只读挂载公开样图，真值留在识别容器外。使用断网 Tesseract 5.3.4、eng 4.1.0、OEM 1，限制 1 CPU / 512 MiB。详见[工具指纹](r034-evidence/2026-12-15/tool-fingerprint/tool-fingerprint.txt)。

| 输入 | 每配置图片数 | PSM 7 整题命中 | PSM 13 整题命中 | PSM 7 每题耗时 p50 / p95 (ms) | PSM 13 每题耗时 p50 / p95 (ms) |
|---|---:|---:|---:|---:|---:|
| 12 片逐张，任一片整串正确即算命中 | 1,200 | 0/100 | 0/100 | 760.08 / 992.48 | 747.02 / 945.52 |
| 全周期最小值图 | 100 | 0/100 | 0/100 | 62.43 / 77.58 | 63.79 / 71.89 |
| 全周期中位数图 | 100 | 0/100 | 0/100 | 61.86 / 73.98 | 62.19 / 74.52 |
| 同答案清晰对照 | 100 | 60/100 | 48/100 | 60.47 / 72.73 | 59.23 / 71.49 |

按六位整串、区分大小写计分。空输出和格式错误留在分母。每组的独立样本单位为题，同题的 12 片及两个配置均不扩大题数。若按独立同分布的二项样本估计，单项 0/100 的真实命中率单侧 95% 上限约 2.95%。清晰对照用于确认识别工具有效，未测相对上一版动画的提升幅度。

- M1 沿用 R026 的独立随机答案与布局、字体、运动参数。不同可见题面的确切基数未测。
- M2 六位须同时含大写、小写和数字，精确匹配。按容斥计有 33,294,892,800 个合规答案，接受域大小为 1。
- M3 在合规集合内均匀盲猜的单次通过率约为 `3.00346 × 10⁻¹¹`。
- M4 表中为各配置按配对 ID 汇总的 OCR 调用墙钟时间。逐片组每题累计 12 次调用，其余每题一次，含工具启动，不含制图、图像合成、网络或 PoW。测量时同机另有工程测试。未测对浏览器插值帧的 OCR、针对性跨帧识别及其他视觉模型。不得据此宣称通用抗识别或生产准入。

### 工程记录

指定 Instabox 测试机，Debian 13，Linux 6.18.60-instabox x86_64。Go 1.27.3、Node v22.23.3、Chromium 154.0.8037.57、Docker 29.8.2、Git 2.47.3。已核对本地、GitHub 分支与 Linux 检出提交一致。Linux 构建记录为 `vcs.modified=false`，测试前后工作树干净。测试输出、构建缓存和浏览器数据位于仓库外的临时目录。以下 `$run` 指本次独立目录 `/tmp/cold-review.DXrXeqkz`，`GOTOOLCHAIN=local`、`GOPROXY=off`、`GOWORK=off`，已选定固定工具链与模块缓存。

| 在 R034 工程根执行的命令 | 退出码 | 实测结果 |
|---|---:|---|
| `gofmt -l -- *.go` 及 `go vet -mod=readonly ./...` | 0 / 0 | 无格式差异，vet 通过 |
| 对 `web/*.js` 逐文件执行 `node --check` | 均为 0 | 语法通过 |
| `node --test linux-policy.test.mjs r032-ui-contract.test.mjs experiments/visual-language/ocr/score.test.mjs` | 0 | 11 项通过，0 跳过 |
| `CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o "$run/epocha" .` | 0 | Linux amd64，12,304,544 字节 |
| `go test -mod=readonly -count=1 -run '^TestR034' -v .` | 0 | 两项专项通过 |
| `GOFLAGS=-mod=readonly EPOCHA_R029_BROWSER_OUT="$run/unit-browser" CGO_ENABLED=0 go test -count=1 -v ./...` | 0 | 88 项通过，0 跳过 |
| `GOFLAGS=-mod=readonly EPOCHA_R029_BROWSER_OUT="$run/race-browser" CGO_ENABLED=1 go test -race -count=1 -v ./...` | 0 | 88 项通过，0 跳过，[竞态浏览器记录](r034-evidence/2026-12-15/race-browser/result.json) |
| `EPOCHA_OCR_IMAGE=epocha-r033-ocr:rdmkumlh bash docs/r034-ocr.sh "$run/paired"` | 0 | 两个配置各满足 R034 标准 |

两轮 `TestR029BrowserIntegration` 均在 Linux 回环测试服务与真实 Chromium 上执行。`matrix` 中 `hell / adaptive` 在 375×667 下换题、兑换及业务核验成功。另有键盘切半速、恢复常速、减少动态下持续播放、错答换题检查。`display` 的七种条件属于静态款。正确答案由隔离测试夹具提供。[单帧截图](r034-evidence/2026-12-15/canvas/adaptive-375.png)仅记录画面。

**NOT_RUN**  真人在 1.8 秒内读全六位、真机、辅助技术、其他浏览器与现代模型。人工验证项未完成。未开放公网服务，未更改默认题型或正式平台支持范围。工程二进制和 R033 `235c9aa` 至 R034 `c68b82d` 的增量补丁保存在本地 `bin/`，对应 [SHA-256 清单](r034-evidence/2026-12-15/SHA256SUMS)。
