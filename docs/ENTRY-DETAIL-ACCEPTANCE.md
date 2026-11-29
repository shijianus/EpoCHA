# 第一题影片细节精修 · R004 · 2026-11-29

范围：用户要求进一步查看影片细节、精细复刻第一题。保留无弹窗与实际 API；不推进其它题目。

## 参考观察

实际通过 YouTube 播放器查看 `https://www.youtube.com/watch?v=lW4tKkgOKeE` 的 0–3 秒，截取开场、点击、加载和绘制勾的 16 个时间点。0.35 秒仍有方框，0.45 秒收起，0.6–1.1 秒为加载弧，1.2–1.5 秒绿勾从短笔逐步画完。截图在本机 `artifacts/entry-20261129/ref-detail-*.png`，完整参考画面在 `reference-clean-0p8.png`。

也打开影片里的原页面 `https://neal.fun/not-a-robot/`，读取可见元素的实际几何：横框 315×76 CSS px、文字 16px、白底方框 27px、正文距左边约 55px、图标 32px、小字 10px、右边距约 16px。修正 R003 根据缩放截图估计的 292×70。该参考页面由 Windows 浏览器查看，不属于 EpoCHA 的运行或测试环境。

原页面截图 `reference-idle-actual.png` 等包含设备倍率（473×114 图像对应 315×76 CSS px），不能把图像像素误当 CSS 尺寸。视频编码/缩放会模糊边缘，不以像素完全相同作为结论。

## 实现

- 恢复上述宽高、间距与字号，保留 #f9f9f9 底、#d3d3d3 边线、3px 圆角和浅投影。
- 蓝灰图标用自行编写的 SVG 更接近参考轮廓和三段颜色。服务名称保持 EpoCHA。未复制第三方图片、字体或脚本；系统字体栈优先已有 Roboto，再 Helvetica/Arial，因此不同主机缺少 Roboto 时字形仍存在差异。
- 方框用 70ms 收起；加载弧用带淡尾的渐变与旋转；绿色 #008000 的细线勾用 400ms 路径绘制。正文、图标与边框在状态变化时不移动。
- 只有真实 API 成功后才可展示成功，最低加载呈现 800ms。待呈现响应不暴露给 getResponse/onSuccess；重置/销毁取消等待，呈现前再次复核有效期。
- 原生减少动态偏好停止动画并取消最低等待。保留键盘操作与状态播报；不把自动化浏览器检查写成真人或读屏设备测试。

## 验收证据

先红：`evidence/inline-entry-xYSTLf/failure.json` 在旧版 292×70 上触发尺寸失败。候选版 54 项通过：`evidence/inline-entry-7xfDT2/results.json`。新增快响应路径使用真实本地 API，不使用假的成功结果；慢路径只在测试驱动注入网络延迟。

原生减少动态偏好 5 项通过：`evidence/inline-entry-13cOxE/results.json`，Firefox 独立 profile 的 `ui.prefersReducedMotion=1`，实测 matchMedia 为 true，旋转与勾路径动画均停用，API 成功不再等待 800ms，实际 siteverify 仍成功。

最终发布 PASS：格式、vet、单测、race（-count=1，56.897 秒）与全部前端 JS 语法。日志 `evidence/entry-detail-deploy-20261129.log`，实际运行 `releases/api-HuWyrrlQ/epocha-foundation`。

最终浏览器 PASS：57 项，`evidence/inline-entry-vfiF3t/results.json`；包括 1280/375/320 宽度、新几何/间距、400ms 路径绘制、未收到 API 时不成功、真实快响应最低展示时间、等待期间重置/销毁/过期、原有全部生命周期与核验检查、实际 HTTPS 首页及 /play 完成业务核验。另跑跨 Origin 7 项 PASS；合计连同减少动态偏好共 69 项。日志 `evidence/entry-detail-browser-20261129.log`。

最终截图同在 `inline-entry-vfiF3t`：`public-idle/loading/success.png`、三个视口的状态图，以及检查路径在 0/120/280/400ms 的截图。路径截图通过测试驱动暂停并定位真实 CSS 动画时间以便视觉检查，生产不包含截图或暂停分支。

运行环境仍为 Linux VPS，Go 1.27.3、Node 24.14.0、Firefox 153.8.0，使用已有依赖缓存。生产 CGO_ENABLED=0，GOTOOLCHAIN=local、GOPROXY=off。全部源码在 Windows 修改后同步；未引入 Windows 运行时依赖。

NOT_RUN：真人/视障/听障人群、辅助硬件、真机手机、Chrome/WebKit 的 EpoCHA 实测、抗自动化效果、容量长期运行。保留 R003 和更早题库的证据，不将它们自动计入本轮结果。服务仍未配置 VPS 重启自启。
