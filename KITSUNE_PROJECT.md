# Kitsune 项目文档

## 1. 项目名称

**Kitsune**

### 名称含义

`Kitsune` 来源于日语“狐（きつね）”。狐狸具有灵活、敏捷、善于穿梭的意象，与项目在多个模型 Provider 之间进行选择、路由和切换的定位相契合。

一个使用 Go 开发的、以命令行为主要入口、支持 Serverless 部署的轻量级 AI Gateway。

项目定位：

> Kitsune — Pure Go / CLI-first / Serverless-ready AI Gateway

项目本身不依赖 Node.js，也不以常驻 HTTP Server 作为核心运行方式。

---

## 2. 项目目标

Kitsune 的目标是提供一个统一的大模型调用层。

用户可以通过命令行调用不同的大模型 Provider，而不需要直接面对不同厂商的 API 差异。

例如：

```bash
kitsune chat "你好"
```

指定模型：

```bash
kitsune chat --model fast "解释一下 Go channel"
```

使用流式输出：

```bash
kitsune chat --model fast --stream "写一个 Go HTTP Client 示例"
```

通过标准输入传入内容：

```bash
cat README.md | kitsune chat "总结这份文档"
```

也可以：

```bash
git diff | kitsune chat "Review this code"
```

Kitsune 根据模型配置自动决定使用哪个 Provider。

例如：

```text
kitsune
    |
    v
Gateway Core
    |
    v
Model Router
    |
    +----------------+
    |                |
    v                v
 OpenAI            Ollama
```

未来可以继续扩展：

```text
Claude
Gemini
vLLM
OpenAI-Compatible Provider
```

---

## 3. 项目核心原则

### 3.1 Pure Go

整个核心项目使用 Go 实现。

包括：

```text
CLI
配置加载
Gateway Core
Provider
Model Router
Streaming
错误处理
Serverless Handler
```

第一阶段不引入 Node.js。

---

### 3.2 CLI First

命令行是项目的第一入口。

核心使用方式：

```bash
kitsune chat "hello"
```

而不是：

```text
启动一个永久运行的 Web Server
    |
    v
再通过 HTTP 请求调用
```

CLI 每次调用：

```text
启动
 |
读取配置
 |
调用模型
 |
输出结果
 |
退出
```

因此天然符合无状态设计。

---

### 3.3 Serverless Ready

Gateway Core 不依赖：

```text
常驻进程
本地数据库
全局 Session
后台 Worker
固定端口
```

核心逻辑应该可以直接被函数调用：

```go
response, err := gateway.Chat(ctx, request)
```

因此同一套 Gateway Core 可以被：

```text
CLI
AWS Lambda
Google Cloud Functions
Azure Functions
其他 Go Serverless Runtime
```

复用。

---

### 3.4 Core 与 Adapter 分离

核心架构：

```text
                 Adapter
                    |
          +---------+---------+
          |                   |
          v                   v
         CLI             Serverless
          |                   |
          +---------+---------+
                    |
                    v
              Gateway Core
                    |
                    v
               Model Router
                    |
          +---------+---------+
          |                   |
          v                   v
       OpenAI              Ollama
```

CLI 不应该直接调用 OpenAI。

Serverless Handler 也不应该直接调用 OpenAI。

所有请求统一进入：

```text
Gateway Core
```

---

## 4. 第一阶段开发范围

V0.1 实现：

- Go CLI
- `chat` 命令
- `models` 命令
- `providers` 命令
- `version` 命令
- `--model`
- `--stream`
- stdin 输入
- YAML 配置
- 环境变量读取 API Key
- Provider Interface
- OpenAI Provider
- Ollama Provider
- Model Router
- 普通响应
- Streaming
- Context
- Timeout
- 统一错误处理

V0.1 暂时不实现：

```text
PostgreSQL
Redis
Web Admin
用户系统
API Key 管理平台
Prometheus
Grafana
Kubernetes
消息队列
复杂负载均衡
```

第一阶段重点是把 Gateway Core 做正确。

---

# 5. 整体架构

```text
                   User
                    |
                    v
             kitsune CLI
                    |
                    v
               CLI Adapter
                    |
                    v
              Gateway Core
                    |
                    v
               Model Router
                    |
         +----------+----------+
         |                     |
         v                     v
    OpenAIProvider       OllamaProvider
         |                     |
         v                     v
      OpenAI API           Ollama API
```

Serverless：

```text
Client
  |
  v
Serverless Runtime
  |
  v
Serverless Adapter
  |
  v
Gateway Core
  |
  v
Model Router
  |
  v
Provider
  |
  v
LLM
```

---

# 6. 项目目录

推荐目录：

```text
kitsune/
├── cmd/
│   └── kitsune/
│       └── main.go
│
├── internal/
│   ├── cli/
│   │   ├── root.go
│   │   ├── chat.go
│   │   ├── models.go
│   │   ├── providers.go
│   │   └── version.go
│   │
│   ├── gateway/
│   │   └── gateway.go
│   │
│   ├── model/
│   │   ├── request.go
│   │   ├── response.go
│   │   ├── message.go
│   │   └── stream.go
│   │
│   ├── provider/
│   │   ├── provider.go
│   │   │
│   │   ├── openai/
│   │   │   └── openai.go
│   │   │
│   │   └── ollama/
│   │       └── ollama.go
│   │
│   ├── router/
│   │   └── router.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   └── errors/
│       └── errors.go
│
├── serverless/
│   └── aws/
│       └── main.go
│
├── configs/
│   └── config.example.yaml
│
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
├── README.md
└── PROJECT.md
```

---

# 7. CLI 设计

推荐使用：

```text
Cobra
```

命令结构：

```text
kitsune
├── chat
├── models
├── providers
└── version
```

---

## 7.1 chat

最基础调用：

```bash
kitsune chat "hello"
```

指定模型：

```bash
kitsune chat --model fast "hello"
```

流式输出：

```bash
kitsune chat --model fast --stream "介绍 Go"
```

简写：

```bash
kitsune chat -m fast -s "介绍 Go"
```

---

## 7.2 stdin

支持：

```bash
echo "hello" | kitsune chat
```

文档：

```bash
cat README.md | kitsune chat "总结"
```

代码：

```bash
git diff | kitsune chat "检查这段代码"
```

日志：

```bash
cat app.log | kitsune chat "分析异常原因"
```

stdin 是这个 CLI 项目非常重要的能力。

---

## 7.3 models

查看可用模型：

```bash
kitsune models
```

输出示例：

```text
NAME        PROVIDER    MODEL
fast        openai      gpt-model
local       ollama      qwen3:8b
```

---

## 7.4 providers

查看 Provider：

```bash
kitsune providers
```

输出：

```text
NAME        TYPE
openai      openai
ollama      ollama
```

未来可以增加健康状态：

```text
NAME        TYPE        STATUS
openai      openai      OK
ollama      ollama      OK
```

---

## 7.5 version

```bash
kitsune version
```

输出：

```text
kitsune v0.1.0
```

---

# 8. 配置文件

默认读取：

```text
~/.kitsune/config.yaml
```

也支持：

```bash
kitsune --config ./config.yaml chat "hello"
```

配置示例：

```yaml
providers:
  openai:
    type: openai
    base_url: https://api.openai.com
    api_key_env: OPENAI_API_KEY

  ollama:
    type: ollama
    base_url: http://localhost:11434

models:
  fast:
    provider: openai
    model: your-openai-model

  local:
    provider: ollama
    model: qwen3:8b
```

---

# 9. API Key 管理

不要把 API Key 写入配置文件。

错误：

```yaml
api_key: sk-xxxxxxxx
```

推荐：

```yaml
api_key_env: OPENAI_API_KEY
```

Shell：

```bash
export OPENAI_API_KEY=xxxx
```

或者：

```text
.env
```

例如：

```env
OPENAI_API_KEY=
```

`.env` 不提交 Git。

---

# 10. Gateway Core

Gateway Core 是整个项目最重要的部分。

定义：

```go
type Gateway struct {
    router Router
}
```

核心方法：

```go
func (g *Gateway) Chat(
    ctx context.Context,
    req model.ChatRequest,
) (*model.ChatResponse, error) {
    route, err := g.router.Resolve(req.Model)
    if err != nil {
        return nil, err
    }

    req.Model = route.Model

    return route.Provider.Chat(ctx, req)
}
```

CLI：

```text
CLI
 |
 v
Gateway.Chat()
```

Serverless：

```text
Handler
 |
 v
Gateway.Chat()
```

两者共享同一个 Gateway Core。

---

# 11. 数据模型

## Message

```go
type Message struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}
```

---

## ChatRequest

```go
type ChatRequest struct {
    Model       string
    Messages    []Message
    Temperature float64
    MaxTokens   int
}
```

---

## ChatResponse

```go
type ChatResponse struct {
    Model   string
    Content string
    Usage   Usage
}
```

---

## Usage

```go
type Usage struct {
    InputTokens  int
    OutputTokens int
    TotalTokens  int
}
```

第一阶段如果 Provider 无法稳定提供 Usage，可以允许为空。

---

# 12. Provider Interface

Provider 是核心抽象。

```go
type Provider interface {
    Name() string

    Chat(
        ctx context.Context,
        req model.ChatRequest,
    ) (*model.ChatResponse, error)

    ChatStream(
        ctx context.Context,
        req model.ChatRequest,
    ) (<-chan model.StreamChunk, error)
}
```

以后无论接：

```text
OpenAI
Ollama
Claude
Gemini
vLLM
```

都实现这个接口。

---

# 13. 为什么要 Provider 抽象

错误写法：

```go
if model == "openai" {
    callOpenAI()
}

if model == "ollama" {
    callOllama()
}
```

随着 Provider 增多：

```text
Handler
 |
 +-- OpenAI
 +-- Ollama
 +-- Claude
 +-- Gemini
 +-- vLLM
```

代码会越来越混乱。

正确设计：

```text
Gateway
   |
   v
Router
   |
   v
Provider Interface
   |
   +-- OpenAIProvider
   +-- OllamaProvider
```

Gateway 不关心 Provider 的具体 API。

---

# 14. OpenAI Provider

OpenAI Provider 负责：

```text
Gateway ChatRequest
       |
       v
OpenAI Request
       |
       v
OpenAI API
       |
       v
OpenAI Response
       |
       v
Gateway ChatResponse
```

Provider 内部负责协议转换。

Gateway Core 不应该出现 OpenAI 特有字段。

---

# 15. Ollama Provider

Ollama Provider：

```text
Gateway ChatRequest
       |
       v
Ollama Request
       |
       v
localhost:11434
       |
       v
Ollama Response
       |
       v
Gateway ChatResponse
```

使用方式：

```bash
kitsune chat --model local "hello"
```

用户不需要知道：

```text
http://localhost:11434
```

也不需要知道 Ollama 的具体 API 格式。

---

# 16. Model Router

配置：

```yaml
models:
  fast:
    provider: openai
    model: real-model-name

  local:
    provider: ollama
    model: qwen3:8b
```

调用：

```bash
kitsune chat --model fast "hello"
```

Router：

```text
fast
 |
 v
openai
 |
 v
real-model-name
```

数据结构：

```go
type Route struct {
    Provider Provider
    Model    string
}
```

接口：

```go
type Router interface {
    Resolve(model string) (*Route, error)
}
```

---

# 17. Streaming

CLI 必须支持 Streaming。

例如：

```bash
kitsune chat --stream "给我写一个 Go 示例"
```

输出效果：

```text
Go 是一种静态类型、
编译型的编程语言...
```

内容应该随着模型生成逐步打印。

核心：

```go
type StreamChunk struct {
    Content string
    Done    bool
}
```

Provider：

```go
ChatStream(
    ctx context.Context,
    req model.ChatRequest,
) (<-chan model.StreamChunk, error)
```

CLI：

```go
for chunk := range stream {
    fmt.Print(chunk.Content)
}
```

最后：

```go
fmt.Println()
```

---

# 18. Context

每次 CLI 请求创建 Context。

例如：

```go
ctx, cancel := context.WithTimeout(
    context.Background(),
    60*time.Second,
)
defer cancel()
```

调用链：

```text
CLI
 |
 v
Context
 |
 v
Gateway
 |
 v
Provider
 |
 v
HTTP Request
```

如果用户：

```text
Ctrl + C
```

应该尽可能取消下游模型请求。

---

# 19. 信号处理

CLI 应该监听：

```text
SIGINT
SIGTERM
```

例如 Ctrl+C。

可以使用：

```go
signal.NotifyContext(...)
```

这样：

```text
Ctrl+C
   |
   v
Context Cancel
   |
   v
Provider Request Cancel
```

这对于长时间 Streaming 很重要。

---

# 20. Timeout

配置：

```yaml
gateway:
  timeout: 60s
```

Provider HTTP Client 也需要合理超时控制。

避免请求永久卡住。

---

# 21. 错误设计

定义统一 Gateway Error：

```go
type GatewayError struct {
    Code    string
    Message string
    Cause   error
}
```

基础错误：

```text
config_error
model_not_found
provider_not_found
provider_timeout
provider_unavailable
provider_error
invalid_request
```

CLI 输出例如：

```text
Error: model "abc" not found
```

调试模式可以：

```bash
kitsune --debug chat ...
```

显示更详细信息。

---

# 22. Serverless 设计

Serverless 不是另一套 Gateway。

它只是 Gateway Core 的另一个 Adapter。

```text
AWS Lambda
    |
    v
Lambda Handler
    |
    v
Gateway Core
```

例如：

```go
func HandleRequest(
    ctx context.Context,
    event Request,
) (Response, error) {

    req := model.ChatRequest{
        Model: event.Model,
        Messages: event.Messages,
    }

    return gateway.Chat(ctx, req)
}
```

核心代码完全复用。

---

# 23. 为什么它适合 Serverless

Gateway Core 满足：

```text
无状态
短生命周期
按请求执行
不依赖常驻连接
不要求固定端口
不依赖本地数据库
```

因此非常适合：

```text
Function as a Service
```

---

# 24. CLI 与 Serverless 的关系

```text
                 Gateway Core
                    /     \
                   /       \
                  v         v
                CLI      Serverless
```

不是：

```text
CLI
 |
 v
Serverless
```

也不是：

```text
Serverless
 |
 v
CLI
```

而是：

> CLI 和 Serverless 都是 Gateway Core 的入口。

---

# 25. V0.1 开发路线

## Step 1

初始化：

```bash
mkdir kitsune
cd kitsune

go mod init github.com/yourname/kitsune
```

---

## Step 2

接入 Cobra。

完成：

```bash
kitsune version
```

---

## Step 3

完成：

```bash
kitsune chat "hello"
```

暂时可以先返回模拟数据：

```text
hello from gateway
```

---

## Step 4

定义：

```text
ChatRequest
ChatResponse
Message
StreamChunk
```

---

## Step 5

定义 Provider Interface。

---

## Step 6

实现 OpenAI Provider。

跑通：

```bash
kitsune chat --model fast "hello"
```

---

## Step 7

实现 Streaming。

```bash
kitsune chat --model fast --stream "hello"
```

---

## Step 8

实现 Ollama Provider。

```bash
kitsune chat --model local "hello"
```

---

## Step 9

实现 YAML Model Router。

---

## Step 10

实现 stdin。

```bash
cat README.md | kitsune chat "总结"
```

---

## Step 11

处理：

```text
Ctrl+C
Timeout
Provider Error
Config Error
```

---

## Step 12

增加 Serverless Adapter。

第一版可以选择一个平台实现。

例如：

```text
AWS Lambda
```

---

# 26. V0.1 验收标准

- [ ] 项目可以编译成单个二进制文件
- [ ] 不依赖 Node.js
- [ ] `kitsune version` 正常
- [ ] `kitsune chat` 正常
- [ ] 支持 `--model`
- [ ] 支持 `--stream`
- [ ] 支持 stdin
- [ ] YAML 配置正常
- [ ] API Key 可从环境变量读取
- [ ] Provider Interface 完成
- [ ] OpenAI Provider 完成
- [ ] Ollama Provider 完成
- [ ] Model Router 完成
- [ ] Context 正确传递
- [ ] Ctrl+C 可以取消请求
- [ ] Timeout 正常
- [ ] Provider 错误能够统一处理
- [ ] Gateway Core 与 CLI 解耦
- [ ] Gateway Core 可以被 Serverless Handler 调用

---

# 27. V0.2

增加：

```text
默认模型
模型 Alias
配置初始化
配置检查
JSON 输出
静默模式
Debug 模式
```

例如：

```bash
kitsune config init
```

生成：

```text
~/.kitsune/config.yaml
```

JSON 输出：

```bash
kitsune chat --json "hello"
```

---

# 28. V0.3

增加多 Provider 路由：

```text
Fallback
Retry
Priority
```

例如：

```yaml
models:
  coding:
    strategy: fallback

    targets:
      - provider: openai
        model: model-a

      - provider: ollama
        model: qwen3-coder
```

执行：

```text
coding
 |
 v
OpenAI
 |
失败
 |
 v
Ollama
```

---

# 29. V0.4

增加高级路由：

```text
Round Robin
Weighted Routing
Provider Health
Circuit Breaker
```

例如：

```text
Model
 |
 +-- Provider A 70%
 +-- Provider B 30%
```

---

# 30. V0.5

增加使用统计。

由于 CLI-first / Serverless-ready，统计模块应该设计成可插拔。

例如：

```go
type UsageReporter interface {
    Report(ctx context.Context, usage UsageRecord) error
}
```

可以实现：

```text
NoopReporter
FileReporter
HTTPReporter
DatabaseReporter
```

核心 Gateway 不直接依赖数据库。

---

# 31. 后续可扩展能力

未来可以增加：

```text
Claude Provider
Gemini Provider
vLLM Provider

Tool Calling

Structured Output

Embeddings

Image Input

Model Alias

Fallback

Retry

Circuit Breaker

Provider Health Check

Token Statistics

Cost Statistics

JSON Output

Shell Completion

Config Profiles

Prompt Template

Conversation Session

Plugin System
```

---

# 32. 构建

开发：

```bash
go run ./cmd/kitsune chat "hello"
```

构建：

```bash
go build -o kitsune ./cmd/kitsune
```

运行：

```bash
./kitsune chat "hello"
```

Windows：

```powershell
go build -o kitsune.exe ./cmd/kitsune
```

运行：

```powershell
.\kitsune.exe chat "hello"
```

---

# 33. 单二进制目标

最终 CLI 应该尽量做到：

```text
下载
 |
 v
一个二进制文件
 |
 v
配置 API Key
 |
 v
直接使用
```

例如 Linux：

```bash
./kitsune chat "hello"
```

Windows：

```powershell
kitsune.exe chat "hello"
```

不需要：

```text
npm install
node
Python
Java
数据库
Redis
```

---

# 34. 项目最终形态

最终架构：

```text
                    +----------------+
                    |  Gateway Core  |
                    +--------+-------+
                             |
                         Model Router
                             |
          +------------------+------------------+
          |                  |                  |
          v                  v                  v
       OpenAI              Ollama             vLLM
          ^                  ^                  ^
          |                  |                  |
          +------------------+------------------+
                             |
                   Provider Interface
                             ^
                             |
              +--------------+--------------+
              |                             |
              v                             v
             CLI                      Serverless
```

用户在本地：

```bash
kitsune chat --model fast "hello"
```

Serverless 中：

```text
Function Request
      |
      v
Gateway.Chat(...)
```

使用的是完全相同的 Gateway Core。

---

# 35. 项目定位总结

Go Kitsune 不是：

```text
一个简单的大模型 API 调用 Demo
```

也不是：

```text
一个必须长期运行的 HTTP Server
```

而是：

> 一个使用 Go 编写的、无状态、可移植、CLI-first、Serverless-ready 的 AI 模型统一调用与路由核心。

第一阶段最重要的事情只有四个：

```text
CLI
 |
 v
Gateway Core
 |
 v
Model Router
 |
 v
Provider
```

把这一条链路设计好，之后无论增加新的模型厂商、Serverless 平台还是路由能力，都可以在现有架构上继续扩展。
