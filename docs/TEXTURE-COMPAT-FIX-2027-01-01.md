# Texture R042.2 · 空白出题修复

用户报告的 [8547 地狱档 Texture](https://8547-agrbyynqio6qojnhjiwwmbvrce.instabox.tech/play/text-recognition?level=hell&render_mode=texture) 已原位更新。Linux 公网浏览器在 WebGL 正常、禁用、着色器失败、纹理上传失败四种条件下均能出题、播放和换题。**这是绘图兼容性修复；原有视觉统计 FAIL 保留，真人及广义抗 AI/OCR 仍 NOT_RUN。**

## 原因与修复

旧播放器只支持 WebGL。指定 Linux Chromium 使用 `--disable-webgl` 访问用户提供的公开 HTTPS 链接，出题接口返回 200，页面却显示「加载失败，请换一题重试」，输入框禁用，和用户截图的状态一致。本轮没有读取用户浏览器的诊断信息，因此不声称已确认其具体 GPU 驱动或浏览器设置。

先在 `docs/DECISIONS.md` 记录 R042.2，再提交红测 `0e637bf`。Linux 上旧播放器的新增单测及公开页面回归均退出 1。实现 `806116a` 在 WebGL 不可用或初始化失败时，用全新画布的 Canvas 2D 以最近邻播放同一服务器合成图集。更换画布是因为已经创建 WebGL 上下文的 canvas 不能切换为 2D。

仍使用原 60 帧、30FPS、264×96 题面、色票及帧序列。暂停、后台、失效及销毁继续清空。初始化时检测 WebGL 上传错误；两种绘图方式均不可用时提供具体提示。`letters-frame.js` 跟随播放器返回的实际画布，后续换题与清理使用正确引用。

没有修改 Go 服务端、题目生成、答案校验、PoW、TTL、授权、数据库结构、视觉参数或依赖。图集中的公开像素本来就可提取；绘图后端不构成保密边界。

## 本轮身份

| 项目 | 实际值 |
|---|---|
| 源码分支 | `codex/texture-flow-r042`，本地提交推送后由 Linux GitHub fetch/checkout |
| 最终测试与运行源码 | `9b2036c4aa92d9d2f07eafdb5ce173e24890843f`，`vcs.modified=false` |
| 源码快照 SHA-256 | `4ee9a20469e3b643d3733011deb750c828a0b434fef9b05eb8d5c259223b91ae`，`git archive --format=tar HEAD` |
| 最终二进制 SHA-256 | `6a8e063c1c769cf5868e7cc21a59720e40be058a465300a798a0587e7930b4e0`；对 `/proc/2007928/exe` 再核对 |
| 主机 | 指定 Instabox SSH 入口；`instabox-epocha`，Debian 13.7 / Linux 6.18.60-instabox / x86_64，UID:GID 1000:1000 |
| 工具链 | Go 1.27.3、Node v22.23.3、Chromium 154.0.8037.57、Git 2.47.3、GCC 14.2.0 |
| 构建属性 | `GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly`，`CGO_ENABLED=0`，Linux/amd64 |
| 本轮独立根 `$r` | `/data/home/epocha-r042-compat.wOh4WtOC` |
| 运行产物与 PID | `$r/release/epocha-foundation`，`2007928` |
| 监听 | `127.0.0.1:8547`，继续使用原 Instabox HTTPS 代理 |
| 配置和数据库 | 原 `/data/home/epocha-r042-public.CYrbw7Fb/runtime/config.json` 及 `runtime/data/api.db`，未复制数据库、未重置状态 |
| 历史素材 | 原只读研究目录 `/data/home/epocha-r032-restored-20261211/runtime/research` |

只终止了经 `/proc/2006235/exe` 与原路径核对的旧 8547 进程；旧二进制、配置、数据库及其它公测实例保留。后续本收据及证据提交不重建已测试候选。

实际启动命令（`$old=/data/home/epocha-r042-public.CYrbw7Fb`）：

```sh
GOMAXPROCS=1 nohup "$r/release/epocha-foundation" \
  -listen 127.0.0.1:8547 \
  -config "$old/runtime/config.json" \
  -db "$old/runtime/data/api.db" \
  -research-dir /data/home/epocha-r032-restored-20261211/runtime/research \
  > "$r/server.log" 2>&1 < /dev/null &
```

## 执行记录

下列命令均在指定 Linux 执行，运行资料和缓存位于仓库外。Windows 仅用于编辑、Git 与 SSH/传输。

| 实际命令或操作 | 结果 | 退出码 |
|---|---|---:|
| 红测源码：`node --test texture-playback.test.mjs` | 新增兼容性断言失败，证明旧路径缺失 | 1 |
| 红测：`TMPDIR="$r/tmp" node docs/texture-compat-browser.mjs "$base" "$r/evidence/red-public" disabled` | HTTP 200，页面加载失败，未 ready | 1 |
| `test -z "$(gofmt -l -- *.go)"` | PASS | 0 |
| 对 `web/*.js` 逐个 `node --check` | PASS | 0 |
| `node --test linux-policy.test.mjs r032-ui-contract.test.mjs texture-playback.test.mjs docs/r032-score.test.mjs docs/r030-score.test.mjs experiments/visual-language/ocr/score.test.mjs` | 25 PASS，无跳过 | 0 |
| `CGO_ENABLED=0 go vet ./...` | PASS | 0 |
| `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$r/release/epocha-foundation" .` | PASS | 0 |
| `CGO_ENABLED=0 go test -count=1 -v -timeout=30m ./...` | 唯一顶层失败仍是 `TestR041TextureGates`；真实 WebGL 五档像素检查与浏览器集成通过 | 1 |
| `CGO_ENABLED=1 go test -race -count=1 -v -timeout=30m ./...` | 同一统计门禁失败；无数据竞争报告、无跳过 | 1 |
| 原位更新、公开 `/healthz`、两个公开 JS 与源码 `cmp` | PASS | 0 |
| `TMPDIR="$r/tmp" node docs/texture-compat-browser.mjs "$base" "$r/evidence/public" MODE`，MODE 分别为 `enabled/disabled/shader-failure/upload-failure` | 四次 PASS；每次初始与换题接口均 200，无 JS 异常 | 各 0 |

四种公开浏览器场景均逐字节比较全部 60 帧的实际绘图像素与公开 PNG 图集，验证有动画变化、暂停透明、恢复播放、减少动态偏好隐藏和再次换题。兼容分支均使用 2D，正常分支使用 WebGL。没有读取私有答案或用正确作答宣称真人验收。

首个构建尝试沿用 `/var/tmp` 缓存时因磁盘已满退出 1；之后改用已有 `/dev/shm` 临时构建缓存成功。未删除旧资料，未下载依赖或升级工具；最终构建及完整检查使用同一显式 Go 1.27.3。中间 `806116a` 候选只用于构建验证，实际运行的是表列 `9b2036c` 产物。

普通与竞态的唯一顶层失败均为 `TestR041TextureGates`，未筛除或降低原门禁；不是全量通过。四场景公开播放兼容性检查及其余工程检查通过。末次公开健康复查为 `2027-01-01T18:01:08Z`，运行哈希仍与表列一致。保存完整检查状态后，SSH 控制连接被远端关闭，外层 SSH 会话退出 1；另开连接读取已落盘的 `race=1`、日志尾部、干净工作树及运行哈希，核实检查确已完成，不把该连接退出码写成测试通过。

证据文件在 [r042-compat-evidence](r042-compat-evidence/)：包括原始红绿日志、25 项 Node 测试、普通/竞态完整日志、真实命令/退出码、主机/构建身份、四种公开浏览器报告与截图及逐文件 SHA-256。仅保存公开响应的 JS、汇总信息及测试日志，不含配置、凭据、数据库、挑战 token 或私有答案。

Linux 原始包 `$r/evidence.tar.gz`，外层本地备份 `bin/r042-compat/evidence.tar.gz`，SHA-256 为 `9b752b4ae8336ed3a8059708c64e4ddd324f94912b2768f6eccfad729647f422`。不打完成标签，不扩大正式支持范围。
