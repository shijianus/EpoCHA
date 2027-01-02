# R042.3 Linux 证据

最终受检源码 `fc0d827fa362293dcc4d2ea363abcfefb0611e60`。本目录仅为指定 Linux 运行后导回的原始日志/指标与其索引，不含配置、凭据、数据库或线上挑战 token；诊断场景使用源码内固定合成答案。

- `host.txt`、`source.sha256`、`build-info.txt`、`binary.sha256`：平台、工具、干净源码与产物身份。
- `commands.txt`、`exit-codes.tsv`：逐条真实命令、UTC 时间与原始退出码。
- `gate-summary.json`：由原始 JSON 汇总的 L1–L5/L7 最大值、范围与失败数量。
- `l1-l4-metrics.json`、`l5.json`、`l7.json`：各场景的原始门禁指标，阈值没有改变。
- `texture.log`、`unit.log`、`race.log`、`node.log`：专项、完整普通、完整竞态和 Node 结果。
- `unit-browser.json`：真实 Linux 浏览器主流程，包含其它模式与历史入口回归。该批竞态浏览器未完成，没有 `race-browser.json`；错误原文见 `race-browser-run.txt` 与 `race.log`，不能登记为 PASS。
- `unit-webgl.json`、`race-webgl.json`、`l5-real-unit.json`、`l5-real-race.json`：真实 fragment shader 像素核对、帧节奏与同一抓帧的 L5 指标。
- `red-go.log`、`red-node.log`、`red-identity.txt`：实现前源码 `d181ea2` 的真实红测。
- `frozen-scope.txt`：冻结文件的 Git blob 一致性。
- `SHA256SUMS`：本目录导回材料的校验清单。

门禁总体 **FAIL**，不授予阶段完成、生产批准或真人可读性通过。解释与参数见 [失败收据](../TEXTURE-COHERENCE-VALIDATION.md)。完整 PNG、原始浏览器帧与全部日志的压缩包另保存在 Linux 和外层工作区 `bin/texture-coherence/evidence.tar.gz`，不将原始大文件重复提交到源码目录。
