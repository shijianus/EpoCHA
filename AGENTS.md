# AGENTS.md — epocha 工程约定

给后续会话的约束。你（agent）在此仓库工作时必须遵守本文。
设计基线在 `docs/DESIGN.md`（v2）；**修订理由与历史错误表述在 `docs/DECISIONS.md`**。冲突时以 DECISIONS 的 ADR 为准，且必须先改文档再改代码。

## 宪法：测试与部署只允许 Linux（2026-12-07，最高优先级）

**严格禁止任何Windows测试、禁止任何Windows部署展示。**

- 本条覆盖整个项目、`restart/` 内的独立工程、临时副本、CI、诊断工装和浏览器。Windows 只允许编辑源码与文档、Git 操作、打包传输和通过 SSH 操作已授权的 Linux 主机。
- 所有项目构建、单测、竞态、静态/语法检查、接口探测、浏览器交互、截图采集、评测、演示服务和公测部署，必须在真实 Linux 环境执行；验收与展示必须使用指定的 Linux 目标主机。禁止 Windows 本机 localhost 演示，也禁止 Windows 浏览器测试远端 Linux 页面。
- 禁止为运行项目而使用 Windows overlay、锁替身、跳过 Linux 专属用例或仅交叉编译后冒充 Linux 验收；旧 ADR 中允许 Windows 诊断的条款自本日起失效，旧证据保留原日期且不得复用为当前验收。
- Linux 不可达或工具缺失时记录 **BLOCKED**，不得回退 Windows。公测交付必须提供真实 Linux 公网 URL，并记录源码快照与产物 SHA-256、主机 OS/架构、工具链、实际命令和退出码；公开入口由 Linux 浏览器实测。
- 用户要求重新公测不等于要求改动视觉参数或认定需求通过；工程测试、公测可达性、人工需求验收和抗 AI/OCR 效果分别报告。Linux amd64 公测不扩大既有正式 Linux arm64 支持范围。
- 本项目指定的 Linux 测试机 SSH 入口（用户于 2026-12-13 提供）：`ssh -p 2222 ibssh_ddxbqgy4mxfqnrtm4e6kpqpoc4@ssh.instabox.sh`。已核实主机为 Linux x86_64；该主机用于临时/工程测试，不扩大正式支持范围（仍为 Linux/arm64），也不授权将服务绑定到公网地址。每轮仍需记录主机、工具链、源码与产物信息。
- 源码、配置与文档只在本地工作树修改；禁止在目标 Linux 主机直接编辑、打补丁、覆盖或通过 SSH/SCP/rsync 写入仓库文件。更新须在本地提交并推送到 GitHub，再由目标主机从 GitHub 拉取并检出对应提交。临时运行数据与构建缓存须隔离在临时目录，不回写仓库。
- 用户于 2026-12-13 授权在该 Linux 主机下载本次运行所需工具；仍须使用项目锁定的 Go 1.27.3 和已批准依赖，不得借此新增依赖或升级版本。

理由与旧决策覆盖范围见 `docs/DECISIONS.md` ADR-042。

## 项目是什么
自托管人机验证服务（CAPTCHA）：单 Go 二进制 + SQLite。三层防线 = PoW 成本门槛 → 生成式题池 → 风险打分决策。
`/siteverify` 采用 reCAPTCHA **风格**的契约（`secret`/`response`/`remoteip` → `success`/`challenge_ts`/`hostname`/`error-codes`），
**不声称无条件兼容所有现成 SDK**（v2/v3 的额外参数未实现）。

## 当前实现进度（阶段 1、2、3A、3B、4A、4B、5A、5B 已完成，2026-10-18）
已实现：`config`、`store`（三条增量迁移 0001/0002/0003 + 原子条件消费 + 题池绑定）、`pow`、`token`
（`chal`/`resp`/`qver` 三把域分隔密钥）、`risk`（有界固定窗口计数器 + 代理信任裁决）、`api`（`/api/challenge`、`/api/redeem`、
`/siteverify`、`/healthz`）、`admin`（站点与凭据生命周期、来源策略、模式/生成器配置、`/api/admin/generators` 与
`/api/admin/pool` 只读观测，独立监听器）、`generator`（生成器契约 + `arithmetic-baseline-v1`）、
`pool`（后台预生成 worker：水位迟滞、有界批次、CPU 让步、指数退避）、`cmd/server`（优雅关闭 + worker 生命周期）、
`cmd/devclient`、`docs/scripts/{stage1,stage2,stage3a}.sh`、`docs/STAGE3A.md`。
**3B 新增**：`generator/textimage.go`（`text-image-v1`：32 字符集、固定 6 位、五档有界渲染参数、
字形包围盒几何校验保证不裁切不重叠、`image.Gray` → PNG）、`0004` 迁移（`asset_blob`/`asset_mime` + 单题字节 CHECK）、
题池**全局图片字节预算**与行数上限在同一条 SQL 内判定、判分只读 verifier（`QuestionVerifierForChallenge`）、
图片经公开 DTO 以 base64 内联下发（**没有**裸媒体端点）、图片桶独立水位与让步节奏、
`EPOCHA_GENERATORS` 生成器白名单、`cmd/preview`（本地预览 + 演示后端）、`cmd/evalgen`+`cmd/evalocr`+`internal/eval`
（离线样本与评分器）、`cmd/devseed`（验收用受控注入）、`docs/{STAGE3B,NOTICE}.md`、`docs/scripts/stage3b.sh`。
**4A 新增**：`web/widget/v1.js`（生产 widget：零依赖原生 JS、`EpoCHA.render/getResponse/reset/refresh/destroy`、
中英双语、Shadow DOM 直挂**不用 iframe**、状态机 idle/loading/ready/solving/submitting/verified/expired/error/destroyed、
单实例单任务 + 换代丢弃晚到响应 + 重复点击不二次兑换 + 过期清空 token + `destroy` 释放监听/计时器/worker/Blob URL、
多实例隔离、隐藏字段落在 **light DOM**（Shadow DOM 里的 input 不参与表单提交））、
`web/widget/v1.worker.js`（PoW worker，纯 JS SHA-256；Blob 与同源文件两条路径跑**逐字节相同**的源码，由测试钉住）、
`web/widget/widget.go` + 公共端口 `GET /widget/v1.js`、`/widget/v1.worker.js`、
`cmd/exampleapp`（开发专用示例业务后端：只有服务端 `/siteverify` 返回 `success:true` 才写留言；固定验证目标；
CSP 四档 blob/worker-file/no-worker/none；默认 loopback 强制）、
`internal/pow/testdata/pow_vectors.json`（**JS 与 Go 共享**的固定向量：Go 侧断言"实现==文件"，Node 侧用 worker 原始字节断言同一文件）、
`docs/scripts/browser/`（Firefox 自带 WebDriver BiDi + Node 内置 WebSocket，**零第三方依赖**的真实浏览器交互测试）、
`docs/{WIDGET,STAGE4A}.md`、`docs/scripts/stage4a.sh`、`make stage4a-check / widget-checks / browser-check`、
`docs/scripts/ocr-baseline.sh`（把退出码分层变成可执行事实）。
后端新增一条**收紧**规则：`site_key` 在 URL 与请求体（redeem 时是 URL 与 token 所属站点）同时出现时必须一致，
冲突一律 400 `invalid-request`，且**排在任何状态消费之前**（被拒的 redeem 不消耗唯一作答机会）。
**4B 新增**：`cmd/exampleapp` 的 `/fixture` + `/fixture-init.js` + `POST /guestbook-form`（文档最小接入示例的
**可运行版本**：容器在 form 内、两个脚本都 defer 保序、初始化走外部同源文件、原生表单 POST；表单与 JSON
共用同一个 `commitProtected`，表单侧同样走字段白名单）、widget 的 `form` 选项（元素或当前文档内 form 的 id；
`fieldName` 非空而容器不在任何 form 内 ⇒ `render()` 抛 `TypeError` 且不留孤儿字段）、
`bidi.mjs` 的 `setViewport/viewportMetrics/subscribeEvents`（真实窄视口）、
`internal/eval` 的 `Normalizer`（`(string,bool)`，默认注入**生产** `generator.TextImage.NormalizeAnswer`，
畸形输出单独计 `Malformed` 且留在分母里；旧的会删内部空白的 `upper` 档已删除）、
`docs/scripts/ocr/{Dockerfile,ocr1.sh,run-baseline.sh}`（隔离 OCR 容器：`--network none`、样本只读挂载、
`ground-truth` 从不进容器；`make ocr-container / ocr-baseline-real`）、
`cmd/blindtest` + `docs/scripts/blindtest.sh` + `make blindtest`（一条命令的人工盲测入口，导出无凭据）、
`docs/scripts/stage4b.sh` + `make stage4b-check`、`docs/STAGE4B.md`。
后端另一条收紧：`Origin: null` 不再被当 URL 解析（Firefox 原生 form POST 实测就发这个），
改为回落 `Sec-Fetch-Site` 判定；真跨站 Origin 仍直接拒。
**4B 的 OCR 真实数字**（tesseract 5.3.4 + eng 4.1.0，固定最强配置，holdout 各 100 张，分母含工具失败与畸形）：
低档 **96%** / 中档 **31%** / 高档 **3%** 整串严格通过率 ⇒ **低档挡不住通用 OCR**，
生产默认不得落在低档；高档好看也**不**改变 `production_ready:false`（DESIGN §8.4、红线 14）。
**5A 新增**：`internal/config/keyfile.go`（每一把密钥材料都有 `EPOCHA_<NAME>_FILE` 入口；env 与 `_FILE`
同时非空 ⇒ **拒绝启动，不做优先级**；文件校验落在 `os.Stat` 解析后的目标上，group/other 位必须为空、
≤4096B 不截断；内容与路径不进错误文案）、`GET /readyz`（就绪 = 连接 + schema 版本 + **写路径可用**；
不领题不消费 token；2s 边界且沿用请求 ctx；只回一个词）、`internal/store/deploy.go`
（`Backup` 用 `VACUUM INTO` 出一致性快照 + manifest；`VerifyBackup`；`Restore` **保守恢复**；`Ready`）、
`cmd/ops`（backup/verify/restore/check/admin/admin-recover，随镜像交付）、`cmd/loadtest`（开发期**有界**负载工具）、
`deploy/docker/{Dockerfile,compose.yml,.env.example,nginx.conf.example}` + 根 `.dockerignore`、
`docs/{DEPLOYMENT,BACKUP-RESTORE,STAGE5A}.md`、`make stage5a-check`。
**5A 的两条纪律**：(1) 备份**不是** `cp` 主 `.db`——WAL 模式下那会得到"存在但落后"的库（理由与能力测试见 ADR-014）；
(2) 旧快照**不**保持备份之后的消费/撤销/停用状态 ⇒ 恢复必须把快照里所有"还能被接受的东西"一次性失效
（challenges 终态、responses/pool/site_secrets/admin_keys 清空、sites 全禁用、装入新的管理凭据），
并用**新的** master 启动且**不设** `EPOCHA_MASTER_KEY_PREVIOUS`。容器化与恢复演练验收通过**不等于**题型抗 AI/抗 OCR 通过。
**5B 新增**：`internal/store/lock.go`（数据目录的 `flock(LOCK_EX|LOCK_NB)` 排他锁：非阻塞、锁文件**永不删除**、
不是 PID 文件）；服务在 `store.Open`（含迁移）**前**持有、`db.Close` **后**释放；`cmd/ops` 的 `admin-recover`（按 `--db`）
与 `restore`（按 `--out-dir`）取同一把锁，`--admin-base-url` 探活 flag 已删除；`backup`/`verify` **明确不取锁**
（在线一致性快照允许与服务并发）；`ErrLockHeld`（被占用 → 先停服）与 `ErrLockAccess`（uid/挂载不对 → 换身份）分族；
`cmd/loadtest --pace` 节流；`cmd/server`/`cmd/ops` 的**真实子进程**互斥测试；`docs/STAGE5B.md`、`make stage5b-check`。
**5B 收尾轮新增**（ADR-017）：**第一版正式支持范围只含 B 路径**（宿主 `CGO_ENABLED=0` 静态编译 +
named build context 装配），A 路径（容器内编译）保持**可选、NOT_RUN**——这是缩小支持范围，不是把它写成通过；
`stage5b.sh` 的结论改为**只由必需项决定**（必需 FAIL⇒1、必需 BLOCKED/NOT_RUN⇒3、全 PASS⇒0），
可选项（A 路径/amd64/UID 65534）如实输出不决定退出码且 `opt_pass` 缺执行证据直接拒绝，
超范围项（人工可读性、抗 OCR/抗 AI、难度档）只登记边界、永不打印 PASS；分类逻辑自带 9 条负向自测
（`bash docs/scripts/stage5b.sh --selftest-classify`，已用变异验证：删规则⇒2 条 FAIL、并进必需项⇒4 条 FAIL）；
新增门禁**第 2.5 步＝启动配方演练**（照 `DEPLOYMENT` §11 在隔离部署根真起一套：readyz／容器内管理命令／
真实闭环／同 token 重放被拒／`--force-recreate` 后消费状态仍在／stop 后端口释放／只定点清理本步资源），
外加 compose↔`.env.example` 变量名**双向对账**与"相对绑定按项目目录解析"两条静态判据；
`DEPLOYMENT` §4/§11 启动配方改写（旧版 `cd deploy/docker` 与"make 在仓库根执行"自相矛盾，
且 `> keys/master` 无覆盖保护＝重跑毁密钥），改为仓库根 + `-f/--project-directory/--env-file` + `set -C`；
修正 `Makefile` 的 `run:` 配方（`run: build` 后接 TAB 使 make 把 `@mkdir` 当 prerequisite，`make run` 自 5A 起就是坏的）。
**5B 之后的核实与修正**（ADR-018，2026-10-19；不改功能面）：`admin-recover` 的"提交/清理边界"里有一个真实缺陷——
保留判定写在 `Close()` 错误返回**之后**，于是"提交成功 + 收尾失败"会删掉库里已生效、且是唯一副本的凭据文件。
现在的口径是：**清理凭据文件的判据必须是数据库事实**（`store.AdminKeyAdopted` 另开 `mode=ro` 连接核查——
服务句柄是 `SetMaxOpenConns(1)`，同一连接看得见自己未提交的写入，用它会得出假结论），
只有"key_id 生成前失败"与"提交前失败且核查确认库里没有这条"才允许删；
提交已确认后的收尾错误是一条**警告**（文案必须写"凭据已生效、不需要重跑"，退出码 0）；
未知方向时保留。文档同步修正四处口径：版本串会随构建改变二进制与哈希，**不为此重建候选**；
`admin key`／`master`／`pepper` 三种丢失的处置与所需材料分列（`BACKUP-RESTORE` §5.5）；
plain Docker/Compose 里 `unhealthy` **不会**自动重启容器，进程退出才归 `restart` 策略管，
不引入 autoheal、不拿健康检查无条件 kill（`DEPLOYMENT` §8.5）；
"SQLite 多进程会破坏一次性消费"这个绝对表述是错的——保证来自原子条件更新（ADR-004）而非进程数，
**本项目只支持单实例是实现与运维边界**，本轮不开放多实例、不改锁策略。
新增 `deploy/preflight.sh`（目标机**只读**预检：不安装/不提权/不拉镜像/不创建/不改防火墙/不 kill/不读凭据内容）
与 `docs/TRIAL-DEPLOYMENT.md`（待确认的试部署计划，含三种访问方式对应三个不同 Origin 的配法）。
**5B 的两条口径**：(1) `flock` 是建议锁，只约束按规矩办事的进程——同等文件权限下绕开本仓库代码直接开库的程序
不受它阻止，不得把它写成防恶意本地进程的机制；(2) "备份可信"只包含 checksum 与 `integrity_check` 两件事，
manifest **无签名** ⇒ 不得宣称抵御恶意替换（备份目录的可写者就是备份内容的作者），也不得宣称快照具有保密性。

**5C-M1 新增**（管理控制台第一批，2026-10-19；不是"阶段 5C 完成"）：`web/adminui/`（内嵌原生 HTML/CSS/JS，
零框架零构建、无第三方 CDN/字体，默认中文界面）+ 管理监听器上的 `GET /admin`、`/admin/`、`/admin/app.js`、
`/admin/app.css`（**公共监听器上没有这些路由**，边界由挂载点保证）；四个视图 = 凭据入口（`whoami` 验真、
显示公开 `key_id`、凭据只在 JS 内存、不进四类浏览器存储、401 清状态、错误分族不笼统）、
站点列表（真实 API + 游标分页 + 加载/空/失败态，**没有**任何编造的 QPS/成功率/趋势）、
创建站点（模式/题型/难度/PoW，201 里一次性展示 secret + 用户主动复制 + 明示取不回）、
站点详情（名称/模式/题型/难度/PoW/两个 TTL/两个限流/`allow_missing_origin`/精确 Origin 列表/启停，
只发改动字段、保存后 `GET` 复读对账、脏标记**按表单分部**、确认横幅叠加不重建表单、
题型显示服务端 `experimental`/`production_ready` 与 `note` 原文）；
`docs/scripts/admin-demo.sh`（loopback 双监听 + 空临时库 + 运行时随机 0600 凭据文件，
凭据不打印、不由页面获取，Ctrl-C 只清本轮）与 `docs/scripts/admin-ui-check.sh` + `make admin-demo / admin-ui-check`；
后端唯一最小扩展：`PUT /api/admin/sites/{id}` 可改**名称**（`store.SiteUpdate.Name`，
不参与判定 ⇒ 不提升版本；撞 UNIQUE ⇒ 409；`site_key` 仍不可改），理由见 ADR-019；
测试新增 `web/adminui/adminui_test.go`、`internal/admin/ui_test.go`、
`cmd/server:TestAdminUISitsOnlyOnAdminListener`、`docs/scripts/browser/adminui_browser.test.mjs`（十项真实交互）。
**5C-M1 的三条口径**：(1) 管理页面挂在管理监听器上**不等于**放宽网络边界——不发布管理端口、
不把 `EPOCHA_ADMIN_LISTEN` 改成 `0.0.0.0`、不加 CORS、不加未鉴权的管理代理路由，Docker 边界原样；
(2) 页面壳可未登录加载（静态、无数据），但每个 `/api/admin/*` 仍独立鉴权，
"能取到页面"永远不得被写成"能读到数据"；(3) 403/5xx 两支错误文案、剪贴板写入、真机移动端、
辅助技术实测都是 **NOT_RUN**（无对应端点或无权限，不是通过），题池/审计/凭据轮换的页面**不存在**。

**2026-11-05 题型扩展新增**（ADR-024，不是新的阶段完成）：`shape-grid-v1`（3×3 图形点选，
`answer_type=cells`，非纯文字输入）、`shape-count-v1`（两类图形计数，`answer_type=pairs`，
两个数字输入）、`text-image-v3`（6 字符抽象文字：字形层加权模糊/正弦位移/擦除点/低对比，
逐字 HMAC verifier 允许最多 1 个字符替换，verifier 208B）。三者一律 `experimental:true` /
`production_ready:false`；M4、人工可读性、辅助技术、真机移动端、抗 AI/抗 OCR 全部 **NOT_RUN**，
不得把图形题写成"机器解不了"或把 v3 的覆盖守卫写成"人能读出来"。widget 增至三种输入
（`text`/`cells`/`pairs`），gzip 实测 22,740B（预算 30KiB）；逐字 verifier 的"有密钥时离线枚举"
边界见 ADR-024。站点**仍只选一个** `generator_id`，按权重混合多题型仍未实现。
操作与 M1–M4 见 `docs/QUESTION-TYPES.md`。

**2026-11-12 M4 Gate B 实测（历史 FAIL，未复测）**：正式 1,000 题/型 ×7（Wave 1/2 全部七型）
结果 6,836/7,000（97.66%），7/7 FAIL（≥80% 且 p95<1 CPU 秒），2026-11-14 复核 6,824/7,000 同为 FAIL。
证据在 `docs/reviews/CAPTCHA-M4-BASELINE-2026-11-12.md` 与 `docs/reviews/audit-evidence/2026-11-14/`。
七型备注（管理面）已改为"实测 FAIL + 当前源码未复测、数字不自动继承"（ADR-034 §8）——
不得再把这七型的 M4 写成 NOT_RUN，也不得把旧数字当成当前源码的测量。

**2026-11-12 题库整改新增**（ADR-030 / ADR-031，不是阶段完成）：新增 Wave 1
`tile-rotation-v1`（3×3 路径块旋转，`masks`）、`symbol-path-v1`（6×6 符号路径，`path`）、
`crowd-find-v1`（36 选 1 程序化非人形角色，`select`）、`visual-rank-v1`（5 卡线段数排序，`order`），
与 Wave 2 `progressive-target-v1`（三轮 3×3 定位，`sequence`）、`shell-track-v1`（三轮四容器；
服务端预渲染 33 帧 PNG 雪碧图，`sequence`，`Motion:true`）、`silhouette-assembly-v1`
（5 部件/5 槽位离散旋转装配，`placements`）。注册题型增至 **19**；`shape-grid-v1` 增加
kind/category 的 negative polarity 指令修饰器（fill 固定 positive，答案空间仍 C(9,k)）。
全部 `experimental:true` / `production_ready:false`，默认不加入站点。新增 7 种交互渲染器放在
`web/widget/v1.interactive.js`（按需同源加载）：core gzip 28,968B、模块 10,311B、合计 39,279B，
由 `release-check.mjs --widget-size` 守护（core<30KB、模块<30KB、合计<40KB）。`pipe-connect-v1`
完整管道整改仍 **BLOCKED**（legacy `cells` verifier 无法表达逐格 edge mask，需新 ID/version）。
M4、人工可读性、辅助技术、真机移动端、GIF disposal 与 Chrome/Firefox/WebKit 动画一致性、
真实浏览器 E2E 全部 **NOT_RUN/BLOCKED**；`cmd/preview` 是自包含 text 页，非 text 答案会明确拒绝，
不算交互预览验收。审计与门禁结果见 `docs/reviews/CAPTCHA-BANK-REMEDIATION-2026-11-12.md`。

**尚未实现**：题型权重与多生成器选择、风险打分、自动淘汰、非视觉等价通道（音频等）、
widget 的 `fallback_base` 与多站点配置面、阶段 4 的人工验收项（"题型人工各过 5 次"、辅助技术实测）、
真机移动端验证（本轮窄屏是 headless 真实视口，不是真设备）、
管理控制台的题池观测/审计/凭据轮换视图（5C-M1 只交付站点主流程，导航里不放指向空页的标签）、
统计与分级淘汰（阶段 5 其余部分）、CF 边缘（阶段 5 之后评估）。单节点容器部署包已在 5A 交付。
**阶段 3A 只有"文本基线题型 + 题池工程骨架"两层（PoW + 一次性题目）**：第三层风险打分不存在，
且 `arithmetic-baseline-v1` 的答案**可由公开 payload 程序化推出**——不得在响应或文档里把它说成抗 AI/抗 OCR 题型，
也不得用"随机实例多"论证安全性（DESIGN §8.4、ADR-011、红线 14）。
阶段边界与验收：`make stage1-check` / `stage2-check` / `stage3a-check` / `stage3b-check` / `stage4a-check` / `stage4b-check` / `stage5a-check` / `stage5b-check` / `admin-ui-check`；
标签只打 `stage-3a-done`、`stage-3b-done`、`stage-4a-done`、`stage-4b-done`、`stage-5a-done`、`stage-5b-done`，**不打 `stage-3-done`、`stage-4-done`、`stage-5-done`、`stage-5c-done`**
（第三层风险打分不存在；阶段 4 的人工验收项与非视觉通道仍未做；阶段 5 的后台页面/统计/淘汰不存在；
5C 只交付了管理控制台的站点主流程——题池/审计/凭据轮换视图不存在，所以 5C 不算完成。
里程碑标签 `admin-ui-m1-done` 的正文必须写明覆盖范围与 NOT_RUN 清单）。
`make stage5a-check` 的退出码是**三态**：0=全 PASS、1=有 FAIL、3=无失败但有 BLOCKED/NOT_RUN（部署与恢复演练没跑完就不是验收通过，"文件都写好了"不算）。
`make stage5b-check` 也用同一套三态，但结论**只由必需项（受支持的 B 路径）决定**：
可选项（A 路径容器内编译、amd64、root 场景的 UID 65534）保持 NOT_RUN/BLOCKED **不阻塞**打完成标签，
前提是把它们如实列成"未纳入正式支持范围"（ADR-017）——缩小支持范围是决定，不是通过。
5B 完成标签还要求**跨进程与跨容器的互斥演练、恢复失败边界、启动配方演练、持续演练**都实际跑过。
标签正文必须写明覆盖范围：仅 B 路径 / `linux/arm64` / 实测 UID/GID，**不**代表 A 路径、amd64、公网 TLS、
人工可读性或抗 AI/抗 OCR 已通过。
包装层实测：`make` 只会报 **0 或 2**（任何非 0 都被折叠成 2），所以"make stage5b-check 退出码 3"这种写法是错的；
需要真码就 `bash docs/scripts/…`，或读脚本最后打印的 `RESULT=` 与 `SCRIPT_RC=` 行。

## 硬性技术约束
- **只用 Go，纯 Go 依赖，禁止 cgo**。禁止引入 JVM、MongoDB、Postgres、Redis、外部二进制（ImageMagick/fontconfig/headless chrome）。
- 目标机器：1 vCPU / 1GB RAM / 50GB 磁盘。常驻 RSS `[目标]` <100MB、二进制 `[目标]` ≤35MB；遵守 DESIGN §13 与 ADR-006 的标注纪律。
  已有的 `[实测]` 是**功能闭环形状**而非稳态：3A 服务进程 VmRSS=VmHWM=15.1MB（200 题 + 20 次完整流程）；
  3B 含图片桶（≥20 条 ready 图片题）+ 20 次混合闭环后 VmRSS=18,776kB / VmHWM=18,904kB / Threads=10，
  二进制 10,813,732 字节（含 x/image 光栅路径与内嵌 148,672B 字体）。**不得**据此宣布"预算达标"——长期运行、
  真实流量形状、图片预算满载仍未测；也**不得**拿 3A 的 15.1MB 冒充图片题实测。
- 已批准依赖：`modernc.org/sqlite v1.46.1`（BSD-3，锁版本原因见 ADR-007）+ **`golang.org/x/image v0.36.0`**
  （3B 经我批准引入，用于字形光栅；锁版本原因：v0.37.0 起要求 go≥1.25，会隐式升级工具链。
  字体许可与传递依赖 `golang.org/x/text v0.34.0` 记录在 `docs/NOTICE.md`）。
  除此之外仍**只有标准库**；新增任何其它依赖、系统级安装、在线调用必须停下问我。
- **`GOTOOLCHAIN=local`（已写入 Makefile）**：构建不得隐式下载/切换 Go 版本。2026-11-02 用户已明确授权升级，本次固定 **Go 1.27.3**（ADR-020）；保留历史 go1.24.5/linux-arm64 测量记录，不把新工具链构建自动当成已经运行验收。
- **OCR 容器是开发期评测工具，不是依赖**：`docs/scripts/ocr/Dockerfile` 里的 tesseract 只在隔离容器里跑
  （官方基础镜像 + 官方仓库；识别阶段 `--network none`、样本只读挂载、答案文件不进容器），
  `cmd/server` 与生产镜像**不含**也不调用它。"禁止引入外部二进制"这条约束的对象是服务运行时，
  不要把它读成"不许在本机做离线测量"，也不许把它变成服务依赖。
- 权威状态（防重放账本、题池、统计）在 VPS 源站 SQLite。**这是工程选择，不是平台限制**——Cloudflare 免费计划**可以**使用
  SQLite-backed Durable Objects（ADR-001 已更正旧的错误断言）。CF 边缘是阶段 5 之后的评估项，不在阶段 1。
- 前端 widget：原生 JS 零依赖，gzip `[目标]` <30KB，中英双语，键盘可完成、`aria-live` 播报、移动端适配。
  4A 的 `[实测]`：`v1.js` 原文 48,412 B / **gzip 16,687 B**；4B 加了 `form` 归属规则后是
  原文 50,784 B / **gzip 17,704 B**（预算内，由 `make widget-size` 守护）。
  **移动端 375px 已在阶段 4B 真实测过**（原表述是错的）：Firefox 147.0.2 的 BiDi 端点**支持**
  W3C 规范的 `browsingContext.setViewport`，375×667 与 414×896 都能设进去（断言 `innerWidth`/`clientWidth`
  实测相等）；此前记成"BiDi 不给视口设置命令 ⇒ BLOCKED"，实际是客户端只试过 `browsingContext.resize`
  与 `emulation.setViewport` 两个**不存在**的命令。教训：**能力边界必须由能力测试给出**，
  不要把"我没实现的那个调用失败了"读成"平台不提供"。这仍不等于真机移动端测试（DPR 是被设进去的）。

## 安全红线（违反即视为 bug，不接受"以后再说"）
1. token 必须 HMAC-SHA256 签名，含过期与站点绑定；签名密钥用**带域分隔的 HMAC 派生**（按 purpose + kid，DESIGN §6）。
   难度、TTL、站点、challenge id 必须在签名覆盖范围内；服务端以**库中行为权威**复核 PoW 参数，不接受客户端自报。
2. 密钥、摘要、token tag 的比较一律 `crypto/subtle.ConstantTimeCompare`。
3. 一次性消费的四条保证（ADR-004，缺一不可）：**原子条件状态转移**（检查旧状态与写入新状态在同一条 SQL 内）、
   **同一事务提交**、**检查 `RowsAffected == 1`**、**测试证明**（同池并发 / 两个独立 DB 句柄 / 进程重启后重放）。
   禁止"读-判-写回"。`db.BeginTx` 已发起 `BEGIN`，**严禁在 `*sql.Tx` 上再执行 `BEGIN IMMEDIATE`**（嵌套事务错误）。
   `SetMaxOpenConns(1)` 只是简化实现，**不是安全边界**，不得据此声称并发安全。
4. `secret_key` 只存带 pepper 的 HMAC 摘要，仅创建时展示一次；不存明文、不可找回。secret 校验必须先于任何状态消费——
   **错误 secret 不得消费其他站点的合法 token**。
5. 每题数据分**公开 payload** 与**服务端私有 verifier 数据**：答案、可推导答案的种子、判分秘密材料**绝不下发**、
   **绝不落库明文**、**绝不写日志**。容差验证由题型自行实现，**不得**为凑 HMAC 精确匹配而牺牲合理容差（ADR-003）。
   **3B 的图片版**：PNG 元数据、字段、文件名、日志里不得出现答案 / 可恢复答案的种子 / `PrivateVerifier` / 密钥；
   但**图片里可见的字符本身不是秘密**，不得把它描述成密码学保密（ADR-012 #6）。
   资产与 MIME 必须成对，媒体声明与资产不一致即 fail closed；判分路径**不读**资产。
6. 所有输入严格校验 + 大小上限（`http.MaxBytesReader`）+ 字段长度与格式上限；公开端点必须有**有界**限流
   （状态条目硬上限 + 清理策略），否则随机源地址可撑爆 1GB 内存。
7. SQL 100% 参数化；动态列名/排序走白名单映射。
8. 错误响应只暴露既定错误码族（`/siteverify` 用 reCAPTCHA 族；`/api/*` 用自有有限码集），**不透露哪一层失败**。
9. 来源地址默认只信真实连接地址；`X-Forwarded-For` / `CF-Connecting-IP` / `remoteip` 仅在 trust-proxy 显式开启且连接来自受信网段时采信（有测试）。
10. 随机数：安全语义（seed / nonce / 答案参数）只用 `crypto/rand`；图形抖动可用 `math/rand` 但每次独立播种、不共享实例。
11. 日志字段白名单；`secret`、token 全文、answer 不出现。验证方式是**按值扫描哨兵**，不是按字段名 grep。
12. 安全关键状态**事务提交之后**才返回成功；提交失败一律 fail closed。只有访问统计可异步，防重放账本不可（ADR-006）。
13. **没有测试就不要改动安全相关代码**（`internal/token`、`internal/pow`、`internal/store` 的消费路径、`internal/risk`、`internal/admin` 鉴权）。先补测试。
14. 论证题型安全性必须分别给出 M1 题面随机空间 / M2 答案空间与接受容差 / M3 随机猜测通过率 / M4 每次尝试成本（ADR-002）。
    **M4 未测的题型不得声称抗 AI/抗 OCR**：`text-image-v1` 目前就是这种状态（本机无离线 OCR、无人工数据），
    管理面必须保持 `experimental:true` + `production_ready:false`，评测通过也**不等于**生产安全认证。
    **不得**用"用了 CSPRNG / 字体随机 / 噪声 / HMAC / 多步骤"或"题面组合数很大"直接证明抗 AI；3 次尝试下 M3 累计 >10% 的题型不得启用。
15. 不得仅凭通过率判定题型被机器破解并自动下线；淘汰必须分级（候选告警 + 人工确认，多信号同时成立才自动降权，ADR-006）。
16. **离线写这条数据目录的操作必须取 `internal/store/lock.go` 的排他锁**（`admin-recover` 按 `--db`、恢复到数据目录的 `restore` 按 `--out-dir`），
    服务自身在迁移前持有、关库后释放。HTTP 探活、端口可达性、PID 文件都**不是**可接受的替代判据（ADR-015）。
    反过来：**不要给 `backup`/`verify` 加锁**——在线一致性快照的正确语义是允许与服务并发，强制停服会让按频率备份变得不可持续。
    锁文件永不删除；冲突一律非阻塞拒绝，并区分"被占用 → 先停服"与"锁文件不可写 → 换到与数据目录属主同 uid"。

## 目录约定
`cmd/{server,devclient,devseed,preview,evalgen,evalocr,exampleapp,blindtest,ops,loadtest}`、
`internal/{api,pow,token,store,pool,generator,risk,admin,config,version,eval}`、
`internal/store/migrations`、`web/{widget,preview,adminui}`、`web/widget/`（生产 widget 与 worker + 内嵌 handler）、
`web/adminui/`（管理控制台内嵌静态资源 + 白名单 handler：**只**挂在管理监听器上）、
`deploy/docker`（Dockerfile + compose + `.env.example` + `nginx.conf.example`）、`deploy/cloudflare`、`docs/{,scripts,scripts/browser}`。
`internal/eval` 与 `cmd/{preview,devseed,evalgen,evalocr,exampleapp,loadtest}` 是**开发期**代码：`cmd/server` 不得链接它们
（`cmd/ops` **不是**开发期代码：它随生产镜像交付，但只提供 backup/verify/restore/check/admin/admin-recover 六个动作，不是管理平台）
（`stage3b.sh`、`stage4a.sh` 各用 `go list -deps` 钉住，4A 还要求它**必须**链接 `web/widget`），
生产 HTTP API 不得有任何答案出口。`docs/scripts/browser/` 是 Node ESM 测试代码：只用 Node 内置能力
（`node:test`、全局 `WebSocket`、`vm`）与本机 Firefox 的 BiDi 端点，**不得引入 npm 包**。
偏离此结构要在 DESIGN §15 写理由。测试与被测文件同包同目录；集成测试用 `t.TempDir()` 建独立 DB，禁止依赖外部环境或本机已有文件。

## 每阶段工作流（固定顺序）
1. 读 `docs/DESIGN.md` §17 对应验收标准 + `docs/DECISIONS.md` 相关 ADR。
2. **先写测试**（此时应红）。阶段内测试**不得用 `t.Skip` 占位**；未来阶段的占位测试要单独列明、不计入验收。
   因外部条件不可用而必须跳过时，用 `t.Skip`/`skip` 表达并在门禁里换算成 **BLOCKED**，
   **不许**用"直接 return"把它记成通过。
3. 实现到绿。
4. `make fmt-check vet race`（`-count=1` 不吃缓存）全通过；阶段 1 验收跑 `make stage1-check`。
5. 更新 DESIGN（§19 加一行索引）与 DECISIONS（若产生新决策）。
6. commit → **只有真实验收全部通过**才 `git tag stage-N-done`。失败就报告失败，不打完成标签。
   标签一旦打上**不移动、不删除**；之后发现问题就追加修复 commit（3A 标签的规则同样适用于 `stage-3b-done`）。

### 验收状态三态（写报告与脚本都适用，不许混用）
- 工程测试：**PASS / FAIL**。
- 外部条件不足（缺工具、缺授权、缺素材）：**BLOCKED**。
- 本轮没执行：**NOT_RUN**。
- **禁止**"PASS：某项未测"这类混合表达。可以（也应该）单独测"阻塞检测逻辑本身"并把它记为 PASS，
  但那**不是**效果评测通过，报告里必须分列。
- **退出码分层**：`二进制` / `go run` / `make` 三层各测一次并记录真实值——
  实测 `go run` 把任何非 0 折叠成 **1**（真实码只在 stderr 的 `exit status N`），
  `make` 把任何配方失败折叠成 **2**。所以"包装层会透传 3"是错的假设，需要机器可读结论时
  **先 build 再直接跑二进制**（见 `docs/scripts/ocr-baseline.sh`）。
- shell 里**不得用 `cmd | head`/`| tail` 掩盖上游退出码**（`ls glob | head -n1` 就是这一类）；
  用 bash glob 数组 + `-f` 检查，或 `|| rc=$?` 显式捕获。

命令见 `Makefile`，`make help`。关键项：`make build` / `make test` / `make race` / `make vet` / `make fmt-check` /
`make check`（fmt-check+vet+race+size）/ `make stage1-check`（端到端，真实暴力求解 PoW）/ `make secret-scan` /
`make stage3b-check`（= check + secret-scan + stage1/2/3a-check + 3B 的 21 项端到端）/
`make eval-samples`（离线样本集，输出 `eval-out/` 不入库）/ `make ocr-baseline`（真实码只在脚本/二进制层，见下）/
`make widget-size` / `make widget-checks`（JS 语法 + JS↔Go 共享 PoW 向量）/
`make stage4a-check`（**只跑 `docs/scripts/stage4a.sh`**：脚本内部把 fmt-check/vet/race/size/secret-scan/widget-size/
stage1/2/3a/3b 各跑一次并逐条记录退出码）/ `make browser-check`（只跑浏览器交互，需外部已起好服务与 exampleapp）。
**shell 必须保留退出码**：脚本用 `set -euo pipefail`，禁止用 `cmd | tail` 让下游成功掩盖上游失败。

## 仓库与推送
远端：`origin = git@github.com:shijianus/EpoCHA`（private，SSH 已认证为 `shijianus`）。Go 模块路径 `github.com/shijianus/EpoCHA`（与 origin 一致）。
**推送策略（2026-10-19 更新，取代 2026-10-17 的"不自动 push"约定）：每个完成且通过对应测试的开发里程碑，本地 commit 之后及时推送到已配置的 SSH origin；不要积累十几个本地提交而不保存远端。**
顺序固定为：**测试 → 检查这次要推的提交内容 → commit → push → 回读远端核对**（"push 返回成功"不等于"远端已保存"，要用 `git ls-remote` 比对 OID）。
仍然成立的边界：非快进（远端有别人的提交）⇒ 展示分叉并停下来问，不 `--force`、不 `reset`、不擅自 rebase 已共享历史；
同名不同 OID 的远端标签 ⇒ 停止并报告，不覆盖、不移动旧标签；推送范围里发现真实敏感信息 ⇒ **停止推送并报告**，不把已泄露的历史推上去再说；
需要远端备份但没完成的工作 ⇒ 只能推到明确的 WIP 分支，不混进 `main` 的完成状态；失败代码不冒充完成。
工具或工作区另有确认要求时遵守实际确认机制，**不要为了推送去改工具配置或 SSH/Git 全局设置**。
既有边界不变：
- **禁止 `--force` / `--no-verify`**；非快进（远端有别人的提交）→ 停下来问用户，不要 rebase 或覆盖。
- **禁止删除或移动已推送的阶段标签**（`stage-0-done` 等）。
- **禁止把真实密钥材料提交进仓库**，即使 private：`EPOCHA_MASTER_KEY`、`EPOCHA_PEPPER`、站点 `secret_key`、`admin_key`、`.env`、`*.key`、`*.pepper`（已在 `.gitignore`）。
  理由（DESIGN §6）：git 历史不可撤销；private 的访问面不等于零；pepper 与 DB 同库存放会让摘要保护直接失效。仓库只放 `.env.example` 占位符。
  验收脚本里的密钥必须是**运行时随机生成的演示密钥**，写进临时目录并在清理时删除。
- 题库、语料、字体、图片素材属非机密资产，可以提交（R3 许可另议）。GitHub 单文件 >100MB 拒收、仓库 >1GB 告警：超限时改用 Git LFS 或"由生成器按 seed 确定性派生"而不入库。
- 提交前跑 `git status` 复核暂存内容；发现高熵串、`*_key`、`credentials` 之类可疑内容就停下来问。

## 停止并问我（不要自作主张）
- 要**删除已有文件**（含看起来无用的）。
- 要**新增依赖**、改动依赖大版本，或升级 Go 工具链。
- 与 `docs/DECISIONS.md` 的任一 ADR、或 DESIGN 关键决策（尤其 D2/D5/D8/D11/D12、§12 边缘与降级语义、§17 阶段边界）**相冲突**。
- 需要真实语料/字体/图片素材的许可证判断（DESIGN §18-R3）。
- 发现需要放宽任何安全红线。
- 要执行任何影响远端的操作（push、删分支、删标签）。

其余阶段内工作：**自主推进，不必逐步征求批准**，包括补测试、修 bug、调整内部函数签名、写文档。

## 不要做的事
- 不要编造库、标准库或第三方平台（如 Cloudflare 配额）的 API/限制。不确定就读 `$(go env GOROOT)/src/<pkg>`、module cache 里的真实签名、跑最小验证程序，或查当日官方文档并**注明日期**（ADR-001/R10 就是这条教训）。
- 不要为"将来可能需要"写抽象层、feature flag、兼容垫片。
- 不要写注释解释代码在做什么；只写非显而易见的**为什么**（安全约束、事务与并发边界、外部平台配额这类）。
- 不要跳过 hook、不要 `--no-verify`、不要 force push。
- 不要在未运行 `go test -race -count=1 ./...` 的情况下声称测试通过；UI/widget（阶段 4）无法浏览器实测时**必须明说"人工验证项未完成"**。
- 不要把未实测的数字写成事实；遵守 `[目标]` / `[估算]` / `[实测]` 标注约定（ADR-006）。
- 不要把**未纳入支持范围**写成"已通过"：可选项（A 路径容器内编译、amd64、UID 65534、公网 TLS）与超范围项
  （人工可读性、抗 OCR/抗 AI）必须保持 NOT_RUN/BLOCKED/OUT_OF_SCOPE 的原样；缩小正式支持范围是一个**决定**
  （ADR-017），它在门禁里的表达是"不决定退出码"，不是"计入 PASS"。
- 不要在"提交结果不确定"时删掉唯一副本的凭据文件。判断依据是数据库里到底有没有采用
  （只读核查），不是 `error` 是否为 nil；也不要把收尾的 `Close()` 失败说成事务回滚或"再决定是否重来"。
- 不要把 `unhealthy` 读成"会被重启"：plain Docker/Compose 里健康检查失败不重启容器，重启只跟着进程退出走。
  要自动处置就用编排系统自己的语义，并写清由谁负责；不要引入 autoheal 或用探针无条件 kill。
- 不要把"本项目只支持单实例"写成"SQLite 不支持多进程事务/并发"。前者是我们的运维与实现边界（运行锁 +
  单一权威），后者是对数据库的错误结论（一次性保证来自 ADR-004 的原子条件更新，与进程数无关）。
- 不要在开发机上跑预检然后把结果当成 VPS 的事实；也不要把"Docker 可达/端口空闲"当成部署授权。
- 不要把**空输入**当成"检查通过"。对账类判据（变量名双向对账、必需测试存在性、清单字段完整性）在"什么都没取到"
  时必须 FAIL——`grep` 因路径写错而返回空、`| head`/`| tail` 掩盖上游退出码、断言找不到目标字符串，
  这三种都会让失败方向**反过来**（看起来像通过，或看起来像被测系统坏了）。
- 不要把"只有 checksum"说成"能证明备份来自我们"，也不要把 `flock` 说成"能挡住同等权限的本地恶意进程"；
  机制提供了什么、没提供什么，按 `docs/BACKUP-RESTORE.md` §2 的四维表与 ADR-015 的边界陈述。
- 不要把测试工装里的高限流/演示凭据/已知答案数据写进部署配置；测量实例的配置只在演练脚本里显式给出。
- 不要用"PASS：某项未测"这类混合表达。工程项只有 **PASS/FAIL**；外部条件不足是 **BLOCKED**；本轮没做是 **NOT_RUN**。
  测"阻塞检测逻辑"通过 ≠ 效果评测通过，两者必须在报告与脚本里分列。
- 不要假定包装层原样透传退出码：实测 `go run` 把任何非 0 折叠成 **1**（真实码只留在 stderr 的 `exit status N`），
  `make` 把任何配方失败折叠成 **2**。需要机器可读的退出码时**先 build 再直接跑二进制/跑脚本**
  （见 `docs/scripts/ocr-baseline.sh`），并且 shell 里不得用 `cmd | head`/`| tail` 掩盖上游失败。
- 不要用截图代替交互测试。本机可用的零安装路径是：Firefox 自带 WebDriver BiDi 端点
  （`--remote-debugging-port`，ws://127.0.0.1:PORT/session，先 `session.new` 再用同一条连接）
  + Node 内置 `WebSocket` + `node --test`（见 `docs/scripts/browser/`）。装了驱动就用真交互，没装就标 BLOCKED，
  **不得**声称"已在浏览器完成验证"。
- 不要让验收脚本连到**遗留进程**：使用固定端口前必须检查端口空闲（`stage4a.sh` 开头就 fail）。
  端口被上一轮进程占着时，测试会"因为错误的原因通过"，比直接失败更危险。
- 不要在生产的 widget/脚本里留"开发模式跳过验证"的分支，也不要把 worker 源码的第二份拷贝
  改成与内嵌那份不同步的内容（两份拷贝由 `widget_test.go` 与 Node 测试逐字节比对）。
- 参考 `tiagozip/cap`（Apache-2.0）的协议与 `siteverify` 语义：**读思路，自己实现，禁止整段拷贝**。AGPL 项目（mCaptcha）不得作为代码基座。
