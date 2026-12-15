# nCino 归档件说明

抓取日 2026-12-13（北京时间）。营销站 `www.ncino.com` 本机直连 25 秒超时（curl 000），`web_fetch` 被 robots.txt 明确拒绝——**未绕过**。以下材料全部来自公开可访问的文档站与 SEC。

## 一手契约（A）

| 文件 | 来源 | 内容 |
|---|---|---|
| `developer.ncino.com_e-vault_llms.txt.txt` | https://developer.ncino.com/e-vault/llms.txt | eVault 文档全量索引（7.4 KB） |
| `developer.ncino.com_e-vault_docs_authentication.html/.txt` | https://developer.ncino.com/e-vault/docs/authentication | OAuth2 `authorization_code`、Basic(client_id/secret)、token 说明（页面写 5 分钟，示例响应 `expires_in: 3600`，**自相矛盾**） |
| `developer.ncino.com_e-vault_docs_obtaining-api-credentials.html/.txt` | .../docs/obtaining-api-credentials | Client ID / Secret 生成、按 Org 的 Auth code |
| `developer.ncino.com_e-vault_docs_authorizing-endpoints.md` | .../docs/authorizing-endpoints | 按端点勾选授权 |
| `developer.ncino.com_e-vault_docs_webhooks.md` | .../docs/webhooks | 监听器须回 201、失败每小时最多一封告警、重试与签名 |
| `docs.fullcircl.com_llms.txt.txt` | https://docs.fullcircl.com/llms.txt | FullCircl API v4 全量索引（14 KB） |
| `docs.fullcircl.com_reference_usage-guidelines.html/.txt` | .../reference/usage-guidelines | base `https://duedil.io/v4`、`X-AUTH-TOKEN`、30 QPS、分页上限 50、429 六种配额码 |
| `docs.fullcircl.com_reference_uboubos.md` | .../reference/uboubos | UBO：10% 阈值 + 最高持股例外、100 上限、`degreeOfSeparation`、`anomalyCount`、`detectedCountries`、逐层相乘示例 |
| `docs.fullcircl.com_reference_complyadvantagemonitoredsearchdifferences.md` | .../monitored-search/differences | KYC 监控差量：`differences` → `acknowledge` |
| `docs.fullcircl.com_reference_monitoring-events.md` | .../monitoring-events | 监控事件流 |

## 公司事实（B）

| 文件 | 来源 | 内容 |
|---|---|---|
| `sec_10k_FY2026_ncno-20260131.txt / .htm` | https://www.sec.gov/Archives/edgar/data/1902733/000190273326000022/ncno-20260131.htm | CIK 1902733，FY 截至 2026-01-31，2026-03-31 提交。收入 / 订阅 / 净利、2,700+ 客户、七起并购、Salesforce + AWS 依赖、asset-based pricing |

复取需带声明式 UA：`curl -A "DoubaoResearch research@example.com" --compressed`，裸 UA 会被 SEC 拦。

## 未取到

- `developer.ncino.com/{platform,mortgage,consumer,business}/llms.txt` 均 302 回首页；`/ai/llms.txt` 404 → **`AI Platform`、`nCino MCP`、Platform APIs 三个空间内容未公开**。
- 营销站全部页面（robots 拒绝）。
- 更清晰的现版界面：7 张图均来自第三方文档或营销资产转录，见 `data/evidence/ncino/screenshots/`。

研究稿：[13-nCino深读](../../../../研读/13-nCino深读.md) · [06 案头卡](../../../../研读/06-nCino.md) · [证据来源](../../../证据来源.md)