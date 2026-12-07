# 通用离线 OCR 评估执行方案

当前状态：**已实测**。初始目标 Linux 无 Tesseract，引擎检查返回 BLOCKED/3；用户随后明确授权隔离镜像安装与评估，才构建并执行。
初始缺工具不等于0%通过率或机器识别失败。最终数据见 `ocr-summary.json` 与独立机器结果页；fixed-template-v2是另一范围有限的基线。

需要增加的开发期工具（不进入 EpoCHA 生产依赖）：

| 项目 | 内容 |
|---|---|
| 运行环境 | 指定 Debian 13 Linux amd64 主机，现有 Docker、Node 22.23.3；无需修改宿主系统包 |
| 基础镜像 | 官方 Ubuntu 24.04，沿用仓库 OCR 工装已固定的 digest `sha256:68ee22004a9109b44973313b02ff7b1de250f1de0f5ecb628d73f579aaff33ac` |
| 软件包 | 官方 apt 的 `tesseract-ocr`、`tesseract-ocr-eng` 及包管理器解析的 Leptonica 等传递库；不需要 fontconfig、Python、pip、OpenCV 或 GPU |
| 模型 | apt 英文 `eng.traineddata`，发行版标准模型；实际包版本、工具版本和模型 SHA-256 在构建时记录，不猜版本号 |
| 网络 | 只有构建镜像时访问官方基础镜像与 apt 仓库；识别阶段 `--network none`，无在线 OCR/LLM |
| 资源预算 | `[预算，未实测]` 1 CPU、512MiB 内存上限、64 PID、32MiB 临时盘；镜像/构建缓存预留 1GiB，结果预留 100MiB |
| 执行量 | 864 张公开图 × PSM 7 / 13 = 1,728 次调用；每次 15 秒上限，总时间不能在未运行前宣称实测 |
| 安全边界 | 只读挂载公开 PNG；不挂载 ground truth、种子、verifier 或数据库；单独可写结果目录；禁提权能力和联网 |

新工具镜像需要安装软件包。仓库 AGENTS.md 要求先获用户授权；本轮得到授权后安装在隔离开发镜像，未修改宿主系统包或EpoCHA生产依赖。

最终实测：Tesseract5.3.4 / Leptonica1.82.0 / eng包1:4.1.0-2；1,728调用用时110秒，峰值33.8MiB，CPU总计约108.7秒。
镜像246,443,037B，ID `sha256:0556647b8dfe936d9674ad1823099bf4945d73f5b08020dd4489ee12d82abef0`。
模型SHA-256 `7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2`。未来重建apt包可能变化，必须重新记录工具/模型指纹，不能假定同版本结果。

授权后，在实验分支、指定 Linux 主机执行：

```sh
docker build -t epocha-visual-ocr:r028 experiments/visual-language/ocr
bash experiments/visual-language/ocr/run.sh /data/home/epocha-visual-language-20261207/evidence/holdout/dataset /data/home/epocha-visual-language-20261207/evidence/tesseract-r028
```

`run.sh` 不自动构建或拉镜像，缺条件退出 3；容器运行完才由独立 Node 评分器读取私有真值。
首轮固定原图、OEM 1、英文完整大小写数字白名单、PSM 7 和 PSM 13。两个配置分别报告；畸形输出、超时与工具错误保留在全部样本分母。
不得把两配置中“任意一个猜对”混写成单次攻击率。其他预处理、字形裁剪、模型适配、多帧与多模态仍需独立设计 dev/holdout 后测量。

后续若追求更强通用识别，应另立神经 OCR 的模型、权重来源和资源审批，不能把本次模板低命中等同于抵御这些模型。
