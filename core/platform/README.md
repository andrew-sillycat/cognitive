# Platform

三块领域共享的基础层：身份、租户范围、引用、传输、审计、文件、凭证、模型目录和作业基础设施。

当前包：

- `authn/`：本地开发身份与未来 OIDC 适配；
- `capability/`：平台查询面与运行时可用性清单；
- `card/`：跨页面共享的纯数据卡片渲染契约；
- `jobcenter/`：跨域任务、重试和运行记录；
- `modelcatalog/`：模型注册、能力绑定、健康探测和调用概览；
- `transport/`：跨域 HTTP 适配和 JSON 路由装配；它只依赖领域服务接口，不定义领域模型。
- `pagination/`：跨域列表分页参数和响应信封。
- `errors/`：跨域输入校验错误契约。

这里不放 Foundry、AIP 或 FDE 的业务语义。领域 API 由各自目录实现，`cmd/cognitive` 只负责装配。
