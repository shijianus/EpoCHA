# 第一题：截图样式的框内验证 · 2026-11-29

> R003 历史记录：后续按影片逐帧精修为 R004，原测量和证据保留。当前结果见 ENTRY-DETAIL-ACCEPTANCE.md。

本轮仅按用户最新要求重做第一题。独立基础模块内修改源码，Windows 保存，Linux VPS 构建、运行和浏览器测试。原仓库、原部署、原数据库及 8496 进程保持独立；旧版代码由 Git 历史保存。没有新增依赖、没有安装软件。

## 可见行为

- `/play` 不再展示题型/等级/方式选择面板，直接调用实际 SDK 第一题。
- 横框 292×70 CSS px，浅灰 `#f9f9f9`、细灰边框、英文 “I'm not a robot”、左侧加载弧。右侧按参考位置绘制蓝灰循环箭头，服务名称为 EpoCHA。参考图的 reCAPTCHA 商标未被当成自托管服务名称。
- 点击方框/文字 → 框内加载 → 真实 API 成功后勾选；文字不移动、不改为中文成功提示。没有 dialog、遮罩、题目选择或二次确认。
- iframe 仅作为隐藏跨站 API 传输窗口，不可聚焦；失败和过期可点横框重试。底部“核验结果”仅为测试页的业务服务器检查工具，不属于 SDK 组件。
- 首页仍保存旧版素材，第一题的展示也换成真实 SDK。其它素材标为待逐题重做，旧版工程检查不代表用户接受了题型表现。

## 执行证据

Linux Go 1.27.3 amd64，GOTOOLCHAIN=local、GOPROXY=off、生产 CGO_ENABLED=0。Firefox 153.8.0 与 Node 24.14.0 均使用 VPS 既有工具。无 Windows 运行时依赖。

- PASS：格式、vet、Go 单测、race（-count=1）、全部生产 JS 语法。发布日志 `evidence/inline-entry-final-deploy-20261129.log`；race 58.927 秒。
- PASS：43 项第一题真实浏览器检查，证据 `evidence/inline-entry-Nq2MKE/results.json`。1280 / 375 / 320 宽度；尺寸/文字/底色、无横向溢出、无弹窗、加载状态、隐藏 iframe、重复启动、成功勾、错误 secret 不消费、一次性核验与重放、空格/Enter、重置、过期、来源/窗口/旧消息隔离、错误与重试、销毁中的异步工作、未知 Origin 拒绝。
- PASS：实际公网 HTTPS `/play` 点击 → 勾选 → 业务核验；首页保留素材并挂载同一组件。公网截图与 43 项结果在同一证据目录。
- PASS：另跑 7 项跨 Origin SDK/服务端检查，`evidence/inline-entry-final-browser-20261129.log`。包含应用关闭辅助通道策略。
- PASS：从 Windows 作只读外网请求，`/play` 返回 HTTP 200，新第一题页面存在，无 select 或旧弹窗文案。
- PASS：Git diff 空白检查。最终运行 release：`releases/api-5gyUqckm/epocha-foundation`。

浏览器测试对 challenge 请求人工增加 1.4 秒延迟，只用于稳定截取真实请求未完成时的加载状态。该延迟仅在测试驱动注入，不进入 SDK 或服务。所有成功状态仍等待真实 redeem，所有核验均调用真实 siteverify。失效测试通过测试驱动推进 Date.now，验证 getResponse 不返回过期凭证。

先红记录 `evidence/inline-entry-6HEVSC/failure.json`：旧版横框不符合尺寸。中途 `inline-entry-rW673e` 的前 34 项完成后，伪造消息测试因 Firefox 不接受构造函数中的跨站 WindowProxy 失败；测试改为构造事件后定义 source，未修改生产消息校验以迎合测试。后续全项通过。

NOT_RUN：真人/视障/听障人群、实际读屏与盲文设备、真机手机、Chrome/WebKit、抗 AI/OCR、容量长期运行。旧 138 项题库浏览器脚本为被否定的旧 UI 留档，本轮没有重跑，不沿用其通过结论。第一题仍只说明 interaction-and-work 流程完成，不证明可靠识别人类。

## 重跑

在 VPS 源码目录运行 `PREVIEW_URL=https://8500-agrbyynqio6qojnhjiwwmbvrce.instabox.tech RUN_EMBED=1 bash check-entry.sh`。脚本先检查 9223/18510/18511 端口空闲，建立独立 Firefox profile 和临时测试站点/库，结束后停止自己启动的进程；保留证据。测试凭据随机生成且保存在源码之外的 0600 文件，绝不提交 Git。

服务使用既有 private/config.json 与 SQLite；本轮没有修改服务端消费规则。未增加 VPS 重启自启配置。
