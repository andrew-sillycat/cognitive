# 方案工程

领域定义在 domains，具体发布内容在 solutions 子目录。更改时核对清单、依赖锁、版本、相对路径及验收样例。从仓库根运行 make solutions-check。涉及加载协议时还需在 core 验证对应的 Go 加载测试。保留本地原件与完整提取结果的访问边界，发布资料使用脱敏或合成样本。

行业能力、发布内容或验收状态变化时，同步更新[共用功能台账](../core/docs/engineering/progress/README.md)和相关设计、测试；无能力变化时登记核对理由。仓库根运行 `make progress-check`。清单校验通过不能代替产品加载和业务验收；依据只引用可分发的仓库路径。
