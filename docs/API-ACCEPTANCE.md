# API 题库公测验收 · 2026-11-29

交付目标：主域名展示题库与生成素材；`/play` 使用实际 API SDK 弹窗；每级不少于 11 个不同题型；前两项为简单确认和变速长按；允许应用配置辅助通道。期限记录为 2026-12-01 之前。

## 已实现范围

- 首页 12 个独立题型和一个额外文字辅助通道；轻量/标准/增强各 12 型，36 个等级配置，不冒称 36 个独立题型。10 个视觉题使用每次新生成的 PNG 素材及随机选项；前两种交互的按钮形态稳定，挑战/速度曲线随机。
- SDK `/widget.js` → `/frame`，与 `/play` 完全同源代码；支持跨来源应用嵌入、消息 source/origin/channel 检查、关闭/重置/销毁/过期清凭证。
- challenge、hold、redeem、siteverify；SQLite WAL/FULL、数据目录排他锁、原子一次性消费、站点/Origin/过期/签名难度绑定、错误密钥不消费。
- 应用可限制 origins/types/levels/accessible；配置变化失效既有凭证，删除再加入不复活。业务凭据通过私密文件一次性交付，验证服务存 HMAC 摘要。
- 变速长按：服务端随机曲线推进；中途松手回退；满格保持；鼠标、触屏事件、空格/Enter；没有随机封禁模拟真人识别。
- 视觉题无需声音。辅助文字选择可键盘/读屏/盲文操作，服务器强制检查应用是否允许该方式。视觉和辅助方式的 assurance 分别返回。

## 实测与边界

Linux Go 1.27.3 amd64；CGO_ENABLED=0 服务构建。依赖仅使用仓库已批准版本与已有 Linux 缓存，GOTOOLCHAIN=local、GOPROXY=off。源码编辑在 Windows；格式结果由 Linux gofmt 输出回本机保存再同步，未在 VPS 编辑源码。

- 单测、vet、race、格式与 JS 语法：PASS。先红证据包含 api-red、config-red、access-policy-red、policy-sync-red、signed-difficulty-red。
- 新测试包含错误 secret 不消费、签名篡改、单次作答、过期、跨站、两个独立数据库句柄并发、真实子进程退出后的重放、目录锁、辅助开关、类型/等级策略、站点删除与策略变更、长按回退与完成锁定。
- 生成素材：十种视觉题每种 24 次增强等级生成，未见完全相同 PNG；PNG 均 ≤64KiB。只是有界工程样本，不能推出随机空间统计或抗 AI。
- Firefox 153.8.0：桌面 1280×900、窄屏 375×667，138 项，包括全部视觉题三个等级的服务端核验闭环、窄屏逐型操作、长按回退/满格不强制松手、辅助键盘流程；保存 28 张截图。
- 独立两个本地 Origin 的 Firefox 接入：7 项，包括共享 iframe、伪造消息拒绝、错误 secret 不消费、重放拒绝、reset/destroy、应用禁止辅助方式与未知 Origin 拒绝。
- 视觉题自动操作使用 Linux 测试工装读取私有 verifier 并选择正确选项；没有公开答案路由，也没有生产跳过验证分支。这是工程验收，不是机器破解测量或普通人可读性验收。
- 首轮手机计数字体偏小，已放大并重截；双层滚动改为 iframe 内容高度加外层单滚动。
- 发布曾发生“端口已释放、旧进程尚未释放目录锁”，新进程正确拒绝。脚本已改为等待旧进程完全退出，原始失败日志保留，后续发布重新验证。

明确未完成：普通人/视障/听障真实人群测试、屏幕阅读器与盲文硬件、真机触摸、现代 AI/OCR 攻击效果、容量与长期运行、生产防护资格。当前 12 型只完成题库第一批与 API 公测框架，不能宣称巨量题库最终完成或可靠证明真人。几何/文字基础题与低成本交互可能被自动化解出；生产接入仍需独立风险策略和效果证据。

VPS 证据根 `/data/home/epocha-restart-20261129/evidence/`：138 项浏览器检查见 api-validated-browser.log 和 api-browser/results.json；最后一项仅收紧未知 API 为 404，先红记录 unknown-route-red.log，修正后的全量 Go/race 与跨来源 SDK 检查见 api-route-final-check.log / api-route-final-embed.log。该收紧后未重复全部 138 项，相关已知 API 通过跨来源测试复核。截图在 api-browser/。旧 `/data/home/epocha-unified/` 及 8496 入口保持独立，所有旧文件与坑记录保留。

服务启动后由独立进程运行，未配置 VPS 重启后的开机自启。`start.sh` 可恢复，`stop.sh` 验证进程身份后停止，`deploy-api.sh` 完整检查后发布。
