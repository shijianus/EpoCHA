# 文本识别统一、全字符覆盖与 Linux 公测 · R026

按用户要求把“流动字母”和“雾纹字母”合并为同一题型“文本识别”。原版容易、普通、增强、
高难度、地狱只表示难度，使用相同的六位字符识别任务与冷蓝色基调。首页现为三题，文字题只占一项。

[公测首页](https://8507-agrddwzirdph7xgmckzvdett74.instabox.tech/)
· [文本识别五档](https://8507-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition)

## 素材与随机生成

以前的雾纹字符池仅包含部分字母及 2–9。本版补齐完整
`ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789`，即 26 个字母的大小写与 10 个数字，
总共 62 个字符。

每个字符都有 Go Mono Bold、Go Bold、Go Medium 三种已批准的基础字形，大写字母还保留四种
原创笔画变体，总计 290 个基础字形。测试逐一检查非空笔画、边界、不同素材的像素差异以及
O/0、I/1/l 等源字形没有复用成相同像素；这些检查不等于真人能清晰区分。

每次挑战使用 crypto/rand 无偏抽样六位字符，至少含一个大写、一个小写和一个数字，再独立采样
字体、字距、偏移、弯折、纹理与动画参数。没有固定答案清单、固定题图轮播或客户端答案数据。
同一答案在不同渲染参数下的画面差异也有测试覆盖。

- [62 字符及其 290 个基础字形](text-recognition-evidence/2026-12-07/text-character-materials.png)
- [五档随机画面抽样](text-recognition-evidence/2026-12-07/text-levels.png)

六位混合字符的有限答案空间为
`62^6-52^6-2*36^6+2*26^6+10^6 = 33,294,892,800`；均匀盲猜单次概率约为 `3.00e-11`。
渲染还有独立变化，但不能承诺数学上的无限、永久零重复或由此证明抗 AI/OCR。

## 合并与安全边界

公开类型只有 `text-recognition`，入口 `/play/text-recognition`，SDK 为 `EpoCHA.mountTextRecognition`。
旧页面重定向到同一入口，旧 API 类型与 SDK 方法仅作别名，返回 canonical 类型。
站点题型白名单归一且去重，并保留原有策略变化失效规则，不能用别名绕过白名单。

新题 verifier 使用版本 2 与域分隔用途 `answer/text-recognition-v1`，整串大小写敏感；0/O、1/I/l
分别判分。旧已签发题继续按其旧 verifier 规则处理，canonical 类型拒绝旧版本、错误长度与用途。
一次性消费、错答终态、站点/来源绑定、PoW、隐藏私有答案与服务端业务核验均保持测试覆盖。

## 执行环境与快照

全部检查、构建、接口探测、浏览器和截图均在指定真实 Linux 主机执行。
Windows 仅编辑、Git、打包、传输与 SSH；没有 Windows 测试或演示。

- Linux 6.18.60-instabox x86_64，UID:GID 1000:1000。
- Go 1.27.3 linux/amd64；Node 22.23.3；Chromium 154.0.8037.57。
- 部署根 `/data/home/epocha-text-recognition-20261207/`，独立端口 8507、配置和 SQLite 数据库；旧部署保留。
- 已批准模块与工具链原样复用，GOTOOLCHAIN=local、GOPROXY=off；未安装系统依赖或调用 OCR/模型服务。
- 平台 HTTPS 入口随目标实例运行；本轮不涉及自有域名/TLS、开机自启或正式 arm64 发布批准。

| 产物 | 身份 |
|---|---|
| 发布源码包 | SHA-256 `f6ddd21c25b85466ec39eed83c72802f4a43ca8bb9ef1ce1554d40949dbf986f` |
| 静态二进制 | SHA-256 `81ae9def54f303342f54982021670aa7db5f2e1c93e959d9c6a0933ba588e5dc` |
| 大小 / 运行时构建 | 11,976,864 B；CGO_ENABLED=0 |

冻结之后只回填公测链接与交付文档，运行代码未再次修改。公开页面和脚本与源码逐字节对账，
进程实际可执行路径及二进制哈希再次核实。

## 交付前检查

| 检查 | 状态 | 结果 |
|---|---|---|
| 旧版本红测 | FAIL（预期） | 实际检出两道文字题和不完整字符池，退出 1 |
| 新功能与完整单测 | PASS | 新增素材、全字符逐档、别名、策略、verifier、一次性与旧题兼容回归；`-count=1` |
| 完整 `make check` | PASS | gofmt、vet、全单测、`go test -race -count=1 ./...`、JS 与平台规则，make 0 |
| 模块/shell 语法与静态构建 | PASS | node --check、bash -n、CGO_ENABLED=0 go build，均 0 |
| 随机批量 2,500 题 | PASS | 五档各 500，全批次 2,500 张图和 2,500 个答案均不同，每档覆盖全部 62 字符 |
| 15 次公网挑战的新鲜性 | PASS | canonical 与两个旧 API 别名 × 五档；返回同一类型，挑战及图像不重复 |
| 公网 Linux Chromium | PASS | 五档、375×667 / 667×320、减少动效、暂停恢复、换题、错答、焦点恢复、地狱档正确兑换与业务核验 200 |
| 首页 Linux Chromium | PASS | 恰好三张题卡，仅一项文本识别；1280×900 / 375×667，无横向溢出，真实指针点击进入统一入口 |
| 用户视觉需求 | 待用户验收 | 不以工程 PASS 代替用户判断 |
| 真人盲测、现代 OCR/多模态 M4、真机 | NOT_RUN | 不继承旧版本数据，production_ready:false |
| 外层 Node 24 / 正式 arm64 完整发布门禁 | NOT_RUN | 本轮是独立公测工程的 Linux amd64 检查 |

批量生成实测如下，数字只对应本主机、本轮数据；不是容量或长期资源验收。

| 难度 | 样本 / 不同图像 | 不同答案 | 字符覆盖 | 最大 PNG | 生成 p95 |
|---|---|---|---|---|---|
| 原版容易 | 500 / 500 | 500 | 62/62 | 45,520 B | 9.550 ms |
| 普通 | 500 / 500 | 500 | 62/62 | 48,559 B | 16.113 ms |
| 增强 | 500 / 500 | 500 | 62/62 | 49,368 B | 15.411 ms |
| 高难度 | 500 / 500 | 500 | 62/62 | 49,128 B | 16.528 ms |
| 地狱 | 500 / 500 | 500 | 62/62 | 51,523 B | 19.239 ms |

Linux 执行的主要命令为 `make check`、逐文件 `node --check` / `bash -n`、
`CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' ...`。批量测量以独立 Go test overlay 加入开发
证据用例执行，不修改发布代码；原始源码副本以 `.go.txt` 保存，避免误加入外层 Go 包构建。

## 证据

日志在 Linux 复制为 `.txt`，内容不改；源码文件名清单与浏览器工装源码副本统一 LF 换行，
浏览器工装原始字节另保留在目标机的 `browser-linux.raw.mjs`。SHA-256 清单对应回收的这些文件。
回收包不包含配置、数据库、站点 secret、浏览器答案输入文件或可恢复答案的随机种子。
全部证据在 Linux 核对 SHA-256 后回收；哈希用于追溯，不是签名或生产批准。

- [机器可读汇总](text-recognition-evidence/2026-12-07/summary.json)
- [命令时间与退出码](text-recognition-evidence/2026-12-07/commands.tsv)
- [完整工程检查](text-recognition-evidence/2026-12-07/full-check.txt)
- [批量结果与逐字符计数](text-recognition-evidence/2026-12-07/volume.json)
- [浏览器交互记录](text-recognition-evidence/2026-12-07/browser/browser.txt)
- [首页截图](text-recognition-evidence/2026-12-07/browser/library-desktop.png)
- [核验成功截图](text-recognition-evidence/2026-12-07/browser/browser-verified.png)
- [SHA-256 清单](text-recognition-evidence/2026-12-07/SHA256SUMS)
