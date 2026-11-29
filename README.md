# EpoCHA · Foundation 01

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
