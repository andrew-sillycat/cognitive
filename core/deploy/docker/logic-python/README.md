# Python Logic 执行环境

代码、规则和编排共用 Logic 契约、不可变版本、生效指针及运行记录。Python 代码入口接收一个 `inputs` 字典，返回符合输出契约的 JSON 值：

```python
def main(inputs):
    return inputs["input"].upper()
```

## 构建与配置

```sh
docker build -t cognitive-logic-python:local deploy/docker/logic-python
docker image inspect cognitive-logic-python:local --format '{{.Id}}'
```

将得到的不可变 `sha256:...` 设置为服务进程的 `HARVEST_LOGIC_CODE_IMAGE` 或 `--logic-code-image`。也支持 `repository@sha256:...`。不接受可变 tag；运行使用 `--pull=never`，镜像需提前加载。构建可通过 `--build-arg PYTHON_IMAGE=...` 选择基础镜像；使用已有跨架构镜像时需匹配 `--platform`。

服务进程需要能够调用 Docker。默认不配置代码执行器，草稿仍可保存；未配置、摘要不匹配或 Docker 不可用时不能激活代码版本。工作台从 capabilities 接口读取已配置摘要，写入代码版本。仅声明配置不代表 Docker 当前健康。

## 执行边界

每次校验或执行启动一次性容器：无网络、只读根文件系统、非 root、无挂载、去除 capabilities、禁止提权，限制 CPU、内存与进程数。代码与输入通过 stdin 发送，不拼接到 shell。执行限时 5 秒；取消后另行强制删除容器。协议输出限制 1 MiB。

Python 语言本身不作沙箱。语法校验只编译代码，不执行模块；实际代码执行的隔离依赖容器。当前支持 Python 标准库和镜像已有依赖，不提供动态安装包、数据读取权限或外部网络访问。

当前输出契约支持基础类型及其数组，结构对象、外部副作用和长任务仍需后续能力。代码中的日志不作为结果；异常和输出违约会保存为失败运行。

## 验证

```sh
python3 -m unittest discover -s deploy/docker/logic-python -p test_runner.py
LOGIC_CODE_TEST_IMAGE=sha256:... go test ./aip/logicruntime -run TestDockerCodeExecutorRealIsolation -count=1 -v
LOGIC_BROWSER_TEST=1 LOGIC_CODE_TEST_IMAGE=sha256:... go test ./platform/transport -run TestLogicAssetBrowserWorkflow -count=1 -v
```

真实容器测试检查 UID、写入限制、网络隔离和实际 Python 返回值；浏览器测试验证从代码编辑到服务端版本激活、容器执行及结果留痕的链路。常规 Go 测试另有协议替身，用于验证参数与契约，不代替真实隔离测试。
