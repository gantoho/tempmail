# TempMail - 自建 SMTP 服务端的临时邮箱系统

一个基于 Go 语言实现的临时邮箱系统，自带 SMTP 服务端，无需任何第三方邮件 API，即可接收任意 *@你的域名 的邮件，并提供 Web 界面查看。采用模块化设计，易于维护和扩展。

## 目录

- [功能特性](#功能特性)
- [技术栈](#技术栈)
- [项目结构](#项目结构)
- [快速开始](#快速开始)
- [交叉编译](#交叉编译)
- [配置说明](#配置说明)
- [API 文档](#api-文档)
- [使用方法](#使用方法)
- [常见问题](#常见问题)
- [安全提醒](#安全提醒)
- [贡献](#贡献)
- [许可证](#许可证)

## 功能特性

- **自建 SMTP 服务端**：不再依赖外部厂商，完整接收邮件
- **任意前缀收件**：任何发往 xxxx@yourdomain.com 的邮件都会被接收，无需提前注册邮箱
- **Web 收件箱**：简洁的网页界面，可查看邮件列表、详情（主题、正文、发件人、时间）
- **自动刷新**：收件箱页面每 5 秒自动刷新，新邮件即时可见
- **完整 MIME 解析**：支持 multipart、base64、quoted-printable 编码，正确解码中文字符
- **JSON API**：提供 RESTful API，方便程序化访问
- **自动清理**：邮件过期后自动从内存中移除，保障资源稳定
- **文件持久化**：支持将邮件保存到文件，重启后数据不丢失
- **多域名支持**：可同时接收多个域名的邮件
- **模块化设计**：代码按职责划分为独立包，易于维护和扩展

## 技术栈

- **后端语言**：Go 1.21+
- **SMTP 服务端**：[emersion/go-smtp](https://github.com/emersion/go-smtp)
- **Web 框架**：[gin-gonic/gin](https://github.com/gin-gonic/gin)
- **唯一 ID**：[google/uuid](https://github.com/google/uuid)
- **模板引擎**：Go 标准库 html/template

## 项目结构

```
tempmail/
├── main.go                          # 程序入口：组装各模块并启动服务
├── internal/
│   ├── config/
│   │   └── config.go                # 配置管理（环境变量读取）
│   ├── models/
│   │   └── email.go                 # 数据模型（Email 结构体）
│   ├── storage/
│   │   └── storage.go               # 存储层（内存 + 文件持久化 + 过期清理）
│   ├── parser/
│   │   └── parser.go                # 邮件解析（MIME/base64/multipart）
│   ├── smtpd/
│   │   └── smtpd.go                 # SMTP 服务器后端实现
│   └── handlers/
│       └── handlers.go              # HTTP 路由处理器（页面 + API）
├── templates/
│   ├── index.html                   # 首页：生成临时地址
│   ├── mailbox.html                 # 收件箱列表（含自动刷新）
│   └── mail_detail.html             # 邮件详情
├── go.mod
└── go.sum
```

## 快速开始

### 前置要求

- Go 1.21 或更高版本（下载：[https://go.dev/dl/](https://go.dev/dl/)）
- 一个域名，并可添加 DNS 记录
- 一台拥有公网 IP 的服务器，且 25 端口开放

### 1. 获取代码并安装依赖

```bash
git clone https://github.com/yourname/tempmail.git
cd tempmail

# 若遇到网络问题，先设置 Go 代理（国内用户推荐）：
go env -w GOPROXY=https://goproxy.cn,direct

go mod tidy
```

### 2. 配置域名

在域名 DNS 管理后台添加以下记录（假设服务器 IP 为 1.2.3.4）：

```
类型 A，主机记录 mail，记录值 1.2.3.4，TTL 600
类型 MX，主机记录 @，记录值 mail.yourdomain.com，TTL 600，优先级 10
```

### 3. 编译并运行

```bash
go build -o tempmail .
```
或
```bash
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -o tempmail.exe .
```

确保 25 端口可绑定：
**Linux/macOS（非 root 用户）**：
```bash
sudo setcap 'cap_net_bind_service=+ep' ./tempmail
```

**Windows**：以管理员身份运行命令行。

然后启动：
```bash
# Linux / macOS
export MAIL_DOMAIN="yourdomain.com"
export SMTP_ADDR=":25"
export HTTP_ADDR=":8080"
./tempmail

# Windows PowerShell
$env:MAIL_DOMAIN="localhost"
$env:SMTP_ADDR=":2525"
$env:HTTP_ADDR=":8080"
.\tempmail.exe
```

看到以下输出即表示启动成功：
```
Starting TempMail with domains: [localhost], SMTP: :2525, HTTP: :8080, Expiry: 30 minutes, Storage: memory
SMTP server starting on :2525
Web server starting on :8080
```

### 4. 本地测试

启动服务后，可以通过以下方式测试：

**方式一：Web 界面**
- 浏览器访问 `http://localhost:8080`
- 页面会随机生成一个临时邮箱地址，例如 `a1b2c3@localhost`
- 点击「查看收件箱」

**方式二：API 发送测试邮件**
```bash
curl -X POST http://localhost:8080/api/send-test \
  -H "Content-Type: application/json" \
  -d '{"to":"a1b2c3@localhost","from":"test@example.com","subject":"Hello","body":"Test message"}'
```
或
```bash
Invoke-RestMethod -Uri "http://localhost:8080/api/send-test" `
  -Method Post -ContentType "application/json" `
  -Body '{"to":"14a488bdd12a@localhost","from":"test@example.com","subject":"Test","body":"Hello"}'
```
**方式三：SMTP 协议发送**
```go
// Go 示例
package main

import (
    "fmt"
    "net/smtp"
)

func main() {
    msg := "From: sender@example.com\r\nTo: a1b2c3@localhost\r\nSubject: Test\r\n\r\nHello!"
    smtp.SendMail("localhost:2525", nil, "sender@example.com", []string{"a1b2c3@localhost"}, []byte(msg))
    fmt.Println("Email sent!")
}
```

## 交叉编译

Go 语言原生支持交叉编译，可以在开发机上为不同平台编译二进制文件，无需目标平台的编译环境。

### 从 Windows 编译到 Linux（服务器部署）

```powershell
# PowerShell
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -o tempmail .
```

### 从 Windows 编译到 macOS

```powershell
# PowerShell
$env:GOOS="darwin"
$env:GOARCH="amd64"
go build -o tempmail .
```

### 从 Linux / macOS 编译到 Windows

```bash
GOOS=windows GOARCH=amd64 go build -o tempmail.exe .
```

### 从 Linux / macOS 编译到 Linux（不同架构）

```bash
# Linux amd64（最常见）
GOOS=linux GOARCH=amd64 go build -o tempmail .

# Linux arm64（树莓派、ARM 服务器）
GOOS=linux GOARCH=arm64 go build -o tempmail .

# Linux armv6（树莓派 Zero/1）
GOOS=linux GOARCH=arm GOARM=6 go build -o tempmail .
```

### 编译后部署

```bash
# 将二进制文件和模板目录一起上传到服务器
scp tempmail root@你的服务器IP:/opt/tempmail/
scp -r templates root@你的服务器IP:/opt/tempmail/
```

> Go 编译为静态二进制文件，无需在目标服务器安装 Go 运行时或任何依赖库，上传后即可直接运行。

## 配置说明

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `MAIL_DOMAIN` | `localhost` | 收件域名，支持逗号分隔多个，如 `"domain1.com,domain2.com"` |
| `SMTP_ADDR` | `:2525` | SMTP 监听地址，生产环境建议用 `:25` |
| `HTTP_ADDR` | `:8080` | HTTP 监听地址 |
| `MAIL_EXPIRY_MINUTES` | `10` | 邮件过期时间（分钟） |
| `STORAGE_TYPE` | `memory` | 存储类型：`memory`（内存）或 `file`（文件） |
| `STORAGE_FILE` | `mailboxes.json` | 文件存储路径（仅 `STORAGE_TYPE=file` 时生效） |

### 持久化存储

默认使用内存存储，重启后数据丢失。如需持久化：

```bash
export STORAGE_TYPE="file"
export STORAGE_FILE="data/mailboxes.json"
```

邮件数据将保存到指定 JSON 文件中，重启后自动加载。

## API 文档

### 生成新邮箱地址

```
GET /api/new
```

响应示例：
```json
{"address": "a1b2c3d4e5@localhost"}
```

### 获取收件箱列表

```
GET /api/mailbox/:address
```

响应示例：
```json
{
  "emails": [
    {
      "id": "abc12345",
      "from": "sender@example.com",
      "to": "a1b2c3@localhost",
      "subject": "Hello World",
      "body": "<pre>Test message</pre>",
      "body_type": "text",
      "date": "2026-05-09T12:00:00+08:00"
    }
  ]
}
```

### 获取单封邮件

```
GET /api/mailbox/:address/:id
```

### 发送测试邮件（本地调试用）

```
POST /api/send-test
Content-Type: application/json

{
  "to": "a1b2c3@localhost",
  "from": "test@example.com",
  "subject": "Test Subject",
  "body": "Test body content"
}
```

## 使用方法

- **首页**：获取临时邮箱地址，点击链接进入收件箱
- **收件箱**：自动每 5 秒刷新，列出收到的邮件主题和发件人，点击「查看正文」阅读详细内容
- **自动过期**：无需手动删除，超过指定时间的邮件会被后台定时任务自动清理
- **多个地址**：可以同时使用不同前缀的收件箱（例如 `abc@domain.com` 和 `xyz@domain.com`），它们完全隔离
- **多域名支持**：支持配置多个域名，邮件可发往任意配置域名的地址

## 常见问题

1. **邮件收不到怎么办？**
   - 检查 DNS MX 记录是否解析正确：`dig MX yourdomain.com`，应返回 `mail.yourdomain.com`
   - 确认服务器 25 端口可达：`telnet 你的服务器IP 25`
     大部分云服务商（阿里云、AWS Lightsail 等）默认封禁 25 端口，需提交工单申请解封
   - 查看 SMTP 服务日志，确认邮件是否被正确接收

2. **如何支持附件？**
   当前仅解析主题和纯文本/HTML 正文。如需支持附件，可引入 [enmime](https://github.com/jhillyerd/enmime) 解析 MIME，将附件保存至磁盘或对象存储，并在详情页提供下载链接。

3. **如何防止垃圾邮件？**
   - 在 SMTP 会话中加入 SPF 验证、DNSBL 查询
   - 设置单 IP 每分钟收信数量限制
   - 实施灰名单机制：临时拒绝陌生发信人，等待合法服务器重试

4. **支持多域名吗？**
   是的，已支持。将环境变量 `MAIL_DOMAIN` 设置为逗号分隔的多个域名，如 `"domain1.com,domain2.com"`。

5. **中文邮件显示乱码怎么办？**
   本系统已支持 MIME 编码解码，可正确解析 `=?UTF-8?B?...?=` 格式的中文主题和正文。如果仍有乱码，请确认发件方使用了正确的编码格式。

## 安全提醒

- **25 端口滥用**：自建 SMTP 服务器可能被扫描并尝试中继垃圾邮件，务必在代码中禁止中继（本示例已默认仅接收自己域名的邮件）
- **生产环境**：务必添加反垃圾、速率限制、连接黑白名单等措施
- **HTTPS**：Web 界面建议配合 Nginx/Caddy 反向代理并启用 HTTPS
- **不要存储敏感信息**：临时邮箱本身不安全，请勿用于接收重要账号的验证码等敏感信息

## 贡献

欢迎 Fork 并提交 Pull Request。可扩展的功能包括：

- 附件支持
- 数据库持久化（Redis / SQLite / PostgreSQL）
- 邮件搜索和过滤
- 发件人/主题黑名单
- 速率限制和反垃圾机制
- Docker 部署支持

## 许可证

**MIT License**

Enjoy temporary email freedom! 如有问题，欢迎提 Issue。