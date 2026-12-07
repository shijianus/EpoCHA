# R030 源码、运行产物与Linux证据收据

2026-12-07。分支 `codex/r030-adaptive-visual`，基线 `dafa203dc08d583cdfe9a87c6bc7c72e8bbf6134`。
渲染器 `r030.2`；完整交付见 [R030-DELIVERY](R030-DELIVERY.md)，接续见 [CONTINUITY](CONTINUITY.md)。

| 对象 | SHA-256 |
|---|---|
| Git树导出的运行源码快照 runtime-source-lf.tar.gz | `01c83fcd69c60a4510edd58f939f13f35808f127d8f12e7d3171bd7bbc9161ee` |
| 8511实际运行二进制 epocha-r030-viewport | `6121582a017718d1e958d7ee1490356d47d452a4d396ece45d7bdb53cdfe3171` |
| 独立新目录Linux重建 source-rebuild-lf | `6121582a017718d1e958d7ee1490356d47d452a4d396ece45d7bdb53cdfe3171` |
| 无凭据交付证据初始归档 delivery-review-final.tar.gz | `efe221792498f5ef2f1078c9939557f9693a5ef1050e6845c04cf202a8b3e101` |

源码快照从包含本轮全部运行Go/web源码的Git树导出，使用 `git -c core.autocrlf=false archive`。
首次遗漏该开关导出了CRLF，造成嵌入资源和产物哈希不同；失败收据完整保留，不拿规范化后相等代替逐字节相等。
最终70个运行源码/资源文件与Linux实际构建目录全部原字节一致。vendor仅复制已校验的锁定目标目录，不下载依赖。

真实Linux重建命令：

```sh
GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=vendor CGO_ENABLED=0 \
  go build -trimpath -ldflags='-s -w' -o ../release/source-rebuild-lf .
cmp ../release/source-rebuild-lf ../release/epocha-r030-viewport
```

两条退出均0，见 [source-rebuild-lf.tsv](r030-evidence/source-rebuild-lf.tsv)、
[source-and-binary-lf.sha256](r030-evidence/source-and-binary-lf.sha256) 和
[逐文件原字节对账](r030-evidence/runtime-source-byte-audit.json)。快照路径为Linux根
`/data/home/epocha-r030-20261207/runtime-source-lf.tar.gz`。后续只补文档和检查工装，不改变运行Go/web字节。

运行根 `/data/home/epocha-r030-20261207`；配置、DB、pid位于私密runtime，日志独立，端口8511。
没有复用旧凭据或数据库。服务以GOMAXPROCS=1运行，二进制CGO_ENABLED=0。
Linux/工具链/实际退出码见 [host](r030-evidence/full-delivery/host.txt)、
[toolchain](r030-evidence/full-delivery/toolchain.txt)、[commands.tsv](r030-evidence/full-delivery/commands.tsv)。
全量race实际结果见 [race.txt](r030-evidence/full-delivery/race.txt)。

[公网浏览器结果](r030-evidence/browser-delivery/result.json) 含45组真实模式/档位、6种显示环境及33次稳定终态采样，
实际新题从可见题图输入后成功兑换与业务核验；该agent操作不计真人研究。研究与盲测入口均在同一Linux浏览器检查。
真实125%缩放红/绿证据在zoom-red/zoom-green。补拍原题时两次长按超时保留，后续诊断重跑成功；不删除失败。
旧8508/8509/8510二进制指纹继续对账一致，见 [historical-binaries.sha256](r030-evidence/historical-binaries.sha256)。

24张/候选与统一尺寸易混淆审查图在 `r030-evidence/samples`，实际生成统计与新链路机器结果在
`r030-evidence/evaluation`；私有真值、种子、预测全文和凭据均留在Linux私密目录，未入Git或HTTP。
公开研究文件按实际master/派生凭据/digest值扫描2079份文件，零命中；不输出被扫描的值。

checksum用于识别文件，不是签名、保密或生产安全认证。真人可用性、低视力、真机、读屏与现代模型限制不因重建通过而改变。
