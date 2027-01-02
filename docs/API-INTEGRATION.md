# API 接入

## Texture R042.4 · 2027-01-02 · 加载与作答分离

同版widget对`texture`发`POST /api/challenge`时加`prepare:true`。响应仍含完整公开合成图集、`pow`，另有`requires_activation:true`；此时`challenge`仅为最长90秒的准备凭证，`expires`表示准备截止时间，不能用于`/api/redeem`。全部图集下载和解码后，POST `/api/challenge/activate`，JSON仅为`{"challenge":"准备凭证","origin":"精确Origin"}`，使用原有Origin头和来源校验。200只返回新的`challenge`、`expires`；用它们替换本地字段，随后开始播放、PoW和原25–30秒作答。重复激活返回400，不得续期。

准备行与活动行共用站点128/全局4096的存量上限；过期、撤权、错误Origin、并发输家一律拒绝。换题仍先传原活动`replace_challenge`，新准备成功才在同事务撤销旧题。第三题可统一传prepare，服务端解析显式或站点默认模式后仅为Texture准备，其它文字模式仍直接签发，第一、二题拒绝该选项。未显式请求prepare的旧客户端沿用直接签发。准备窗口也暴露同一公开题面，增加总可观察时间，不构成抗识别改进或生产准入。当前播放器版本、像素与运动保持r042.3。

第三题先显示可取消加载题框，提供下载KB和动画解码进度；超时或接口失败在题框内给出可重试加载提示，不表示网络风控命中。

## Texture R037.6 · 2026-12-31（历史）

仅 `text-recognition / hell / texture` 使用六位 `ACDEFGHJKMNPRTUVWXY346789`，允许重复，不要求混合大小写或同时含数字。题面显示大写；提交时接受同一 ASCII 字母的小写。该模式返回 `renderer_version:"r037.6"`、`presentation:"static"`，`case_sensitive` 为 false（JSON 的 false 零值省略）。请使用同版 `letters-frame.js`，并按响应模式判断输入格式；下方 R026/R027 的全 62 字符与严格大小写说明适用于其它文字模式。旧版本题目继续按各自 verifier 版本判分。

仍须在全局与站点同时允许 `texture`。不改变 Origin、PoW、一次性消费和业务端核验边界，仍为 `experimental-visual`。本次公测入口与工程记录见 [2026-12-31 部署收据](DEPLOYMENT-2026-12-31.md)。

## R040 · 手电寻字

仅在全局 `experimental_visual_modes` 与目标站点 `visual_modes` **都追加** `flashlight` 后可用。入口 `/play/text-recognition?level=hell&render_mode=flashlight` 或「二维扰字 → 地狱 → 当前实验候选 → 手电寻字」。SDK：`EpoCHA.mountTextRecognition(container, {siteKey, level:"hell", renderMode:"flashlight"})`。请使用同版 SDK、样式和 iframe；无需请求浏览器全屏权限。

按住黑屏向任意方向滑动，触屏光心略高于手指。移动后按住可以看清，松开熄灭。也可聚焦黑屏用方向键移动，按住 Shift 加快，停下后自动熄灭。每个字左侧两道浅刻度标出大写字高。六个字符按**所在位置从左到右**输入，不按发现顺序或上下顺序，区分大小写。换题后位置重新随机。

`/api/challenge`：`type:"text-recognition"`、`mode:"visual"`、`level:"hell"`、`render_mode:"flashlight"`。响应须为 `presentation:"interactive"`、`renderer_version:"r040.1"`、672×336 内联 PNG。左右对应灰度字节异或得到局部墨量，0 为纸面、255 为深墨。每半幅由 6×6 个 56 像素方块组成；保持方块比例，在各自对应的横纵区间留白。不得直接展示图集。交互不增加网络请求，答案及凭证流程不变。

## R039 · 滑动显字

在全局 `experimental_visual_modes` 与目标站点 `visual_modes` 两处都追加 `slide`，保留各自原有项。试玩入口为 `/play/text-recognition?level=hell&render_mode=slide`，也可从「地狱 → 当前实验候选 → 滑动显字」进入。SDK 使用 `EpoCHA.mountTextRecognition(container, {siteKey, level:"hell", renderMode:"slide"})`。新选项不自动加入旧站点。

`/api/challenge` 使用 `type:"text-recognition"`、`mode:"visual"`、`level:"hell"`、`render_mode:"slide"`。返回 `presentation:"interactive"`、`renderer_version:"r039.1"`。PNG 左右各 264×96；两层均为 16 级灰度点纹。仅在移动读窗内将对应像素的红通道字节按位异或，0 为亮纸，187 为深墨，具体着色见 `web/slide-reveal.js`。不要当作自动播放图集或普通静态图。前四档拒绝此模式。

左右拖动题面或滑块，或聚焦滑块使用方向键、Home、End。单击或按住不动不显字。移动时仅显示当前位置附近最多 64 像素宽的区域；停下 1.2 秒、离开控件或取消拖动时重新遮住，再移动即可重读。按从左到右的顺序输入六位，区分大小写；换题或答错重试会重新遮住。没有新增手势字段或网络请求来判分。

## R036 · Contour 静态轮廓

使用 `/play/text-recognition?level=hell&render_mode=contour` 或 SDK 的 `level:"hell", renderMode:"contour"`。站点及全局仍须同时授权。`presentation:"static"` 对应 264×96 单帧内联 PNG；`renderer_version:"r036.3"` 标识本轮候选，`r028-r029` 是旧版。没有附加文字、定位表或第二幅清晰底图。既有地址不因本地修改自动升级。

## R034 · 单独使用冷蓝流形动画

在全局 `experimental_visual_modes` 和站点 `visual_modes` 均已允许 `adaptive` 的环境中，打开 `/play/text-recognition?level=hell&render_mode=adaptive`。也可在「题目难度」选择「地狱」，再在「视觉模式」下拉框的「历史对照」组选择「冷蓝流形 · 动画」。

SDK 使用 `EpoCHA.mountTextRecognition(container, {siteKey, level:"hell", renderMode:"adaptive"})`。自行调用 `/api/challenge` 时使用 `type:"text-recognition"`、`mode:"visual"`、`level:"hell"`、`render_mode:"adaptive"`，站点与来源要求见下文。返回的 `render_mode` 为 `adaptive`，`presentation` 为 `animated`。用 `renderer_version` 区分已测提交 `c68b82d` 的 `r034.1` 与本地待验收的 `r034.2`。`adaptive-negative` 是另一款静态图。

使用配套的 Canvas 组件播放。内联 PNG 包含 4×3 个局部分片，每片 264×96。单片只有部分字符，不能作为静态题面。光带从左向右循环，常速 1.8 秒，按钮切换至半速 3.6 秒或恢复常速。启用系统「减少动态效果」时默认半速。切速不换题、不延长有效期。仍需按顺序提交六位大小写字母与数字，判分和 PoW 契约不变。详见 [Linux 实测记录](DESIGN.md#cold-blue-r034)。

## R035 当前分类 · 难度与地狱档视觉单选

二维扰字使用 `type:"text-recognition"`，`mode:"visual"` 表示答题通道，所有难度均保留。
`level` 选择难度，只有 `hell` 才能另外选择实验 `render_mode`；它不是新的题型或风险等级。

| level | 界面名称 | render_mode |
|---|---|---|
| classic | 原版容易 | 省略或 r027（原版） |
| easy | 普通 | 省略或 r027（原版） |
| standard | 增强 | 省略或 r027（原版） |
| enhanced | 高难度 | 省略或 r027（原版） |
| hell | 地狱 | 缺省按授权顺序选择，禁止 `r027` |

`text_render_modes` 只包含地狱档全局和站点共同授权的候选，依次优先 `adaptive-negative`、`relief`，其后为历史模式。未授权任何候选时，该档 `render_modes` 为空数组，默认值为空字符串，页面禁用此档，服务端拒绝签发。

试玩页一次只选择一种视觉模式，例如 `?level=hell&render_mode=relief`。旧链接有多个 `render_mode` 时只保留第一个可用值；均不可用时使用目录默认项。页面向 SDK 传单值 `renderMode`，换题和答错重试保持所选模式。外部接入仍可独立使用原 SDK 的 `renderModes` 数组轮换，不能与 `renderMode` 同传。每次 HTTP 请求只携带单个模式 ID。

受限 HTTPS 试玩入口会在网关校验会话。仅在实际父页面为同源 `/play/text-recognition` 且声明的来源相同时，二维扰字框架使用 Fetch 的 `same-origin`。普通 SDK 接入与跨站嵌入继续使用 `omit`。平台访问链接不得写入仓库、日志或题目参数。

`GET /api/catalog` 的 `text_profiles` 是 UI 的分类来源。每项有 `id/name/default_render_mode/render_modes`；
模式含 `id/name/presentation/assurance/group/levels`，`group` 为 `baseline/candidate/historical`。
先按档位取 `render_modes`，无需把五档与所有候选做笛卡尔积。旧 `text_levels/text_render_modes` 保留，
后者增加 `levels`，候选的范围固定为 `["hell"]`。目录描述演示站点，自己的站点仍需独立授权。

普通挑战不必传视觉模式：

```json
{"site_key":"my-app","origin":"https://app.example","type":"text-recognition","mode":"visual","level":"standard"}
```

地狱档候选示例（全局和站点均须启用该模式）：

```json
{"site_key":"my-app","origin":"https://app.example","type":"text-recognition","mode":"visual","level":"hell","render_mode":"adaptive-negative"}
```

SDK 对应 `EpoCHA.mountTextRecognition(container, {siteKey, level:"standard"})`；地狱档另传
`level:"hell", renderMode:"adaptive-negative"`。旧 SDK 方法/类型别名遵循同一规则。
非地狱档指定候选：SDK 同步抛 `TypeError`、不创建组件；直接 API 返回 HTTP 400
`{"error":"request-rejected"}`，不生成、不扣渲染预算、不消费 `replace_challenge`。
切换难度后重新挂载组件并清空已有凭证；页面自动清理 URL 的残留模式。旧已签发短期挑战沿原规则到期。

`adaptive-negative` 使用 `r033.1` 静态曲面与错位采样。既有 OCR 数字仅属于原测量集。
以下 R019–R030 章节保留历史背景，当前用法以本节为准。

## R029 · 第三题内部视觉模式

`/api/challenge` 的可选 `render_mode` 缺省为 `r027`，原 SDK 调用保持十二帧动画。
候选 ID 为 `negative/deconstructed/contour/fragmented/gestalt/texture`；它们都是同一
`text-recognition` 题型，`mode` 仍为 `visual`，不是新增正式题型。
服务配置的 `experimental_visual_modes` 和站点的 `visual_modes` 必须同时列入对应候选；
空配置只允许 R027，未知模式/其它题型/来源/等级或站点不匹配均拒绝。策略变更后既有凭证失效。
`/api/catalog.text_render_modes` 只描述当前 demo 站点允许的模式，不授权其它客户站点。

SDK 可选 `{renderMode:"negative"}`；`render_mode` URL 参数只请求模式，服务端仍独立校验策略。
文字挑战增加 `render_mode` 与 `presentation`：R027 为 `animated`、1056×288 图集；候选为
`static`、264×96 单帧 PNG。两者均限制 65536 字节，候选的动画按钮显示“静态实验模式”。
暂停/减少动效/销毁保持原语义；切换选择会销毁旧组件并清凭证，旧未兑换题到期失效。
题内“换一题”仍使用 `replace_challenge` 在同一事务内撤销旧题并签发新题；生成失败保留旧题状态。
候选使用相同六位混排、精确大小写、PoW、版本化 HMAC verifier、一次性兑换和 `/siteverify`。
历史素材仍可通过 `/api/material` 浏览；R029 禁止把这些素材通过 `/api/challenge` 签发。
验收及独立部署见 [R029-INTEGRATION](R029-INTEGRATION.md)。

示例历史域名 `https://8500-agrddwzirdph7xgmckzvdett74.instabox.tech`。当前源码的首页和 `/library` 展示三题，`/materials` 保留历次素材。文字题统一为 `/play/text-recognition` 和 `EpoCHA.mountTextRecognition`；旧文字题地址与 SDK 方法仅作别名。以下命令在 Linux 执行。

## 二维扰字（R027，沿用 R026 字符契约）

R026 历史测试基址：`https://8507-agrddwzirdph7xgmckzvdett74.instabox.tech`。R027 技术与验收见 [Fog Letters 2.2](FOG-LETTERS-2.2.md)。

挑战 `type:"text-recognition"`、`mode:"visual"`，五档 `classic/easy/standard/enhanced/hell`。
每题六位字符，完整覆盖 `ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789`，
至少含一个大写、一个小写和一个数字，`case_sensitive:true`，按原大小写严格核对。
`/api/catalog` 的 `published_types` 只列一项“二维扰字”，`text_levels` / `text_alphabet` 提供公开范围。
每次签发现场随机组合字符、字形与渲染参数；它不是有限题单轮播，也不承诺有限字符空间永久零重复。

SDK 使用 `EpoCHA.mountTextRecognition(container, {apiBase, siteKey, level})`；
`mountLetters` / `mountVeiledLetters` 指向同一方法。API 旧类型 `letters` / `letters-veil` 归一为
`text-recognition`，返回值也是 canonical ID；站点题型白名单同样归一且去重，不绕过白名单。
旧 `/play/letters` 跳转到同一入口的 `classic`，旧 `/play/letters-veil` 跳转到同一入口。
新 verifier 与旧题隔离，旧已签发短期凭证按旧规则处理。旧实例及以下历史记录不自动继承新字符范围。

## 创建应用

用 stop.sh 停止服务，使用已构建的二进制创建独立站点；命令取得与服务相同的数据目录锁。不要把公测 demo 站点当成自己的应用。

```sh
./epocha-foundation -config /private/config.json -db /data/api.db \
  -provision-site my-app -site-origin https://app.example \
  -secret-out /private/my-app-credential.json
```

`secret-out` 必须是不存在的新文件，权限 0600；该文件用于一次性交给业务服务器。验证服务配置和 SQLite 只存摘要。配置可再指定 types（如 `["count","match"]`）和 levels（如 `["standard"]`），空或省略代表全部。改配置后重启生效。删除站点或改变来源、凭据、题型或等级会使该站点既有挑战与响应失效。

## 浏览器

引用 `/widget.js`，在其加载后：

```js
const widget = EpoCHA.mount("#verification", {
  siteKey: "my-app",
  level: "easy",
  type: "entry",
  mode: "visual",
  onSuccess(response, info) {
    // 将 response 与业务请求一起交给自己的服务端。
  },
  onExpire() {
    // 清空业务表单中的旧凭证。
  }
});
```

实例提供 open/reset/getResponse/destroy。iframe 的消息使用 source、origin、实例 channel 共同校验；切换/销毁会清除凭证。应用 CSP 需要允许服务域名的 script-src、style-src、frame-src。组件无第三方 CDN，不写浏览器存储，不采集摄像头、声音或浏览历史。

第一题 `entry` + `visual`（默认值）不弹窗。用户点击后在横框内显示加载环，隐藏且不可聚焦的 iframe 执行 challenge → PoW → redeem，成功后勾选。验证期间重复点击/open 不会重启任务；错误可点同一横框重试；超过 30 秒无结果显示可重试错误；响应过期清空，getResponse 同时复核当前时间。reset 清状态，destroy 清令牌、请求窗口、监听与计时器。文字仍为截图中的 “I'm not a robot”；R014 按用户要求将右侧标志与字样统一为 EpoCanvas，JavaScript API 名称仍为 EpoCHA。

第一题可用空格或 Enter 操作。自 R024 起，挑战只接受 `mode:"visual"`。旧配置的 `accessible` 字段可读取。

R004 精修：默认条尺寸 315×76；方框收起 70ms、加载弧渐淡、绿勾绘制 400ms。加载最短展示 800ms，须同时满足真实 API 成功与响应未过期；回调和 getResponse 不会提前暴露等待中的响应。reset/destroy 会取消等待；减少动态效果偏好取消动画和最低展示时间。这个展示延迟不提高人机判定强度。

R005 加载细化：半圆蓝弧分段变速，另有半圆遮罩独立转动和淡出，取代 R004 的固定渐变；重新开始时从零相位播放。API 契约与上述时序边界不变。

## 第二题：EpoCanvas 变速长按

`/play/hold` 与 `/play?type=hold` 使用同一可嵌入组件。加载 `/hold.js` 后调用；如同时使用第一题，先加载 `/widget.js` 再加载 `/hold.js`。两个脚本按此顺序加载后，也可使用 `EpoCHA.mount(container, {siteKey, type:"hold"})`。

```js
const hold = EpoCHA.mountHold("#verification", {
  siteKey: "my-app",
  level: "easy",
  accountLabel: "EpoCanvas",
  onSuccess(response, info) {
    // 将 response 交给业务服务端调用 /siteverify。
  },
  onExpire() {},
  onCancel() {},
  onError(code) {}
});
```

实例提供 open/reset/getResponse/destroy。挂载后初始显示未勾选横框。点击、空格、Enter 或实例 open() 均可打开题目窗，reset() 回到未勾选入口。关闭和成功都将焦点送回触发处。accountLabel 仅以文本展示，不参与身份判定。站点 types 必须允许 hold。应用 CSP 允许验证服务的 script-src/style-src/frame-src；可同时放置多个独立组件。

按钮支持鼠标、触摸事件、空格和 Enter。蓝条从按下的时刻开始，沿浏览器自带的动画时间线连续变速。easy、standard、enhanced 三档的整段行程分别为 2850、3450、4000 毫秒。中途松手立即从可见边缘匀速回退，每秒移动 32 个百分点，直到归零；再次按住从剩余位置继续。满格时即可松手。Help 中的减少动态选项使用等时匀速填充。服务端独立核对长按记录后才签发凭证。一次连续按住共用 5650 毫秒的反馈期限，超时可重试。公测页把业务核验也算在这个期限内。回调参数 info.deadlineAt 是同一期限的 Unix 毫秒时间戳，外站可以按自身业务需要处理。reset/destroy、出错、过期、取消均清除当前凭证；来自旧 iframe、错误来源或错误 channel 的消息被拒。

统一弹窗使用白色紧凑卡片、居中的品牌与标题、蓝色的人机扫描插画和长按按钮。与二维扰字共用居中题框，最大 400×456 CSS px，且不超过可见视口面积的三分之一；帮助在独立页脚。点击入口后先在勾选框中准备题目，完整题面就绪后整体淡入；操作区保持完整。核验成功后淡出并回到原入口画勾。按住时填充从左推进，满格的短勾表示可以松手，接着三点表示核验中。默认页面通过可选的 async confirm(response, info, signal) 提交一次业务核验。只有明确返回 true 才显示弹窗内的成功提示并回到入口画勾，随后触发 onSuccess。若接入方用 confirm 消费凭证，onSuccess 应使用已有的业务结果。未配置 confirm 时，组件在服务端签发凭证后反馈成功，业务方仍需核验凭证。只有接入方显式填写 accountLabel 时才展示账号文字。右上角关闭按钮返回原入口。下方 Verification help 提供键盘说明和减少动态设置。速度按服务器环境参数变化，影片的视觉时序见 DECISIONS R007。后续题目布局及验收约定见 QUESTION-UI.md；完整品牌文件在 /brand，旧标志保留。

## 服务端核验

`POST /siteverify`，JSON 或表单编码：secret、response，可选 remoteip。remoteip 不作为信任或评分依据。正常结果示例：

```json
{"success":true,"challenge_ts":"2026-11-29T00:00:00Z","hostname":"app.example","assurance":"experimental-visual","mode":"visual"}
```

业务仅在 success:true 后继续。错误密钥不消费凭证；正确密钥消费同一凭证仅一次。请求失败、超时、过期或重放都不能继续业务。令牌两分钟过期。该契约仅是 reCAPTCHA 风格，不声称兼容其全部 SDK。

简单确认和长按返回 `interaction-and-work`，其他视觉题返回 `experimental-visual`。结果说明挑战完成与凭证有效。本公测缺少真人、辅助技术与 AI 攻击效果验收，禁止独立用于高价值业务。

公开 POST /api/challenge、/api/hold、/api/redeem 供 iframe 使用；GET /api/catalog 与 /api/material 展示题库和公开素材，不包含答案。`/api/demo/verify` 只可消费当前域的 demo 站点凭证，不能核验其它站点。
## 第三题 · 流动字母（R019）

访问 `/play/letters`，或在加载 `/hold.js` 后调用 `EpoCHA.mountLetters(container, {siteKey, confirm})`。同时使用通用入口时依次加载 `/widget.js`、`/hold.js`，然后调用 `EpoCHA.mount(container, {siteKey, type:"letters", confirm})`。站点配置有显式 `types` 白名单时需加入 `letters`。业务后端按原契约调用 `/siteverify`；示例页使用同一核验逻辑的一次性 demo 凭证。

`/api/catalog` 的 `published_types` 是当前可玩的题型。旧素材页使用的 `types`、`levels` 和计数继续描述归档清单。字母题使用 `type:"letters", mode:"visual"`，三个等级均为六字母；`rows:0, choices:0`。题面为一个内联 PNG（四列三行，单帧 264×96），从左到右逐行播放十二帧。每次兑换只提交六个 ASCII 字母和既有 PoW，服务端核对整串；答错消耗该题，页面会领取新题。

从 26 个拉丁字母中随机抽取六个，允许重复。字形和穿字曲纹循环移动，字序在本题内保持稳定。暂停时可继续作答，减少动效偏好使用较轻形变帧。字母题只经 `/api/challenge` 签发，访问 `/api/material?type=letters` 返回 400。

## 雾纹字母（R024）

使用 `EpoCHA.mountVeiledLetters(container, {siteKey, confirm})`，或在通用入口传入 `type:"letters-veil"`。有显式 `types` 白名单的站点需加入 `letters-veil`。挑战 API 使用 `type:"letters-veil", mode:"visual"`，帧尺寸与 `letters` 相同。`/api/material?type=letters-veil` 返回 400。

新签发的题面带有 `case_sensitive:true`。用户按从左到右输入六位 ASCII 字符，保留大小写。每题包含大写、小写和数字。接入方保留原始字符提交，输入框应关闭自动大写。旧签发题沿用各自的大小写规则，原有挑战和响应仍只可各消费一次。刷新时可以附上原来的 `replace_challenge`，服务端在签发新题的同一事务内撤销旧题。

`classic`、`easy`、`standard`、`enhanced`、`hell` 分别为原版简单、普通、增强、高难度、地狱。演示入口选中增强。新档位 `classic` 与 `hell` 仅可用于 `letters-veil`，可在站点 `levels` 中启用，也可通过 `/api/catalog` 的 `letters_veil_levels` 查询。[雾纹字母 R024 公网预览](https://8505-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters-veil)
## R030 实验候选与版本身份

R029 的 `render_mode` 与 SDK `renderMode` 仍可用。全局与站点两层明确允许后，可选 `adaptive`（真实12帧）
及 `adaptive-negative`（静态），两者均为 `experimental-visual`。默认配置不启用实验候选。
挑战的公开 `renderer_version` 用于识别实际链路，R030 当前为 `r030.2`；五档 ID 保留，仅代表未标定的视觉配置。
新签发挑战在附表保存版本身份；旧行没有该身份时保持未知，不自动赋予新版本。刷新、兑换、业务核验保持原接口。
公开模式/档位不能绕过站点策略。生成后在同一签发事务内再次验证策略，撤销中的挑战不会在生成结束后重新获得资格。

R030 部署显式提供 `/research` 的公开样本和评估、`/research/blind` 的独立匿名静帧阅读测试；
`-research-dir` 默认关闭，不能指向含私有材料的数据集根。该目录不包含凭据、真值或私有生成参数。
非视觉等价通道仍未完成，五档不代表业务安全等级。
