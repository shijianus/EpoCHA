# R030 · Adaptive Visual Challenge

2026-12-07。实验产品交付，渲染器 `r030.2`。基线 `dafa203dc08d583cdfe9a87c6bc7c72e8bbf6134`，
分支 `codex/r030-adaptive-visual`。完整版本身份补充在 R030-SOURCE-RECEIPT.md。

## 实际入口

- [完整题库首页](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [简单确认](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/play)
- [变速长按](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/play/hold)
- [冷蓝流形实时新题与五档设置](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?render_mode=adaptive&level=standard)
- [曲面正负空间实时新题与五档设置](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?render_mode=adaptive-negative&level=standard)
- [同站 R027 动态基准](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?render_mode=r027&level=standard)
- [同站 R029 负空间基准](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/play/text-recognition?render_mode=negative&level=standard)
- [保留的 R027 8508](https://8508-agrddwzirdph7xgmckzvdett74.instabox.tech/) · [R028 8509](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/) · [R029 8510](https://8510-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [历史素材](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/materials) · [品牌](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/brand)
- [新候选24张/组、统一尺寸与机器评估](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/research)
- [独立匿名盲测](https://8511-agrddwzirdph7xgmckzvdett74.instabox.tech/research/blind)

这些链接依赖指定 Linux 实例持续运行，不代表永久托管或开机自启验收。三个公开题型、原 SDK/API、
原七种视觉模式与历史实验文件全部保留。没有将研究首页替换为产品首页。

## 独立审计结论

| 发现 | 核查与处理 |
|---|---|
| 远端基线 | R029 HEAD 确为 dafa203，后两提交只补收据/清单；8510 原产物为 R029 收据中的69d1a3ec… |
| foundation 远端 | 已为7bc9c3d；修正 CONTINUITY 中仍落后0aba9d6的过时描述 |
| 本地状态 | 外层旧工程36e5276有大量未提交改动；保留。restart为R027，R029工作区干净；新建独立R030 worktree |
| 六候选共用布局 | 真实源码确为两种字体、.86–.92缩放、40px中心距、约±1px中心与±1.5px基线；旧模式不改写 |
| 档位粗化 | deconstructed 的level/2、contour的level/3、texture的level/2确实使部分视觉参数相邻档相同；不宣称旧五档已标定 |
| R029一致性 | 360组只是移植一致性；本轮仍通过历史像素对账，但不将它写成视觉改善证据 |
| 历史手机截图透字 | 实际看过negative/contour/r027截图；旧工装只等canvas ready。新工装等待modal打开、淡入结束及布局稳定，终态无透字；过渡和终态分存 |
| 真实125%缩放 | 原脚本在导航前设置page scale，导航后重置，未实际覆盖缩放。独立红测观察modal超出288px可见宽；仅二维扰字使用visualViewport适配，实测scale1.25且边界完整 |
| 观测缺口 | 原DTO模式没有持久版本身份；新增challenge_renders与固定维度进程聚合计数 |
| 策略竞争 | 红测复现生成期间撤销站点模式后仍能签发；在签发事务内重新核对站点、Origin、类型、档位与模式 |

## 实际实现

两个新候选在 `adaptive_visual.go`，使用已有批准字体，按实际墨迹宽度、变换包络、独立字距和弧形基线布局。
自然大小写高度、上下伸部及0/O/o、I/l/1等区别结构保留，没有缩小62字符集、改变六位或放弃精确大小写。
画面采用冷蓝纸面、深蓝骨架及克制曲纹；负空间用整体曲面图底反转，不堆叠分段/纹理滤镜。
没有新增字体、依赖、模型、系统安装或付费/外部AI调用。

`adaptive` 是真正12帧PNG图集，五档逐帧哈希各有12个不同画面；可暂停、恢复、系统减少动态时停帧。
`adaptive-negative` 明确静态。单帧264×96、图集1056×288和64KiB协议上限不变。
每题最多4次同模式布局尝试，失败拒绝，不切到历史渲染器或降低质量阈值。
首轮1,000题有1个hell生成失败，保留其FAIL记录；r030.2在排版前预留完整变换包络后重新测量。

五档API ID不变。倾斜、弯曲、基线、字距与动幅均用明确浮点配置，逐档实测画面不同。
这证明配置生效，不能证明真人难度或机器成本单调。试玩设置留在弹窗外，弹窗保留输入、刷新、加载/错误/过期及核验状态。

## 质量与运行边界

逐帧守卫检查留白、阅读次序、最小间隙、核心支撑、关键区域、最终量化像素对比度及220px宽显示采样。
易混淆字串的统一尺寸审查表在研究页。它们是离线审查材料，不能替代真人大小写辨识、低视力或读屏验证。

新附表与挑战同事务写入模式、版本、视觉配置、尝试数、耗时和PNG字节数；不存答案、种子或几何。
旧库增表后原挑战可继续核验，旧行不虚构版本。回滚切旧二进制并保留附表，不删表、不回退数据库快照。
运行日志每分钟只输出模式/档位聚合统计、生成/兑换/替换/过期、拒绝原因、耗时、字节、heap和goroutine；没有站点或个人标识。
进程指标重启清零；旧渲染器尝试数1只是已知下界，新候选记录真实次数。过期统计在清理提交后计数。

全局最多2个渲染槽、每站点1个并发生成，站点预算burst80、每秒补2，最多32个预算项；
每站点未消费有效挑战最多128，全局挑战/响应各4096条。生成后取消/超时拒绝，策略复核失败不消费旧挑战。
实验模式仍需两层显式白名单，生产默认关闭；此次独立试玩站点明确启用。PoW、HMAC、站点/Origin、精确大小写、一次性消费与凭证核验继续回归。

## r030.2 实测

指定 Debian13 / Linux6.18.60-instabox / amd64 / UID:GID1000:1000，Go1.27.3、Node22.23.3、Chromium154；
锁定vendor离线使用。普通生产二进制CGO_ENABLED=0，race仅使用工具链要求的CGO_ENABLED=1。
这次amd64公测不扩大正式arm64支持范围；4vCPU主机上的GOMAXPROCS=1测量不是1GB稳态生产容量认证。

| 检查 | 结果与原始记录 |
|---|---|
| 全量Go单测/race/vet、格式、JS/Shell、Linux守卫、静态构建 | PASS，`r030-evidence/full-delivery/commands.tsv`，每项真实退出0；早前完整检查也保留 |
| R028/R029历史像素/几何/守卫对账 | PASS，360组；原实验文件没有改写 |
| 原三题与跨来源SDK | PASS，真实Linux浏览器及原SDK回归，含伪消息、reset/destroy、业务核验与重放拒绝 |
| 全字符五档与极限包络 | PASS，62字符×2候选×5档，另有固定seed=18曾失败的回归及损坏负向测试 |
| 新候选稳定性 | PASS，1,000/1,000，重试0、失败0；`r030-evidence/stability-v2.json` |
| PNG资源 | 本批动态最大21,694B，静态最大2,365B；低于65,536B |
| 生成耗时 | GOMAXPROCS=1本批p95：动态16.682–17.505ms，静态1.741–1.879ms；不是稳态SLA |
| 真实动画 | PASS，五档各12个不同画面，暂停/恢复及减少动态实测 |
| API资源及策略 | PASS，45组公网真实签发、来源/未知模式拒绝、研究私有路径404 |
| 迁移与策略竞争 | PASS，旧行兼容、版本身份、取消、预算与生成期间撤销的负向测试 |
| 退出包装层 | 非法flag直接二进制2、go run为1、make为2；`r030-evidence/exit-layers.tsv` |
| 真人可读性、95%/8秒目标、低视力、读屏、真机 | NOT_RUN；0名参与者、0条真人结果 |
| 现代神经OCR/多模态模型 | BLOCKED；本轮无获准的该类工具/模型 |

公网Linux Chromium最终结果：**PASS**，45组模式/档位与6组显示场景，三题、连续换题、错答、
暂停/恢复、减少动态、键盘取消与焦点恢复、真实新题正确作答→兑换→业务核验、研究页与匿名盲测入口均完成。
真实125%缩放独立红/绿测保存；终态opacity全部为1，33条终态稳定采样，另存过渡轨迹。
所有最终图已实际查看，未见弹窗内背景透字或控件裁切。公开表格最初缺tbody的实现/工装差异已修正并重跑。
公网答题为agent读取可见题图，仅计功能验收，**不计真人样本**。
结果在 `r030-evidence/browser-delivery/result.json`，最终截图在同目录；运行身份见源码收据。
用户主观视觉需求验收仍待用户亲自评价。

## 独立机器评估

开发集每模式/档4题，留出集每模式/档12题，四种模式各60题，加24题清晰对照，共264题。
原图PNG、严格大小写、PSM7/13预先固定；既有隔离Tesseract镜像不联网、只读挂公开PNG、1CPU/512MiB。
私有真值不进容器。两动态模式的全部12帧均识别：共3,168次OCR调用；另有独立固定模板识别。
多帧策略为有效整串多数投票，同票取最早帧，不用答案挑选预测。独立开发/留出集和初轮r030.1都保留在Linux根。

| 链路 | 固定模板首帧 | Tesseract PSM7 首帧 / 全帧投票 | PSM13 首帧 / 全帧投票 |
|---|---:|---:|---:|
| R027本轮重生成 | 8/60 | 2/60 / 10/60 | 2/60 / 6/60 |
| R029负空间本轮重生成 | 1/60 | 0/60 / 0/60 | 0/60 / 0/60 |
| R030冷蓝动态 | 53/60 | 36/60 / 39/60 | 18/60 / 19/60 |
| R030曲面正负空间 | 0/60 | 0/60 / 0/60 | 0/60 / 0/60 |
| 清晰字体对照 | 24/24 | 17/24 | 12/24 |

动态候选没有抗识别收益：模板命中88.3%，PSM7全帧投票65%。本轮不继续用噪声破坏可读性来追逐低分。
负空间0/60仍不能推断通用安全性：Wilson95%上界约6%，工具/预处理有限；Tesseract清晰对照仅70.8%/50%，本身有盲点。
负空间相对R029的机器收益未证实；保留它供用户比较构图及后续真人研究。
逐档结果、整串置信区间、字符编辑错误率、大小写错误、工具失败、畸形输出、耗时与工具指纹在公开ocr-summary.json。
全部工具失败和畸形输出留在分母，不能将旧R028结果冒充本轮。

现代模型需要先确定独立离线识别器/运行时、固定权重与许可/哈希、下载来源和大小，并获得安装/下载授权；
执行前还需固定CPU或GPU、RAM/显存、磁盘及每题时限，记录清晰对照能力。外部服务还需明确数据发送范围与费用授权。
本轮未下载、安装或调用，不能给未选定模型编造资源数字。

新匿名盲测入口每会话20题，隐藏模式/档位，随机顺序，只读静帧、首答或跳过，本地内存计时后由参与者导出。
映射与真值只在private；自动化只检查入口与图片加载，不导出或计入真人记录。动态真人测试需另行组织。
非视觉等价通道仍需独立任务、服务端等价核验、辅助技术与真实参与者验证，当前无伪装入口。

## 修改与保留

新增渲染/观测/研究服务及测试；修改engine签发事务与非敏感版本DTO、visual_modes接入、试玩设置和截图工装。
`questions.go`只为generated添加内部渲染报告。共用hold.js/hold-host.css为文字题加独立可见视口适配，长按不使用该分支。
第一题冻结九文件、hold.go/hold题面、旧字形/七模式实现、
原实验目录、go.mod/go.sum、历史素材与旧服务均保留。Git差异无历史文件删除。
外层旧工作区和全部既有worktree未重置、覆盖或删除。没有完成标签或production_ready提升。

原始失败：早期字形对比/宽W边界、截图等待新导航/弹窗的时序、减少动态测试状态未重置、首批hell包络失败、
研究表格tbody以及字节统计base64尾部填充修正均留日志。最终检查只计完整成功轮次。
完整公网回归通过后，补拍原题的两次长按复跑超时，原因未确证；诊断重跑成功且等待勾选动画终态。
这些失败没有被删除，不能将一次PASS声称为公网网络条件下永不失败。
