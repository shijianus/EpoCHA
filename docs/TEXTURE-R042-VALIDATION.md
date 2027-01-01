# Texture R042 · Linux 实测与未通过项

**结论：验收 FAIL。** 核心重构、UI/字符契约、短 TTL 和自动攻击门禁已实现。L5 在本批固定样本通过；L1 出现回退，L3/L4 仍失败，不能交付为“单帧零泄漏”或“零回退已通过”。真人 1:1 屏幕 3–8 秒读出六位、舒适度及广义抗 AI/OCR 未测。候选保存在独立分支，不替换旧公测或 R043 冻结副本，不打完成标签。

## 实测源码、工具链与真实退出码

以下为指定 Linux 于 2027-01-01 15:42–15:56 UTC 对源码 `69b0b99db2cec4febcee4193162797aaab6b49d6` 的原始记录。本收据补齐并提交这些已有记录，不把后续部署检查写成重新运行了全量测试。独立公开部署另见 [R042 公测交付](DEPLOYMENT-R042-2027-01-01.md)。

| 项目 | 实际值 |
|---|---|
| 主机 | `instabox-epocha`，Debian 13.7 / Linux 6.18.60-instabox / x86_64，UID:GID 1000:1000 |
| 工具链 | Go 1.27.3、Node v22.23.3、Chromium 154.0.8037.57、Git 2.47.3、GCC 14.2.0 |
| 干净源码快照 SHA-256 | `0071a5cd61c3b45caff1aa8ffbed176f5009cd04f982c7e77a9c6ccff8244c8c`，`git archive --format=tar HEAD` |
| Linux 运行产物 SHA-256 | `05c9547a91471adbda792a6d999efc0c6723c45e75cec83cd7644f765190b51c` |
| 构建边界 | 12,406,944 B；`CGO_ENABLED=0`、`GOOS=linux`、`GOARCH=amd64`、`vcs.modified=false` |
| 原始记录目录 | `/dev/shm/epocha-r042.g3774y4X/final`，源码由 GitHub fetch/checkout 获取 |

环境固定 `GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly`；临时文件与缓存位于仓库外。完整命令见 [commands.txt](r042-evidence/commands.txt)，退出码见 [exit-codes.tsv](r042-evidence/exit-codes.tsv)。

| 命令 | 结果 | 退出码 |
|---|---|---:|
| `test -z "$(gofmt -l -- *.go)"` | PASS | 0 |
| `CGO_ENABLED=0 go vet ./...` | PASS | 0 |
| 对全部 `web/*.js` 执行 `node --check` | PASS | 0 |
| 所列六个 Node 测试文件，详见 commands.txt | 20 PASS，0 跳过 | 0 |
| `CGO_ENABLED=0 go test -count=1 -v -timeout=30m ./...`，含隔离 Linux 浏览器 | 唯一顶层失败 `TestR041TextureGates`，L1/L3/L4 FAIL | 1 |
| `CGO_ENABLED=1 go test -race -count=1 -v -timeout=30m ./...` | 同一统计门禁失败；没有数据竞争报告 | 1 |
| `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$out/epocha-candidate" .` | PASS | 0 |

没有通过筛除统计测试把全量命令改写为绿灯。原始 [unit.txt](r042-evidence/unit.txt)、[race.txt](r042-evidence/race.txt)、[node.txt](r042-evidence/node.txt)、[构建身份](r042-evidence/build-info.txt)随本次补齐。无新视觉调参，不授予阶段或生产准入。

## 子集与文件边界

当前工程是独立 Git 工作树 `restart/r040`，分支 `codex/texture-flow-r042`。本表描述该当前工程；归档工程及独立 R043 副本不被合并。

| render_mode 枚举 | 表现 | 本轮处理 |
|---|---|---|
| `r027`；前四档省略时同此 | 原版动画 | 原绘制算法保留；新题纯净字符池/大小写无关 |
| `adaptive` | 冷蓝流形动画 | 同上 |
| `negative` | 正负空间静态 | 保持静态，只统一新题字符与判分 |
| `deconstructed` | 解构字形静态 | 同上 |
| `contour` | 轮廓字形静态 | 同上 |
| `fragmented` | 分段字形静态 | 同上 |
| `gestalt` | 视觉补全静态 | 同上 |
| `adaptive-negative` | 曲面正负空间静态 | 同上 |
| `relief` | 曲面留白静态 | 同上 |
| `slide` | 滑动交互 | 保留交互，只统一新题字符与判分 |
| `flashlight` | 手电交互 | 同上，保持窄屏提示紧凑 |
| `texture` | Texture · 纹理字形 · 动态实验 | 本轮核心重构 |

`level` 全部为 `classic / easy / standard / enhanced / hell`，没有 `normal/hard` 别名。前四档保留 `r027` 默认，增加显式 Texture；其余候选仍只在 hell。hell 继续按全局/站点双重授权及既有候选顺序确定默认，不恢复已经移除的 hell 原版。

修改清单按职责如下；逐文件清单见 [changed-files.txt](r042-evidence/changed-files.txt)。

| 文件 | 修改 |
|---|---|
| `texture_flow.go`、`texture_visual.go` | 服务端私有游动遮罩、非均匀双轴剪切、60 帧合成 |
| `visual_modes.go`、`engine.go`、`letters_veil.go`、`httpapi.go`、`questions.go` | 当前第三题五档选择、纯净字符/校验、TTL、快速替换检查及文案；原版当前发题在几何拒绝后有界重抽整题 |
| `web/texture-playback.js`、`web/letters-frame.js` | WebGL、暂停/后台/失效隐藏、资源释放、换题重建画布、输入事件 |
| `web/hold.js` 的第三题 SDK 分支、`web/hold-page.js` 的第三题设置分支、`web/text-recognition.html` | 选择与落地页文案；第一/二题行为回归通过 |
| `texture_*test.go`、`texture-playback.test.mjs`、相关既有契约/浏览器测试、`docs/texture-*.mjs/sh` | 原门禁保留，新增完整像素 L5、真实 WebGL、生命周期及 ASCII/TTL/重抽回归 |
| 设计、决策、本文与证据 | 记录范围、数值、失败和限制 |

冻结项包括 `texture_static.go`、非 Texture 绘制文件、`experiments/`、R041 既有证据、素材页/SVG、第一/二题核心及帧资源、依赖锁文件。对照 `1449ebba2dc89575d19ddcf3f964452afed3aeb9` 的 [Git 内容标识对账](r042-evidence/frozen-scope.txt)一致。`letters_veil.go` 中的历史绘制函数保留，只扩展当前纯净字元输入与新题采样/有界重抽；旧混合字符采样器及 62 字符字形材料继续供历史复现。非视觉等价通道占位未改。历史实验室/匿名盲测读取既有 manifest 与样本文件，本轮不改其播放器或历史结果。

## 最终参数

各档都使用相同的空间非均匀、时间调制双轴可逆剪切。每轴位移上界约 8px/输出帧，即 240px/s，两轴合速度上界约 340px/s；没有低档全局匀速背景。各层同用 2px 颗粒、136/200 灰色、公平二值占空比。旋转 ±8°、横向包络 ≤±3.15px、弹性横波 0.7px 各档一致。

| level | 流场调制周期 | 独立纵向游动/含整体包络 | 固定场景实测最大中心速度 | 噪点每帧重抽概率 | TTL |
|---|---:|---:|---:|---:|---:|
| classic | 1.00s | ±5.5 / ±6.3px | 21.180px/s | 20% | 30s |
| easy | 0.95s | ±6.0 / ±6.8px | 22.592px/s | 22% | 30s |
| standard | 0.85s | ±6.5 / ±7.3px | 24.021px/s | 24% | 28s |
| enhanced | 0.75s | ±7.0 / ±7.8px | 25.472px/s | 27% | 26s |
| hell | 0.65s | ±8.0 / ±8.8px | 28.409px/s | 30% | 25s |

重抽公平位时约一半保持原值，不能把重抽概率写成实际翻转率。字内流动使用逆向及相位正交的剪切组合；没有给出全部像素/时刻的夹角下界。横向没有采用 ±8–14px，而保留六位字序及边距；幅度和速度不是已标定的人类难度。

60 帧以 30FPS 目标播放，2 秒有限循环。姿态/形变首尾连续，不是无限非周期帧流。图集沿用 ≤64KiB PNG。前端只接收合成像素，没有新增答案、种子、遮罩或逐字坐标出口；仍可读取完整公开图集。`preserveDrawingBuffer:false` 不阻止渲染回调抓帧、API 挂钩或网络提取，不能据此宣称切断所有无损扒帧。

新题仅取 `34679ACDEFGHJKMNPQRTUVWXY`，固定六位。新 verifier 版本 4 只做 ASCII 大小写折叠，拒绝空白/全角/易混淆字符；旧版本 2/3 按原规则核验，包含旧版已签发的 8。语法空间为 `25^6`；几何有界拒绝会影响实际发题分布，不能直接用此数值宣称最大盲猜概率或抗识别能力。

Texture 的 token 和 SQLite 同时约束 25–30 秒到期，测试核对两者及签发时间差；到期不能兑换或作为替换凭证续用。前端换题至少等待 2 秒，后端按已签发挑战整秒时间拒绝当前/下一秒快速替换，拒绝发生在生成及消费前。既有站点预算保持有界，没有新增无界会话表。

## L1–L6 实测

L1–L4 使用 10 个固定合成样本：hell 六题，其余各一题，每题连续 30 帧。每帧使用相应游动遮罩，保留边缘；未降低既有阈值。完整 [metrics.json](r042-evidence/metrics.json)。

| 闸门/指标 | 最差实测 | 界限 | 结果 |
|---|---:|---:|---|
| L1 σ4 模糊后区域灰度差 | 1.894943 | <1.5 | **FAIL** |
| L2 σ4 局部标准差差 | 0.228648 | <1.5 | PASS |
| L3 FFT 成对峰占比 | 0.003985 | <0.01 | PASS |
| L3 Gabor mask / 内缘相关 | 0.093422 / 0.051574 | 各 <0.15 | PASS |
| L3 棋盘核绝对响应相关 | 0.225128 | <0.15 | **FAIL** |
| L3 有符号相位解调相关 | 0.198078 | <0.15 | **FAIL** |
| L4 前后景亮点概率差 | 5.200932 个百分点 | <3 | **FAIL** |
| L4 相邻帧变化率差 | 5.018454 个百分点 | <2 | **FAIL** |
| L4 10 / 30 帧均值区域灰度差 | 0.484554 / 0.298365 | 各 <1.5 | PASS |
| L4 最低二值熵 | 0.988804 bit | >0.98 | PASS |
| L4 2/4px 滞后相关 | 0.045483 | <0.06 | PASS |
| L5 30 差分累加 | 下表 | 固定界限 | 本批 PASS |
| L6 真人 1:1、3–8 秒读全六位/舒适度 | 无真人记录 | 需实际观察 | **NOT_RUN** |

旧 R041 的 L1 在其批次为 PASS，本轮 L1 已超界，明确作为回退登记；不能把它淡化为 L5 改善后的整体通过。统计阈值不等于轮廓识别或抗 AI/OCR 认证；原 600 帧/现代模型历史数字不自动继承。

### L5 完整复现

每档六题，31 张连续合成输出构成 30 张相邻差分；每一对均穷举 `[-8,8]²` 共 289 个平移，以完整共同裁切内像素的 MAE 选最佳向量，正反方向分别执行、累加、归一化/二值化。共同裁切为四边 8px，避免改变重叠面积取得虚假的最低分。二值图使用 XOR/popcount 精确计数以降低竞态检查成本；保留标量参考，并在带噪多方向夹具上比较完整位移与得分，未下采样或缩小搜索。

判据是区域灰度差 <1.5、pooled SNR <0.3、mask 相关 <0.15。每行取该档六题及正反攻击的最差值；三列最差值未必来自同一张图。原始逐题向量及数值见 [l5.json](r042-evidence/l5.json)。

| level | 灰度差 | SNR | mask 相关 | 结果 |
|---|---:|---:|---:|---|
| classic | 0.278690 | 0.046916 | 0.018681 | PASS |
| easy | 0.514624 | 0.086852 | 0.034344 | PASS |
| standard | 0.442227 | 0.074904 | 0.029767 | PASS |
| enhanced | 0.417584 | 0.072156 | 0.028589 | PASS |
| hell | 0.492713 | 0.083163 | 0.032716 | PASS |

另外，真实 Linux Chromium 每档采集 31 张 fragment shader 输出，155 帧逐字节等于相应服务端合成帧，再执行同一攻击。10 组正反结果全部通过，最差灰度差 **0.356112**、SNR **0.060354**、相关 **0.022877**。见 [真实画面数值](r042-evidence/l5-real.json)与 [浏览器记录](r042-evidence/webgl.json)。没有用抓到空白代替攻击失败。

已知漏洞负对照使用静止字形与匀速背景，同一管线检出灰度差 **28.894365**、SNR **3.884208**、相关 **0.853826**；清晰字符可见。

| 新 Texture 固定夹具的归一化攻击图 | 已知漏洞负对照 |
|---|---|
| ![Texture L5 归一化均值](r042-evidence/l5-hell-normalized.png) | ![匀速静止遮罩负对照](r042-evidence/l5-vulnerable-control.png) |

这是所列攻击和固定样本的结果，不是通用机器识别结论。完整公开图集、有限循环与更强的局部光流/配准仍是残余攻击面，M4 未被这些阈值替代。

### L6 自动部分及限制

真实浏览器验证了 19 个目录模式/难度组合、七种显示条件、Texture 播放/暂停透明隐藏/恢复/换题、其他静态和交互模式、正确小写答案及服务端业务核验。`input`、`paste` 事件、`compositionend` 的解锁路径均经过浏览器断言；键盘输入真实执行，系统剪贴板与真实输入法设备未单独测试。

WebGL 记录明确验证 `preserveDrawingBuffer:false`、暂停全透明与 31 个连续输出索引未丢失。30FPS 目标下，首个 31 帧窗口受 rAF 启始边界影响，实测约 29.51FPS；原始时间戳保留，不把名义帧率代替测量。人体辨读、眩晕、真机、辅助技术、其他浏览器仍 NOT_RUN，因此 L6 整体不判通过。

历史实验室和盲测继续读取原 manifest/样本，未把其旧 Texture 结果重标成 R042；外部旧实验室公开入口没有作为本轮当前渲染器的验收数据。详细设计及参数限制见 [TEXTURE-R042](TEXTURE-R042.md)。
