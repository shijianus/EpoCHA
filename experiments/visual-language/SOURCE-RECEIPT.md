# R028 冻结交付收据

日期：2026-12-07。实验分支 `codex/visual-language-exploration`；实验交付提交 `8b54e42`，R027基线 `7bc9c3d`。

在指定Linux主机逐条验证Git提交中的 **3,145个文件Blob**，失败0；冻结源码中的全部生产Go、web及实验执行源码
与实际构建/执行目录逐字节相同。文档不参与二进制构建，证据文件在独立归档中保存，私有真值不进入Git或归档。

| 身份 | SHA-256 |
|---|---|
| 8b54e42源码快照（不含新实验evidence目录，证据另存） | `3a57c837bc0b8c9ab84dc371ba3ddd93004b1b9fb0ca2b235f12b9594b7c293b` |
| Linux交付证据归档 | `f95e6e963dd06169df8f1206c08245566ddf9049ff69aa4bc9e43ab160d31bd6` |
| R027生产二进制重建（与原公测二进制字节相同） | `a5c114014b6eb18c805dc14b41bc815cdaa33cf056b83623600b441fb8188909` |
| 当前实验样本服务器 | `ed08e3e9f9c13ef02d922eae7fba725f8306e72aa8e9fed497d6022b3fae058b` |
| 已测模板识别器v2 | `6203f634a0f83b193e0a3de264b6c703851850aa65f6f70e0b7f1993f90be836` |
| 加入Linux入口守卫的最终识别器 | `b3873dc611795a4343571a07575f0efb1ca3d78fad9a51bad0124793d8b865b6` |

最终识别器重新读取全部864图，其预测/分值与已测v2逐条一致，0差异。原统计保留原测量时间，不用重跑时间覆盖它。
OCR镜像ID `sha256:0556647b8dfe936d9674ad1823099bf4945d73f5b08020dd4489ee12d82abef0`；大小246,443,037B。
英文模型SHA-256 `7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2`。

Linux证据根 `/data/home/epocha-visual-language-20261207/`，源码快照 `runtime-source.tar.gz`，证据归档 `delivery-review.tar.gz`；
源码展开到 `frozen-source/`，逐文件审计结果 `evidence/git-blob-audit.json`。私有答案/初始种子、盲测映射和OCR预测原文保留在
`evidence/holdout/dataset/private/` 或独立私有评测目录，未公开。

执行环境：Debian13 / Linux6.18.60-instabox / amd64 / UID:GID1000:1000，Go1.27.3、Node22.23.3、Chromium154.0.8037.57。
Go用GOTOOLCHAIN=local、GOPROXY=off，交付二进制CGO_ENABLED=0；race使用Linux竞态工具链。
OCR镜像内Ubuntu24.04.5、Tesseract5.3.4、Leptonica1.82.0、eng模型包1:4.1.0-2。

实际命令及退出码见 [commands.tsv](evidence/commands.tsv)。工程与页面检查退出0；初始缺OCR镜像的脚本退出3、
早期CRLF传输失败和浏览器收尾失败分别保留，未删除或计为通过。最终公网浏览器检查在 `evidence/browser-verified/`，退出0。
本收据后续提交只补充交付身份，不改变实验渲染器、机器模型、样本、工具或运行服务。

真人可读性NOT_RUN；真机/辅助技术/其他浏览器/多模态NOT_RUN。没有安全准入或生产可用性通过结论，未选择最终方案、未打完成标签。
