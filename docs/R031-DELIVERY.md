# R031 · 地狱档专属视觉模式

2026-12-08，接续 R030 `2b802d3`，分支 `codex/r031-hell-visual`。决策见 DECISIONS R031。
本轮只优化第三题的分类、默认选择、UI 与 API/SDK 校验，不改任何渲染器的字形、布局或视觉参数。

## 实际入口

- [完整题库](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [二维扰字 · 默认增强原版](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition)
- [二维扰字 · 地狱档视觉模式](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell)
- [地狱档 · 曲面正负空间](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell&render_mode=adaptive-negative)
- [地狱档 · 冷蓝动态](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?level=hell&render_mode=adaptive)
- [简单确认](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play) · [变速长按](https://8512-agrddwzirdph7xgmckzvdett74.instabox.tech/play/hold)

研究/盲测入口沿用 R030 公开资料，明确属于旧测量集。本轮没有重新测量 OCR、AI 或真人可读性。
8508–8511 旧进程、数据与配置均保留，原二进制 SHA-256 在新部署前后核对一致。

## 最终行为

| 难度 | 视觉模式界面 | 签发行为 |
|---|---|---|
| 原版容易 classic | 隐藏、禁用 | 原版 r027 |
| 普通 easy | 隐藏、禁用 | 原版 r027 |
| 增强 standard | 隐藏、禁用，默认档 | 原版 r027 |
| 高难度 enhanced | 隐藏、禁用 | 原版 r027 |
| 地狱 hell | 原版 / 当前实验候选 / 历史对照 | 默认 r027，显式选择获授权候选 |

`mode:visual` 仍表示答题通道；`render_mode` 才是地狱档渲染选择。非地狱档传候选时直接 API 返回
HTTP 400 `request-rejected`，SDK 同步抛 TypeError。生成、预算扣减和挑战替换前即拒绝。
旧方法别名同样受约束；已有短期挑战不被重新解释。

目录新增 `text_profiles`，每档包含名称、默认模式和可用模式；页面直接使用这份分类。
兼容字段 `text_levels/text_render_modes` 保留，模式增加 group/levels。切出地狱后清除 URL 残留模式，
销毁旧组件与凭证；重新进入地狱回到原版。第一、第二题的冻结界面与交互均未修改。

## Linux 工程验证

指定主机：Debian GNU/Linux 13.7，Linux 6.18.60-instabox x86_64，uid/gid 1000。
Go 1.27.3 linux/amd64，Node v22.23.3，Chromium 154.0.8037.57；未安装工具或依赖。
本次 amd64 公测不扩大正式 linux/arm64 支持范围。Windows 未执行构建、测试、接口或浏览器探测。

红测确实失败：候选在非地狱档进入生成，目录没有分档分类。新测试覆盖副作用之前拒绝、旧挑战不消费、
渲染预算不扣减、站点允许列表、五档默认原版及直接生成入口。原矩阵改为五档原版 + 八种地狱候选，
没有用 skip 把非法组合计成通过。历史离线五档算法/数据仍保留，不当作公开签发支持范围。

完整检查使用现有脚本，实际执行：

```sh
export PATH=/data/home/.cache/epocha-go1.27.3/go1.27.3/bin:$PATH
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=vendor TMPDIR=/var/tmp
cd /data/home/epocha-r031-20261208/candidate
bash docs/r030-check.sh /data/home/epocha-r031-20261208/evidence/full
```

退出0。格式、vet、Linux守卫、Shell/JS、评分器、完整单测、完整 `go test -race -count=1 ./...`、
CGO_ENABLED=0 静态构建和360组历史像素/几何对账全部 PASS，各命令退出0。
完整单测59.106s，race254.458s，仅代表本次主机运行。单测与race都包含真实Linux浏览器和跨来源SDK。

公网 HTTP 已通过：9个产品路由、13个合法组合、32个非法组合、默认原版、被拒替换不消费旧挑战和替换重放。
公网 Linux Chromium 浏览器 PASS，退出0：原有三题、13种有效组合、真实换题、错答与自动换题、
模式/难度切换、候选残留清理、默认原版、六种显示环境（桌面、320px、横屏、高DPR、125%缩放、减少动效）、
键盘取消与焦点恢复、暂停恢复、研究与盲测入口均完成检查。弹窗等待解码、淡入结束与稳定布局后才截图。
最后从公网实际题面读入六位字符，成功兑换并完成业务核验；agent作答不计真人研究。

原始证据见 [完整命令与退出码](r031-evidence/full/commands.tsv)、
[race](r031-evidence/full/race.txt)、[公网HTTP矩阵](r031-evidence/http-result.json)、
[公网浏览器结果](r031-evidence/browser-public/result.json) 和 [源/产物身份](r031-evidence/source-and-binary.sha256)。
已查看默认增强原版、地狱静态候选和公网终态截图；源码/图片未出现凭据或私有评测真值。

## 源码与产物

Linux 根 `/data/home/epocha-r031-20261208`；独立端口8512、配置、数据库与日志。
源码归档从测试时的Git index导出原始LF字节，包含运行源码及检查工具，不打包历史大体积证据目录或vendor。
Linux复制已校验的既有锁定vendor，不在线下载。归档在candidate目录解包后直接接受完整检查及静态编译。
后续只增加文档和证据，运行源码不变。

| 对象 | SHA-256 |
|---|---|
| source-runtime.tar.gz | `9d20dde158f3f352ac4341dab429cbc01d5ecf6dfc06ccc4ab51a58947c27b31` |
| 8512实际运行二进制 | `4e0f39c8a2ef184ec1d36bdc9f25b62eb8d6804fa7983d6103e4161416084d1e` |

checksum用于识别文件，不是签名或保密保证。工程、公测可达性、人工需求验收和抗OCR/AI分别报告；
真人可读性、真机、辅助技术与本轮OCR/AI效果均为NOT_RUN，历史测量限制不因本轮工程通过而改变。
