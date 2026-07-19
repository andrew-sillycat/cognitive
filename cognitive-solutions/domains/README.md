# Domains

这里保存官方、可复用领域的声明式源码或不可变发布描述。

领域是语义所有权边界；对象、关系、Logic、Policy、Action 必须归属一个领域。解决方案通过 `domain://...` 引用已发布版本，不复制领域定义。

建议结构：

```text
domains/<domain-id>/
├── domain.yaml
├── releases/<version>/release.yaml
├── contracts/
├── objects/
├── relations/
├── logic/
├── policies/
├── actions/
└── tests/
```

