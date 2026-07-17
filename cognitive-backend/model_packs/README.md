# model_packs

本目录通过 symlink 引用 `dintal-document/architecture/50-model-packs/`。

model_packs 的 source of truth 在 document 仓库，harvest 通过相对路径符号链接读取：

```
model_packs/ducha      → ../../../dintal-document/architecture/50-model-packs/ducha
model_packs/auto_retail → ../../../dintal-document/architecture/50-model-packs/auto_retail
```

**首次 clone 后设置：**

```bash
cd dintal-harvest/model_packs
ln -s ../../../dintal-document/architecture/50-model-packs/ducha ducha
ln -s ../../../dintal-document/architecture/50-model-packs/auto_retail auto_retail
```

要求 workspace 目录结构：

```
workspace/
├── dintal2/dintal-harvest/    # 本仓库
└── dintal-document/           # 文档仓库（含 model_packs 源）
```
