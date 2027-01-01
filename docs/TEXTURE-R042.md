# R042 · Texture 非均匀运动与游动遮罩

范围仅第三题 `/play/text-recognition`。历史样本、研究数据、非 Texture 绘制算法、素材及其他题型冻结。沿用 Linux 唯一验收、Go 1.27.3、GitHub 同步、64KiB PNG、服务端私有遮罩，不新增依赖。

## 修改前子集

五档：`classic/easy/standard/enhanced/hell`。前四档默认 `r027`，原先只有 hell 支持候选。

| render_mode | 表现 | 本轮 |
|---|---|---|
| r027（或前四档省略） | 原版动画 | 绘制冻结；当前发题共用纯净字符与校验 |
| adaptive | 冷蓝流形动画 | 同上 |
| negative/deconstructed/contour/fragmented/gestalt | 各自静态实验 | 同上，不转动态 |
| adaptive-negative/relief | 各自静态候选 | 同上 |
| slide/flashlight | 各自交互候选 | 同上 |
| texture | 动态随机点 | 核心重构，五档显式可选，仍须站点/全局双授权 |

用户本轮要求覆盖 R031 的仅 hell 限制，只为 texture 增加前四档显式选择；前四档默认保留原版。旧 verifier 的大小写规则保留，新发第三题统一 25 字符池及 ASCII 大小写无关整串精确校验。历史混合字符采样器与图片算法保留。

## 设计与边界

- 服务端每字独立相位连续位移、旋转与低频弹性变化，每帧重建遮罩；检查字序、边距、防裁切。整体与局部均运动。
- 各噪声层采用空间非均匀、时间平滑调制的可逆离散剪切。置换保持单层公平二值空间分布；字内反向/正交流动。整图同颗粒、色票、占空比、刷新概率，无全局固定平移。有限统计及边缘泄漏仍须 L1–L4 实测，保留阈值。
- WebGL fragment shader 只读取服务端合成图集，`preserveDrawingBuffer:false`、nearest、不混帧；暂停/后台/失效/换题/销毁隐藏并释放资源。WebGL 失败明确报错，不退回旧渲染。JS/DOM/响应不增加答案、遮罩、种子或逐字坐标出口。
- WebGL 不能保证抓帧保密：渲染回调、截屏、挂钩、GPU 及完整网络图集仍可读取。当前已由服务器生成遮罩；未来扩展点是独立授权帧流，不能把 preserveDrawingBuffer 当安全边界。有限循环属于公开材料。
- Texture TTL 按档 30/30/28/26/25 秒，由 token 和 SQLite 同时约束，过期拒绝兑换/替换、不续期。快速替换在生成与消费前拒绝；已有站点预算约束绕过链的新请求。
- L5 枚举 [-8,8]² 最佳平移，正反差异分别累积 30 张；输出原始/归一化/阈值图、区域差、mask/轮廓相关及 SNR，保留匀速静止遮罩负对照。统计通过不意味着不可辨认。
- L6 自动测五档帧速、状态、输入/粘贴/组合输入、模式与档位选择、历史文件身份。真人 1:1 读全六字的 3–8 秒时间、准确率、不适需真人记录，未测不得 PASS。

## 文件边界

修改 texture_visual.go、web/texture-playback.js、visual_modes.go、engine.go、letters_veil.go、httpapi.go、questions.go 的第三题元数据、web/letters-frame.js、web/hold.js 的第三题验证、web/hold-page.js 的第三题选择、web/text-recognition.html、对应测试/诊断及设计索引。

冻结 texture_static.go、非 Texture 绘制算法、experiments/、历史证据、素材、entry/hold 处理与题面、非视觉通道占位。执行数据待指定 Linux 回填；不打完成标签、不替换旧部署。
