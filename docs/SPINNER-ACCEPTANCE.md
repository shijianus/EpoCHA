# 加载转圈修正 · R005 · 2026-11-29

用户指出 R004 的转圈不像。原因：R004 使用固定 conic-gradient 弧线匀速转动，虽然部分截图接近，动态过程不符。本轮只修正加载动画及重试的动画起点。

## 参考测量

在参考影片对应的 neal.fun/not-a-robot 页面实际点击第一题，读取浏览器动画和计算样式；独立截取 0/125/250/375/500/625/750/1000ms 的动画画面。只作为参考观察，不导入第三方脚本/图片或字体。

- 圆弧外径 36px、边线 6px、整体 scale .75，呈现约 27px 外径；蓝色 #4d90fe，占上/右两个四分之一圆。
- 2.5 秒旋转三圈，实测角度节点为 0ms/0°、250ms/135°、500ms/245°、1500ms/700°、1875ms/810°、2500ms/1080°，各段线性插值。不能简化为全程同角速度。
- 同底色半圆遮罩为 38×19px，绕完整圆心旋转；1 秒从 45°/不透明到 225°/全透明，然后反向重复。
- 125ms 对应蓝弧 67.5°、遮罩 67.5°/0.875；500ms 为 245°、135°/0.5；750ms 为 358.75°、180°/0.25。这三个时刻清楚区分旧的固定渐变实现。

本机参考截图在 `artifacts/spinner-20261129/reference-*.png`。为捕获原页面自动跳题之前的不同相位，测试观察复制可见组件到临时 DOM 并暂停浏览器 CSS 动画；该观察页面的整条宽度与原布局不同，因此只用于圆弧相位对照，不用来证明整体布局。

## 修改与验证

组件改为独立圆弧和遮罩，按上述尺寸和角度运动；去掉额外淡入与固定渐变。减少动态模式下不转动、显示静态半圆。重新进入 loading 时重置 CSS 动画 currentTime 并播放，避免同一浏览器帧内 reset/open 复用旧相位。

先红证据：`evidence/inline-entry-NWtwwR/failure.json`，旧版缺少独立弧/遮罩。第二次发现真实重试问题：`inline-entry-QFndio/failure.json`，角度/透明度样本全部吻合但同一帧 reset/open 未重置旧动画；修复后 `inline-entry-tesnQO/results.json` 66 项 PASS。减少动态偏好 `inline-entry-Z0iRKe/results.json` 5 项 PASS。

本轮新增 12 项：独立元素、10 个时间点的角度/透明度/尺寸/缩放实测、重试动画归零；每点同时截取真实 Linux Firefox 图像，保存 `spinner-phases.json` 和 `spinner-<ms>ms.png`。不是仅以源代码字符串存在作为验收。

最终发布 PASS：格式、vet、单测、race（-count=1，58.722 秒）与生产脚本语法，日志 `evidence/spinner-deploy-20261129.log`。运行版本 `releases/api-jjOP7OPJ/epocha-foundation`。

最终浏览器 PASS：69 项，`evidence/inline-entry-3kzVkf/results.json`，含实际公网页面的加载→成功→业务核验；另跑跨来源 SDK 7 项 PASS。连同减少动态模式 5 项，本轮合计 81 项。日志 `evidence/spinner-browser-20261129.log`。最终动画各相位和公网截图同在 `inline-entry-3kzVkf`。

源码只在 Windows 修改；构建、服务与 EpoCHA 浏览器测试在 Linux VPS。沿用 Go 1.27.3、Node 24.14.0、Firefox 153.8.0，无新增依赖；CGO_ENABLED=0 生产构建。API 的有效期、800ms 最低呈现、一次性核验规则均未改动。

旧实现与失败记录保留。NOT_RUN：真机手机、辅助硬件、真人效果、Chrome/WebKit 的 EpoCHA 动画一致性；浏览器计算样式与截图对照不等于像素级完全一致认证。
