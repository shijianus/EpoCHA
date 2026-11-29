# API 接入

示例服务域名 `https://8500-agrbyynqio6qojnhjiwwmbvrce.instabox.tech`。根路径是素材目录，`/play` 是同款 SDK 的应用示例。以下命令在 Linux 执行。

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
  level: "standard",
  type: "match",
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

## 服务端

`POST /siteverify`，JSON 或表单编码：secret、response，可选 remoteip。remoteip 不作为信任或评分依据。正常结果示例：

```json
{"success":true,"challenge_ts":"2026-11-29T00:00:00Z","hostname":"app.example","assurance":"experimental-visual","mode":"visual"}
```

业务仅在 success:true 后继续。错误密钥不消费凭证；正确密钥消费同一凭证仅一次。请求失败、超时、过期或重放都不能继续业务。令牌两分钟过期。该契约仅是 reCAPTCHA 风格，不声称兼容其全部 SDK。

assurance：interaction-and-work（简单确认、长按）、experimental-visual（视觉题）、accessible-and-work（辅助通道）。结果说明挑战完成与凭证有效，不能直接解释成“已经证明真人”。本公测缺少真人、辅助技术与 AI 攻击效果验收，禁止独立用于高价值业务。

公开 POST /api/challenge、/api/hold、/api/redeem 供 iframe 使用；GET /api/catalog 与 /api/material 展示题库和公开素材，不包含答案。`/api/demo/verify` 只可消费当前域的 demo 站点凭证，不能核验其它站点。
