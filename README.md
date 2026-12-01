# EpoCHA · Foundation 01

> **第二题 EpoCanvas 变速长按（R006）**：入口 `/play/hold`（别名 `/play?type=hold`），按住变速前进、中途松手回退、满格自动完成并锁定，不要求马上松手。独立 SDK 扩展 `/hold.js` 提供 `EpoCHA.mountHold`，复用真实 API。第一题的九个界面文件冻结并逐字节校验，`/play` 原样。详见 [第二题验收](docs/HOLD-ACCEPTANCE.md) 与 [接入说明](docs/API-INTEGRATION.md)。

> **当前逐题重做，首先验收第一题。** `/play` 仅展示截图样式的横框：点击 → 加载环 → 服务端成功后勾选，无弹窗；外部 SDK 使用完全相同的组件。首页保留旧版素材与失败记录。详见 [R003](docs/DECISIONS.md) 和 [第一题验收](docs/ENTRY-ACCEPTANCE.md)。旧题库的通用选项形式已被用户否定，旧工程检查不等于需求验收。下文 Foundation 01 为历史记录。

> **影片细节精修 R004**：原页面实测 315×76、16px 正文、方框收起、渐淡加载弧、400ms 绘制细绿勾。加载最短 800ms 且必须先得到真实 API 成功；减少动态偏好取消动画等待。见 [精修验收](docs/ENTRY-DETAIL-ACCEPTANCE.md)。

> **转圈修正 R005**：按原页面实测重做为分段变速的蓝弧 + 独立转动并淡出的遮罩，重试从头播放。见 [转圈验收](docs/SPINNER-ACCEPTANCE.md)。

当前 Linux 启动用 `bash start.sh`，发布前完整检查用 `bash deploy-api.sh`，停服用 `bash stop.sh`。源码在 Windows 编辑，Linux 上编译和运行。构建使用已批准的 Go 1.27.3、modernc SQLite v1.46.1、x/image v0.36.0，不引入其它依赖。

私密配置在部署根 `private/config.json`，SQLite 在 `data/api.db`，均不入源码仓库。初次配置由二进制 `-init -config PATH` 以 O_EXCL + 0600 生成，内容不打印；应用通过 -provision-site 创建独立 site_key 与 secret；secret 写入指定 0600 交付文件，验证服务仅保存 secret_digest。配置 origins / accessible，可选 types / levels 限制。请勿复用公测站点 secret 作为真实应用凭据。响应 success 表示挑战完成与一次性凭证有效，不是抗 AI 认证。

公开入口：https://8500-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/ ，测试界面为同域 `/play`。

---

2026-11-29 全新基础验证框。独立源代码、独立服务、独立公开入口。

先读 [设计](docs/DESIGN.md)、[决策](docs/DECISIONS.md) 和 [历史教训](docs/LESSONS.md)。这是交互界面原型，不能用于身份验证，也不签发任何 token。

Linux，Go 1.27.3，纯标准库；前端原生 JavaScript，无构建依赖、无 CDN。既有 Node 仅用于开发检查，gcc 仅供 race 检测；部署二进制使用 CGO_ENABLED=0。

```sh
make check
make build
./bin/epocha-foundation -listen 0.0.0.0:8500
```

指定 VPS 使用 `bash start.sh` 构建独立 release 并启动，`bash stop.sh` 只停止与进程收据完全一致的本原型。旧服务、旧数据和旧源码不会被这些脚本读取或更改。服务器重启后需再次执行 start.sh；本轮未配置开机自启。

交互：点击入口 → 按住圆环 0.9 秒（也可聚焦后按住空格/Enter）→ 确认 → 体验完成。中途松开取消；刷新按钮重新开始；Escape 关闭。支持中文/英文、浅色/深色和窄屏；偏好只保存在页面内存。
