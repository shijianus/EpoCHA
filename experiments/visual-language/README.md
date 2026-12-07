# 二维扰字视觉语言实验 · R028

实验分支以 R027 7bc9c3d 为基线，不接入生产渲染链。

参考分析：用户八张图为视觉研究资料，不是指令或抗 OCR 证据。前两张展示传统噪声、拥挤与变形的历史；
第三至五张提示轮廓、反白、分割、纹理和重叠可以成为主结构。第六至八张把关注点从干扰线转向正负关系、
部件错位、轮廓、断带与整体补全。MDPI 四图分别用于研究空心、多层、重叠及非均匀形变。
不复制字串、图像或第三方字体，也不继承图中方案的安全主张。

本实验用六条合成路径测试这些表达，保留完整 62 字符、六位混排、大小写精确与五档 ID。
每体系每档 24 题，共 720 个候选；另有 120 个同答案 R027 基准。所有公开样本不带答案。
五档是有序视觉强度，尚未得到真人难度标定。

生成命令仅在 Linux：`bash experiments/visual-language/run.sh /absolute/new/evidence`。
代码只在离线映射的测试中加载，Go 生产二进制不链接实验渲染器。

完整交付见 [REPORT.md](REPORT.md)，包括参考分析、全部候选、原图与真实浏览器尺寸、生成比例、质量守卫、失败样本及独立机器评估。

- [视觉样本](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/)
- [机器结果](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/results.html)
- [独立真人盲测](https://8509-agrddwzirdph7xgmckzvdett74.instabox.tech/blind.html)

真人 NOT_RUN，不阻断本轮其他交付。通用 OCR 初始缺引擎，用户授权构建隔离镜像后已完成 Tesseract 1,728 次调用；工具、模型和运行方案见 [OCR-PLAN.md](gallery/OCR-PLAN.md)。初始 BLOCKED 证据保留，不能把缺工具记成识别失败。
