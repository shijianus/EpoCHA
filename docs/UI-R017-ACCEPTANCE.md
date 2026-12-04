# R017 · 直接采用用户提供的 SVG

2026-12-04。用户指定 Downloads/epocha-icon.svg 和 epocha-logo.svg，按字节复制至 web/，保留原始路径、配色、比例和路径字标。两题入口采用完整 logo 的原始内联图形，去掉不需要的 title/id 后避免多实例 id 冲突，不增加外站图片依赖。完整 SVG 下载文件原样保留。

完整标志为 80:74，入口 48×44.4px；弹窗顶部 64×59.2px、矮屏 48×44.4px，中央采用 48:48 原始图记。品牌页提供完整标志 160/80/64/48px、图记 48/32/24/16px 展示，只保留两份原作下载。题库、favicon、旧品牌地址均指向对应原作。旧 R016 九份 SVG 归档于 docs/artwork-r016，旧源码素材、失败记录和版本历史保留。

第一题仅修改品牌子树和 embed.css 的一条图记尺寸规则：旧文本小字由原始 SVG 路径字标替代。因 CSP 禁止内联样式，比例适配放在既有 CSS；无 CSP 放宽。冻结测试恢复这两项后仍比较原 R006 哈希，未整体重置哈希。没有修改验证、计时、长按运动、核验 API 或数据代码。

## 检查

- PASS：先修改入口一致性及原文件哈希测试，Linux 上观察到缺少新 SVG 的失败；实现后完整单测通过。保留精确 SHA-256 断言，所有当前/兼容品牌地址返回原作。
- PASS：候选 hold-X3octd 的 134 项，包括桌面、320/360/375/414px 竖屏、568/667px 横屏、极矮视口、边界与交集检查、键盘/合成触摸/取消/回退/续按/超时/核验回勾。
- PASS：发布 api-s8z1zaY0；格式、vet、单测 2.355s、race 50.037s、JS 语法、CGO_ENABLED=0 构建。Windows 编辑、Linux 构建运行，无新增依赖。
- PASS：发布后 inline-entry-HlxeBK 第一题 72 项，外站 SDK 与服务端核验 7 项。
- PASS：Windows 从公网分别下载原图并对比附件哈希：
  - icon：cd32af9b078cf4c7a5fed8436766dd3bd8cd928db6aa632e57c70246c54b0ed6
  - logo：fc317076793f2840885bff30ac361197e55b4300846e3968687dfde0ed2eb50f
- PASS：逐张查看候选 375px/568px 弹窗、320px 品牌页，以及最终公网 logo、弹窗、375px 品牌整页；无裁切或重叠，logo 保持 80:74。
- PASS（仅该项）：发布后 hold-YipIWO 的桌面公网真实核验成功、弹窗关闭、入口绿勾；同轮品牌页 1280/320px、图像加载及比例检查通过。
- FAIL：发布后完整 hold-YipIWO 未全部通过，最后公网移动视口 motion 检查在第 132 项后失败，反馈 The server could not confirm the hold. Please try again. 不把该轮写成 134 项 PASS。

## 外部连接与未测

本轮 VPS 起初休眠，SSH 提示 waking up；其后偶发连接被关闭，浏览器首次访问品牌页 ERR_CONNECTION_CLOSED，重试成功。外部 Playwright 两次长按未完成：一次业务确认失败，一次显示 Verification timed out。第二次资源计时记录 hold 请求约 650/1238/827/1560ms、redeem 1047ms；仅记录观察，不把它当作唯一根因证明。没有为本次品牌替换放宽期限或绕过服务端确认。

真机手机、屏幕阅读器、真人样本及抗自动化效果：NOT_RUN。独立仓库没有 remote，完成后保存 scoped commit 和全历史 bundle 到 Windows，父仓库与旧部署保持。
