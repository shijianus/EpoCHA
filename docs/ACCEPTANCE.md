# 基础框 01 · 实测记录

日期：2026-11-29。

公开预览：https://8500-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/

独立 Linux 源码：`/data/home/epocha-restart-20261129/src/`。
检查与截图：同根 `evidence/`。旧资料保留清单：同根 `archive/legacy-preservation.txt`。

| 检查 | 结果 | 证据 |
|---|---|---|
| 测试先红 | PASS | test-red.log：实现前 undefined newHandler/newLimiter，退出 1 |
| 格式 / vet / 单测 / race / JS 语法 | PASS | check.log；Go 1.27.3 linux/amd64，go test 与 race 均 -count=1 |
| Linux 静态构建 | PASS | go version -m：CGO_ENABLED=0；二进制 5,886,112 B |
| VPS 外部 HTTPS | PASS | Windows 外部请求 200；X-Epocha-Preview=foundation-20261129，HTML 标识匹配 |
| Firefox 真实交互 | PASS | 153.8.0，27 项；browser-check.json 与 10 张截图 |
| 1280×900 / 375×667 | PASS | 无横向溢出；可见按钮至少 44px；375px 确认按钮在视口内 |
| 鼠标中途松开 / 按住 / 确认 / 重试 | PASS | Firefox 原生 input.performActions |
| 空格 / Escape / 焦点回归 | PASS | 同上 |
| 中文/英文、浅/深色、无浏览器存储 | PASS | 同上 |
| 旧公网与旧资料保留 | PASS | 原 8496 地址仍返回 200；旧根目录各资料目录仍存在 |
| 真机触屏 / 辅助技术实测 | NOT_RUN | 没有以窄视口冒充真机或屏幕阅读器 |
| CAPTCHA 安全效果与生产认证 | NOT_RUN | 本次是 UI 原型，不是安全验证实现 |

额外浏览器检查走通相同公开入口。首次用固定等待 1100ms 的按住断言没有观察到 ready；之后改为等待实际 selected 状态，连续四次“短按取消后马上长按”通过。没有据此发布 60fps 或严格耗时结论。Firefox 的原生持续按键/鼠标动作也独立通过。

新站仅提供固定静态路由与 healthz，不提供旧管理 API、数据库、源代码目录或有效认证令牌。图片与字体没有外部依赖；JS/CSS/HTML 均重新编写。

公网链接依赖这台 VPS 持续运行。此次已启动独立预览进程，未配置开机自启。停服使用 `bash /data/home/epocha-restart-20261129/src/stop.sh`，启动使用对应 start.sh；只操作本原型。

## R019 · Linux 主机与公网验收 · 2026-12-05

公开演示：[https://8500-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters](https://8500-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters)。该链接由指定 Linux 主机提供，主机停止后不可访问。

Linux/amd64、Go 1.27.3：gofmt、`go vet ./...`、完整 `go test -count=1 ./...`、完整 `go test -race -count=1 ./...`、JS 语法检查、`CGO_ENABLED=0` 生产构建均 **PASS**。Linux 二进制 11,600,032 B，SHA-256 `2b25f483c76ef868d59b3526a8db66a0b6715cd1c0a4137298504d1b9a9fc2af`。

公网 Chromium 158 实际读题和操作：**PASS**。涵盖成功兑换与业务核验、入口回勾、错误后自动换题、一次性重放拒绝（challenge 与凭证均 HTTP 400）、动效偏好与播放/暂停、焦点恢复及八种视口。完整机器运行记录位于指定主机 `/data/home/epocha-letters-r019-20261205/evidence/` 与 `/logs/`。

正式 OCR/AI M4、正式人群可读性盲测、Firefox、真机与辅助技术均 **NOT_RUN**。题型保持 `experimental-visual`；管理状态继续 `production_ready:false`。
