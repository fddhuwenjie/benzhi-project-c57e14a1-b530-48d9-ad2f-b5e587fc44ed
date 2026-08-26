# 声契库

声契库是面向濒危语言田野资料保管团队的受控发布服务。它把参与者同意、录音清单、伦理审查、分段脱敏、访问规则、独立签发和可验证封存纳入一个不可跳步的发布个案，避免未经授权的声音、身份线索或文化敏感内容进入研究语料。

服务仅提供版本化 HTTP JSON API。所有写请求都必须使用 `Content-Type: application/json`，携带 `Idempotency-Key`、`X-Actor-ID`，并在 JSON 请求体中提交当前 `case_version`。相同幂等键和相同载荷会复用原结果；同键异载荷、陈旧版本和越过业务门禁的请求都会被拒绝。查询响应包含同意冲突、说话人授权覆盖、伦理条件待办、访问策略溯源、签发整改、审计事件及候选或封存摘要，不返回原始同意文书。

## 构建与测试

```bash
go build ./cmd/server
go test ./...
```

## 运行

默认仅监听高位回环地址 `127.0.0.1:19081`，数据写入 `./data`：

```bash
go run ./cmd/server
```

可以显式指定回环地址和数据目录：

```bash
go run ./cmd/server -addr=127.0.0.1:19082 -data-dir=./data
```

也可以把 `PORT` 设置为纯端口号，服务将绑定 `127.0.0.1:<PORT>`。为保护本地田野资料，程序拒绝非回环监听地址。

## 自检

以下命令会创建临时数据目录，实际启动回环 HTTP 服务，通过真实请求完成创建、同意冻结、录音登记、伦理批准、脱敏验证、策略验证、独立签发、封存和完整性查询，然后主动停止服务并删除临时数据：

```bash
go run ./cmd/server -self-check -addr=127.0.0.1:19081
```

## API 流程

主要端点均位于 `/api/v1`：

- `POST /api/v1/cases`：创建 `draft` 个案并登记参与者同意。
- `POST /api/v1/cases/{case_id}/consent/freeze`：冻结同意基线。
- `PUT /api/v1/cases/{case_id}/consents/{consent_id}`：在 `draft` 阶段新增或替换同意记录；对应的 `withdraw` 和 `DELETE` 操作登记撤回或删除非末条、非撤回记录。
- `POST /api/v1/cases/{case_id}/evidence`：登记录音清单与敏感片段。
- `POST /api/v1/cases/{case_id}/review`：提交独立伦理结论和条件闭合状态。
- `POST /api/v1/cases/{case_id}/review/conditions/{condition_code}/evidence`：资料整理人提交整改证据；对应的 `confirm` 操作由原伦理审查人确认或退回。
- `POST /api/v1/cases/{case_id}/redactions/preflight`：一次返回全部越界、异动作重叠和未覆盖区间，不写入事件。
- `POST /api/v1/cases/{case_id}/redactions/verify`：验证静音、变声、标签替换或整段限制区间。
- `POST /api/v1/cases/{case_id}/policies/validate`：运行允许和拒绝场景矩阵并生成候选清单摘要。
- `GET /api/v1/cases/{case_id}/policies/report`：读取已持久化的逐场景命中规则、优先级、效果和默认拒绝原因。
- `POST /api/v1/cases/{case_id}/issue`：由独立保管员使用全局一次性令牌批准或带整改项驳回；`issue/remediations` 子资源用于处置和复核。
- `POST /api/v1/cases/{case_id}/archive`：构建、复核并落盘确定性 JSON 证据包。
- `GET /api/v1/cases/{case_id}`：查询个案状态、门禁和审计摘要。
- `GET /api/v1/cases/{case_id}/integrity`：复核事件摘要链、总摘要及同意、录音、脱敏、策略、审计五个分项。
- `GET /api/v1/cases/{case_id}/package`：仅对 `archived` 个案返回复核通过的确定性 JSON 包；响应提供 `ETag` 和 `X-Archive-Digest`，可用 `If-None-Match` 获得未变化响应。

持久化目录包含带长度、格式版本和 CRC32 的 `events.bin`、原子替换的个案快照、幂等索引和 `packages` 下的封存证据包。启动时会校验事件连续序号与摘要链；不完整尾帧可安全截断，中段损坏会阻止启动。
