# EpoCanvas 第二题 · R006 · 2026-12-01

用户已接受第一题，本轮只增加第二题：截图样式的变速长按。入口 `/play/hold`，别名 `/play?type=hold`。第一题 `/play` 和首页不改，旧素材、失败记录、服务 8496 继续保留。

## 交付

- 白色 440×546 卡片、品牌行、应用胶囊、固定英文标题、扫描插图、辅助按钮、226×40 长按按钮；按下后为蓝色胶囊、浅色移动光区与白色短划线。原生 SVG 定制 EpoCanvas 标志与插图。
- 复用既有服务器 challenge/hold/redeem/siteverify。服务器计算变速进度，浏览器只插值显示已收到的数值。中途松手回退，满格锁定，自动兑换，不要求精准松手或另点提交。
- `/hold.js` 提供 EpoCHA.mountHold；公测页直接使用同一组件。支持鼠标、触摸事件、空格、Enter、焦点丢失释放、辅助说明及减少动态选项。取消/重试/过期/销毁清凭证，心跳串行，旧消息隔离。

## 第一题冻结

`TestFirstQuestionFrozen` 固定 c7476da 的九个 SHA-256：widget.js、embed.css、frame.js、frame.html、frame.css、play.html、site.js、site.css、bank.html。包含首页和第一题的完整界面文件，任意字节变化会失败。新静态路由测试另检查 `/play` 与 `/play?type=entry` 返回原文件。共享后端仅增加静态资源挂载和 hold 路由别名，未修改 hold、PoW、token、数据库或判定逻辑。

## 实测记录

所有源码在 Windows 编辑。Go 构建/格式检查/vet/单测/race 与真实 Firefox 测试在指定 Linux VPS 执行；无新增依赖、无 Windows 运行时依赖。生产构建 CGO_ENABLED=0。工具链沿用 Go 1.27.3、Node 24.14.0、Firefox 153.8.0。

先红：新增路由/冻结/变速边界测试在实现前执行，`TestHoldPublicRoutes` 因 `/play/hold:404` 失败；冻结与服务器变速/断流检查通过。原有 `TestHoldProgressReleaseAndLatch` 覆盖未满拒绝、松手回退、满格锁定。

PASS：`make check`（格式、vet、单测、race -count=1、生产 JS 语法）；首次本轮 race 64.999 秒。构建候选后，Linux Firefox 31 项真实交互通过，证据 `evidence/hold-d5sK44/results.json`。

31 项包含截图几何、图形加载、鼠标长按/回退/晚释放、真实非匀速进度采样、串行请求、错误 secret 不消费/正确核验/重放拒绝、375/320px 无横向溢出、空格暂停/Enter 完成、过期/重试、失焦释放、辅助对话框/减少动态、触摸事件、错误来源/channel/旧窗口消息、reset/destroy、错误站点、返回取消、延迟请求中松手、测试页同组件与真实业务核验。progress.json 留有服务器公开进度的采样，不含答案或凭证。

测试过程中保留三次失败证据：hold-rNDzo5 在截图耗时后仍用截图前进度比较回退，hold-WqRYjP 假定延迟请求在固定 1.6 秒内已归零，hold-jPnAeb 的隔离 demo 凭据未按服务规则派生。分别修正测试采样时点、用有界条件等待、隔离凭据生成；没有为测试放宽服务端验证。

参考与实测截图存在字体光栅和自绘图形差异，不把它称作像素完全一致；静态参考没有提供 Outlook 的动态时间参数。NOT_RUN：真人/辅助硬件、真机手机、抗 AI 效果、Chrome/WebKit 一致性、Outlook 速度曲线逐帧测量。触摸事件的浏览器检查不是真手机验收。响应 assurance 仍为 interaction-and-work。

## 公网发布与最终回归

PASS：`bash deploy-api.sh` 的格式/vet/单测/race/JS 语法检查；本次 race 58.209 秒，完整日志 `evidence/hold-deploy-20261201.log`。发布二进制为 `releases/api-bro7GiSL/epocha-foundation`，SHA-256 `5ad5cb00a625b38a04beb3ba3b19392f5bd2bd76221f64f447ca57d951014fed`。

PASS：发布后第二题 31 项，`evidence/hold-TNdO90/results.json`，其中 test page 路径直接访问公网 HTTPS，按住至完成后点 Verify result 得到服务端核验成功。桌面/窄屏/按住中截图在同目录。Windows 工作区副本位于 `artifacts/hold-20261201/`。

PASS：第一题完整 69 项回归及原跨站 SDK 7 项，共 76 项；`evidence/inline-entry-3yV5xk/results.json` 与 `evidence/hold-entry-regression-20261201.log`。第一题的圆弧/遮罩相位、成功节奏、原公网业务核验均保留。最终两题相关浏览器检查合计 107 项通过，不叠加计数候选重复运行。

公开 `/play`、`/play/hold`、`/play?type=hold`、`/hold.js`、`/epocanvas-logo.svg` 均 HTTP 200；公网原六个 JS/CSS 资源与冻结源文件哈希相等。九个冻结源文件测试全部通过，旧服务 8496 仍监听。

本模块未配置 VPS 重启后的自动启动。此次只交付第二题，未改变旧题库的验收状态。

## 2026-12-02 · R007 影片修订

从播放器取样 1:28–2:33，并在第一轮按住时逐半秒对照按钮。采样时刻与填充比例在 DECISIONS R007。去除旧面板账号占位、底部图标和手动核验页脚。新的完整 SVG 包含图记与字标，中央扫描插图采用相同配色。满格后呈现短勾和三个等待点，最终结果由服务端返回。速度仍按题目的环境配置计算。

旧版本首次对新布局检查 FAIL（hold-HfSAHG）。首次候选在 375px 页面产生横向溢出，证据 hold-dPYnQb。修正网格列最小宽度后，Linux Firefox 候选 37 项 PASS（hold-eZoVER），发布后同组 37 项 PASS（hold-WepYbt），包括公网页面自动完成业务核验。场景覆盖鼠标、键盘、触摸事件、半途回退、满格晚释放、拒绝兑换后重试、过期以及外站接入。检查还核对填充文字、短勾时尚未交付凭证、三点等待、窄屏与隐藏页脚。

发布版本 api-ekn5YKae。格式、vet、单测、race（57.056 秒）与 JS 语法检查通过，冻结的第一题九个文件哈希通过。真机手机、屏幕阅读器及真人识别效果未测。

## R008 · 连续变速与实际帧采样

Linux Firefox 的 requestAnimationFrame 读取实际计算样式中的蓝色边界，统计持续按住时 3%–95% 区间相邻采样位置。位移小于 0.001 个百分点计为持平。每个至少 250ms 的窗口另测平均速度。该测量针对浏览器画面位置，未测物理屏幕刷新。

旧版 hold-njv5ul，回环 134 帧有 43 帧持平，注入交替延迟时 216 帧有 105 帧持平。修正后候选 hold-kf42rU 的 42 项通过。发布 api-NUtkD74n 后在 hold-ZrqE0z 复核 42 项通过，含回环 125 帧、延迟 65–240ms 时 247 帧、公网 HTTPS 231 帧，三个样本区间各有 0 帧持平和 0 帧倒退。公网窗口速度为每秒 11.70–40.86 个百分点。断线预测上限、减少动态、回退与真实核验均通过。部署门禁 race 58.510 秒。

## R009 · 从按下到核验结果的全程计时

复看 Outlook 影片的第一轮填充，取样时间见 R007。R008 曾跳过 0%–3% 和 95%–100%。这次从真实 pointerdown 起计，记录 Firefox 每一帧计算样式中的蓝色边缘，直至满格。对相隔至少 100ms 的滑动窗口，把移动距离折算为每 100ms 的 CSS 像素数。另在公测页记录业务确认时刻。测试在前台 Linux Firefox 执行。

首个候选仍用脚本逐帧写入位置。一次起步采样到 284ms 才观察到位移，证据 hold-6Zilio。改为浏览器原生动画时间线后，发布候选 hold-w7tbah 通过。随后 hold-AxgqgC 的断线反馈时间断言失败，旧断言没有记录实际毫秒数。最终版本将反馈期限提前到 5650ms，并记录两处超时的实测时间。

最终候选 hold-MLkp7f 和发布后 hold-hxBsUJ 各通过同一组 47 项检查。Linux 发布 api-LuEhees9 通过格式检查、vet、单测、race（51.302 秒）、JS 语法和禁用 cgo 的构建。单测包含第一题九份冻结文件的哈希校验。

| 发布后场景 | 首次可见位移 ms | 满格 ms | 组件确认 ms | 最慢 CSS px / 100ms |
| --- | ---: | ---: | ---: | ---: |
| 简单，回环 | 76 | 2854 | 3542 | 5.82 |
| 简单，回环交替延迟 65–240ms | 3 | 2851 | 3537 | 5.87 |
| 标准，回环 | 5 | 3453 | 4138 | 4.79 |
| 增强，回环 | 5 | 4001 | 4688 | 4.17 |
| 公网默认简单，375px 视口 | 7 | 2851 | 3540 | 5.87 |

表内按钮内部宽度均为 240 CSS px，各行按住期间均观测到 0 帧持平、0 帧倒退。公网页面业务确认在按下后 3548ms。隔离服务连续缺失长按响应时在 5652ms 显示重试；业务核验无响应在 5654ms 显示重试。减少动态实测为匀速，半途松手、满格后晚松手、键盘和触摸事件均通过。真机手机、读屏设备和物理屏幕上的主观观感未实测。
