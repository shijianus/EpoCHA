# API 接入

示例服务域名 `https://8500-agrbyynqio6qojnhjiwwmbvrce.instabox.tech`。首页和 `/library` 展示当前两题，`/materials` 保留历次素材。`/play` 和 `/play/hold` 使用各自的 SDK 组件。以下命令在 Linux 执行。

## 创建应用

用 stop.sh 停止服务，使用已构建的二进制创建独立站点；命令取得与服务相同的数据目录锁。不要把公测 demo 站点当成自己的应用。

```sh
./epocha-foundation -config /private/config.json -db /data/api.db \
  -provision-site my-app -site-origin https://app.example \
  -secret-out /private/my-app-credential.json -accessible
```

`secret-out` 必须是不存在的新文件，权限 0600；该文件用于一次性交给业务服务器。验证服务配置和 SQLite 只存摘要。`-accessible` 允许辅助通道；省略则应用不开放它。配置可再指定 types（如 `["count","match"]`）和 levels（如 `["standard"]`），空或省略代表全部。改配置后重启生效。删除站点或改变来源/凭据/通道/题型/等级会使该站点既有挑战与响应失效，重新添加不会复活。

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

历史题型和 `mode: "accessible"` 的题面分支仍保留，未纳入这次 UI 验收；第一题本身无需看图或声音，可用空格/Enter，不需切换到历史文字选择题。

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

统一弹窗使用白色紧凑卡片、居中的品牌与标题、蓝色的人机扫描插画和长按按钮。默认 380×432px，随可用空间收缩；矮横屏采用题面与操作并排，帮助在独立页脚。点击入口后先在勾选框中准备题目，完整题面就绪后整体淡入；操作区保持完整。核验成功后淡出并回到原入口画勾。按住时填充从左推进，满格的短勾表示可以松手，接着三点表示核验中。默认页面通过可选的 async confirm(response, info, signal) 提交一次业务核验。只有明确返回 true 才显示弹窗内的成功提示并回到入口画勾，随后触发 onSuccess。若接入方用 confirm 消费凭证，onSuccess 应使用已有的业务结果。未配置 confirm 时，组件在服务端签发凭证后反馈成功，业务方仍需核验凭证。只有接入方显式填写 accountLabel 时才展示账号文字。右上角关闭按钮返回原入口。下方 Verification help 提供键盘说明和减少动态设置。速度按服务器环境参数变化，影片的视觉时序见 DECISIONS R007。后续题目布局及验收约定见 QUESTION-UI.md；完整品牌文件在 /brand，旧标志保留。

## 服务端核验

`POST /siteverify`，JSON 或表单编码：secret、response，可选 remoteip。remoteip 不作为信任或评分依据。正常结果示例：

```json
{"success":true,"challenge_ts":"2026-11-29T00:00:00Z","hostname":"app.example","assurance":"experimental-visual","mode":"visual"}
```

业务仅在 success:true 后继续。错误密钥不消费凭证；正确密钥消费同一凭证仅一次。请求失败、超时、过期或重放都不能继续业务。令牌两分钟过期。该契约仅是 reCAPTCHA 风格，不声称兼容其全部 SDK。

assurance：interaction-and-work（简单确认、长按）、experimental-visual（视觉题）、accessible-and-work（辅助通道）。结果说明挑战完成与凭证有效，不能直接解释成“已经证明真人”。本公测缺少真人、辅助技术与 AI 攻击效果验收，禁止独立用于高价值业务。

公开 POST /api/challenge、/api/hold、/api/redeem 供 iframe 使用；GET /api/catalog 与 /api/material 展示题库和公开素材，不包含答案。`/api/demo/verify` 只可消费当前域的 demo 站点凭证，不能核验其它站点。
