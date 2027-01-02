# EpoCHA · Foundation 01

当前实验入口：[最新 Texture R042.3 · Instabox Linux](https://8548-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=texture)。2027-01-02重新从GitHub检出、构建及稽核；公开Linux浏览器四种绘图场景、750帧像素、19组模式/档位和7种显示条件通过。L1/L3/L4/L5/L7仍FAIL，实验部署不等于需求、生产或抗AI/OCR验收。见 [本轮部署身份、完整退出码与原始证据](docs/DEPLOYMENT-R0423-2027-01-02.md)。

旧版入口独立保留：[R042.2 / 8547](https://8547-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=texture)、[R041 地狱档](https://8544-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=texture)、[R043 高难度冻结副本](https://8546-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=enhanced&render_mode=texture-r041)。经用户明确授权仅回收历史8540的公网入口，其进程、源码与数据保留。见 [R041 收据](docs/DEPLOYMENT-R041-2027-01-01.md)。

R034.2 · 本地 `hell / adaptive` 把 12 片按六位等分，每位先完整显影再收窄。配套的 Canvas 渲染器也用于采集 OCR 过渡帧。指定 Linux 对这次修改的验收为 **BLOCKED**，待授权推送 WIP 后从 GitHub 检出。下方 `r034.1` 的数字仅用于对照。见[版本与复测记录](docs/DESIGN.md#cold-blue-r034)。

R034（2026-12-15 复测）· 二维扰字「冷蓝流形 · 动画」在地狱档的「历史对照」中。仅选此模式可用 `/play/text-recognition?level=hell&render_mode=adaptive`。`r034.1` 每 1.8 秒循环显示六位，支持半速。见 [接入与版本识别](docs/API-INTEGRATION.md) 和 [指定 Linux 实测记录](docs/DESIGN.md#cold-blue-r034)。本轮未发布公网服务，下面的试玩链接均对应历史版本。

R031（2026-12-08）：二维扰字先选难度，仅地狱档显示视觉模式，其余四档保持原版。
[R031 历史 Linux 试玩](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition) ·
[地狱档](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell) ·
[API 分类与接入](docs/API-INTEGRATION.md) · [交付与验收](docs/R031-DELIVERY.md)。
分支 `codex/r031-hell-visual`；R030 成果完整保留在父提交 `2b802d3`。以下是历史记录。

R029 产品接续分支为 `codex/r029-interactive-integration`，从 R028 `080a83d` 继续。
原有三题与素材保留，第三题增加受双重允许列表控制的六个实时静态候选；原 R027 动画为默认。
实现、Linux 命令、交付证据与分支/服务接续关系见 [R029 集成记录](docs/R029-INTEGRATION.md)。

**宪法（2026-12-07）：严格禁止任何Windows测试、禁止任何Windows部署展示。** 构建、检查、浏览器及公测全部在指定 Linux 主机执行，Windows 仅用于编辑、Git、传输与 SSH；见本目录 AGENTS.md。

[R027 历史 Linux 公测 · 地狱档](https://8508-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell)。

2.2 技术说明、参数、样本与评测边界见 [Fog Letters 2.2](docs/FOG-LETTERS-2.2.md)。

上一轮公测：[R025 首页](https://8506-agrddwzirdph7xgmckzvdett74.instabox.tech/)。字符契约见 DECISIONS R026，当前地狱档 2.2 见 R027，交付前全部在 Linux 测试；历史入口保留作对照。

历史 R026 已通过 Linux 单测、竞态、2,500 题批量检查与公网浏览器交互：[公测首页](https://8507-agrddwzirdph7xgmckzvdett74.instabox.tech/) · [文本识别](https://8507-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition)。验收见 [QUESTION-UI](docs/QUESTION-UI.md#r026-文本识别统一与全字符覆盖)。

当前题库有三题。文字题短名为「二维扰字」，入口 `/play/text-recognition`；原版容易、普通、增强、高难度、地狱是同一题型的五档。每题从完整 A–Z、a–z、0–9 现场抽取六位，包含大小写字母和数字，按原大小写判分；字体、布局、纹理和动画独立变化。支持换题和键盘输入。前四档可暂停，冷蓝流形动画可切换半速。旧文字题地址与 SDK 方法仅作别名。见 [API 接入](docs/API-INTEGRATION.md) 与 DECISIONS R026。

> **第二题 EpoCanvas 变速长按（R006）**：入口 `/play/hold`（别名 `/play?type=hold`），按住变速前进、中途松手回退、满格自动完成并锁定，不要求马上松手。独立 SDK 扩展 `/hold.js` 提供 `EpoCHA.mountHold`，复用真实 API。第一题的九个界面文件冻结并逐字节校验，`/play` 原样。详见 [第二题验收](docs/HOLD-ACCEPTANCE.md) 与 [接入说明](docs/API-INTEGRATION.md)。

> **当前逐题重做，首先验收第一题。** `/play` 仅展示截图样式的横框：点击 → 加载环 → 服务端成功后勾选，无弹窗；外部 SDK 使用完全相同的组件。首页保留旧版素材与失败记录。详见 [R003](docs/DECISIONS.md) 和 [第一题验收](docs/ENTRY-ACCEPTANCE.md)。旧题库的通用选项形式已被用户否定，旧工程检查不等于需求验收。下文 Foundation 01 为历史记录。

> **影片细节精修 R004**：原页面实测 315×76、16px 正文、方框收起、渐淡加载弧、400ms 绘制细绿勾。加载最短 800ms 且必须先得到真实 API 成功；减少动态偏好取消动画等待。见 [精修验收](docs/ENTRY-DETAIL-ACCEPTANCE.md)。

> **转圈修正 R005**：按原页面实测重做为分段变速的蓝弧 + 独立转动并淡出的遮罩，重试从头播放。见 [转圈验收](docs/SPINNER-ACCEPTANCE.md)。

当前 Linux 启动用 `bash start.sh`，发布前完整检查用 `bash deploy-api.sh`，停服用 `bash stop.sh`。源码在 Windows 编辑，Linux 上编译和运行。构建使用已批准的 Go 1.27.3、modernc SQLite v1.46.1、x/image v0.36.0，不引入其它依赖。

私密配置在部署根 `private/config.json`，SQLite 在 `data/api.db`，均不入源码仓库。初次配置由二进制 `-init -config PATH` 以 O_EXCL + 0600 生成，内容不打印；应用通过 -provision-site 创建独立 site_key 与 secret；secret 写入指定 0600 交付文件，验证服务仅保存 secret_digest。配置 origins，可选 types / levels 限制。请勿复用公测站点 secret 作为真实应用凭据。响应 success 表示挑战完成与一次性凭证有效，不是抗 AI 认证。

历史 R024 演示保留作对照：[旧文字题五档](https://8505-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters-veil)。此页以下为历次实现记录，当前名称与字符范围以 R026 为准。

历史公开演示提供各版本的独立入口。[流动字母](https://8500-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters) · [雾纹字母初版](https://8501-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters-veil) · [雾纹字母整字重构版](https://8502-agrddwzirdph7xgmckzvdett74.instabox.tech/play/letters-veil)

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
