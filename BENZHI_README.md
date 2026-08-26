# BENZHI_README

## 项目说明
- 项目：benzhi-project-c57e14a1-b530-48d9-ad2f-b5e587fc44ed
- 项目用途：声契库已实现濒危语言田野录音从同意冻结、证据登记、伦理审查、分段脱敏、访问验证、独立签发到确定性封存的受控 HTTP JSON 发布流程。
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 项目描述
- 项目名称：声契库
- 项目介绍：面向濒危语言田野资料保管团队的受控发布服务，将参与者同意边界、录音证据、伦理审查、分段脱敏、访问规则、独立签发和可验证封存收束为一个不可跳步的发布个案，避免未经授权的声音、身份线索或文化敏感内容进入研究语料。
- 项目概述：面向濒危语言田野资料保管团队的受控发布服务，将参与者同意边界、录音证据、伦理审查、分段脱敏、访问规则、独立签发和可验证封存收束为一个不可跳步的发布个案，避免未经授权的声音、身份线索或文化敏感内容进入研究语料。
- 核心工作流：资料管理员创建发布个案并冻结参与者同意基线，登记录音及清单摘要，伦理审查员给出带条件结论，管理员完成逐段脱敏和访问规则验证，独立保管员签发后生成可校验语料包并将个案封存；任何门禁失败均停留在当前阶段或退回整改，不形成另一条业务流程。
- 对外接口：仅提供版本化 HTTP JSON API；Go 服务必须支持 -addr=127.0.0.1:<port>，同时可读取仅含端口号的 PORT 并绑定 127.0.0.1:<PORT>，默认监听 127.0.0.1:19081，绝不默认使用 8080、80、3000、0.0.0.0 或其他非回环地址；写接口使用 application/json、Idempotency-Key 和 case_version 前置条件，查询接口返回当前状态、待办门禁与审计摘要。

## 标准构建、运行和测试命令
进入容器后执行：
cd '/app' && GOTOOLCHAIN=local go build ./...

cd /app && GOTOOLCHAIN=local go run ./cmd/server -self-check -addr=127.0.0.1:19081

cd '/app' && GOTOOLCHAIN=local go test ./...

## Docker 构建和进入容器
chmod +x build_benzhi_docker.sh

./build_benzhi_docker.sh benzhi-project-c57e14a1-b530-48d9-ad2f-b5e587fc44ed-amd64 linux/amd64

./build_benzhi_docker.sh benzhi-project-c57e14a1-b530-48d9-ad2f-b5e587fc44ed-arm64 linux/arm64

docker run -it benzhi-project-c57e14a1-b530-48d9-ad2f-b5e587fc44ed-amd64:latest

## 题目验证命令
1. 预期退出码 0：`go test ./...`
2. 预期退出码 0：`go run ./cmd/server -self-check -addr=127.0.0.1:19081`
