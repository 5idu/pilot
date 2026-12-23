# Pilot

[![Go Reference](https://pkg.go.dev/badge/github.com/5idu/pilot.svg)](https://pkg.go.dev/github.com/5idu/pilot)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

Pilot 是面向 Go 服务的公共工具集。写业务时常用的配置、日志、HTTP/gRPC、Redis、数据库等能力，这里做了一层封装，按需引入即可。

仓库地址：https://github.com/5idu/pilot

## 功能一览

| 想做的事 | 对应的包 | 说明 |
| --- | --- | --- |
| 读取配置 | `pkg/conf` | YAML / JSON；支持本地文件、etcd、Nacos |
| 打日志 | `pkg/xlog` | 结构化日志，可输出到终端或文件 |
| 提供 HTTP 接口 | `pkg/server/xecho` | 基于 Echo，含异常恢复、参数校验等 |
| 提供 gRPC 接口 | `pkg/server/xgrpc` | 启动 gRPC 服务并注册业务接口 |
| 调用 HTTP 接口 | `pkg/client/request` | 基于 req，统一地址、超时、重试 |
| 调用 gRPC 接口 | `pkg/client/grpc` | 创建连接，支持通过 etcd 发现服务 |
| 使用 Redis | `pkg/client/redis` | 连接与连接池；命令仍用 go-redis |
| 使用关系型数据库 | `pkg/store/xrdb` | 基于 GORM，支持 MySQL / PostgreSQL / SQL Server / SQLite |
| 使用 MongoDB | `pkg/store/xmongo` | 连接与常用操作封装 |
| 服务注册 | `pkg/registry` | 配合 `pkg/registry/etcdv3` 登记到 etcd |
| 链路追踪 / 指标 | `pkg/xtrace`、`pkg/xmetric` | OpenTelemetry 相关接入；自动初始化 exporter 需 blank import `pkg/xtrace/autoconf` |
| SSE 推送 | `pkg/sse` | 见 [SSE 说明](pkg/sse/README.md) |
| 工具 | `pkg/excel`、`pkg/util`、`pkg/bloom` | Excel、字符串、重试、并发、布隆过滤器等 |

## 环境要求

- Go `1.23.0` 及以上（`go.mod` 声明 `go 1.23.0`，toolchain `go1.24.1`）
- 用到 Redis、数据库、etcd、Nacos 时再准备对应服务；下面的 HTTP 入门示例不依赖它们

## 安装

```bash
go get github.com/5idu/pilot@latest
```

正式项目建议钉死具体 tag 或 commit，避免升级时行为突变。

## 最小 HTTP 示例

在业务项目根目录准备 `config.yaml` 和 `main.go`。

### config.yaml

```yaml
pilot:
  logger:
    default:
      level: info
      format: json
      dir: "-" # 输出到终端
  server:
    http:
      host: 127.0.0.1
      port: 9091
      enableTrace: false
      enableMetric: false

app:
  name: pilot-demo
```

`pilot` 下是公共组件配置；`app` 是业务自定义配置。入门时可先关掉追踪和指标。

### main.go

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/5idu/pilot/pkg/conf"
	"github.com/5idu/pilot/pkg/server/xecho"
	"github.com/5idu/pilot/pkg/xlog"
	"github.com/labstack/echo/v4"
	"gopkg.in/yaml.v3"
)

func main() {
	f, err := os.Open("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if err := conf.LoadFromReader(f, yaml.Unmarshal); err != nil {
		log.Fatal(err)
	}
	defer xlog.Sync()

	s, err := xecho.StdConfig("http").Build()
	if err != nil {
		xlog.Error("创建 HTTP 服务失败", xlog.FieldErr(err))
		return
	}
	defer s.Stop()

	s.GET("/hello", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "hello pilot",
			"app":     conf.GetString("app.name"),
		})
	})

	xlog.Info("HTTP 服务启动", xlog.String("addr", "127.0.0.1:9091"))
	if err := s.Serve(); err != nil {
		xlog.Error("HTTP 服务退出", xlog.FieldErr(err))
	}
}
```

### 运行

```bash
go mod tidy
go run .
```

另开终端：

```bash
curl http://127.0.0.1:9091/hello
```

预期：

```json
{"app":"pilot-demo","message":"hello pilot"}
```

本地演示可用 `Ctrl+C` 停止。正式部署时请在业务里接收退出信号，并调用 `s.GracefulStop(ctx)`。

## 接入要点

1. **先加载配置，再使用默认日志和创建组件。** `xlog` 在配置加载完成后初始化；过早调用可能空指针。
2. 多数组件用 `StdConfig("名字")`，默认前缀是 `pilot`：

| 代码 | 配置位置 |
| --- | --- |
| `xecho.StdConfig("http")` | `pilot.server.http` |
| `xgrpc.StdConfig("grpc")` | `pilot.server.grpc` |
| `redis.StdConfig("cache")` | `pilot.redis.cache` |
| `request.StdConfig("order")` | `pilot.request.order` |
| `grpc.StdConfig("order")` | `pilot.grpc.order` |
| `xrdb.StdConfig("main")` | `pilot.rdb.main` |
| `xmongo.StdConfig("main")` | `pilot.mongo.main` |

3. 常用方法：`DefaultConfig()`、`StdConfig(name)`、`Build()` / `MustBuild()`、`Singleton()` / `MustSingleton()`。不要在每次请求里新建客户端。

### Redis

```yaml
pilot:
  redis:
    cache:
      addr: 127.0.0.1:6379
      password: ""
      db: 0
      dialTimeout: 3s
      readTimeout: 1s
      writeTimeout: 1s
      enableTrace: false
      enableMetric: false
```

```go
import "github.com/5idu/pilot/pkg/client/redis"

cache := redis.StdConfig("cache").MustSingleton()
defer cache.Close()
```

命令走 go-redis；不存在的 key 会返回 `redis.ErrNotFound`。创建时会 `Ping`，连不上可能 panic。

### 数据库（MySQL 示例）

```yaml
pilot:
  rdb:
    main:
      type: mysql
      dsn: "demo:change-me@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=true&loc=Local"
      maxIdleConns: 5
      maxOpenConns: 20
      connMaxLifetime: 300s
      enableTrace: false
      enableMetric: false
```

```go
import "github.com/5idu/pilot/pkg/store/xrdb"

db := xrdb.StdConfig("main").MustSingleton()
defer db.Close()
```

客户端内嵌 `*gorm.DB`，按 GORM 使用即可。DSN 按驱动格式填写，前面不加 `mysql://`。

### 日志

```go
xlog.Info("订单创建成功", xlog.String("orderId", "12345"))
xlog.WithContext(ctx).Info("开始处理订单")
```

`dir: "-"` 输出到终端；改成目录则写文件。不要把密码、Token 等敏感数据写入日志。

### 用 `--config` 指定配置文件

```go
import (
	"github.com/5idu/pilot/pkg/flag"
	_ "github.com/5idu/pilot/pkg/conf/datasource/file"
)

if err := flag.Parse(); err != nil {
	log.Fatal(err)
}
```

```bash
go run . --config=config.yaml
go run . --config=config.yaml --watch
```

`--watch` 会更新配置数据，但已创建的 DB / Redis / 监听端口不会自动重建。etcd、Nacos 配置源见 `pkg/conf/datasource/etcdv3`、`pkg/conf/datasource/nacos`。

## 常见问题

| 问题 | 排查 |
| --- | --- |
| 找不到 `config.yaml` | 路径相对启动时的工作目录 |
| `invalid key` / 读不到组件配置 | 节点名是否与 `StdConfig` 对应，是否漏了 `pilot` 前缀 |
| `invalid data source` | 是否 blank-import 了对应数据源注册包 |
| 日志相关空指针 | 是否先成功加载配置再调用 `xlog` |
| 端口占用 | 改 `pilot.server.http.port` 或释放端口 |
| Redis / 数据库启动失败 | 地址、账号、密码、网络连通性 |
| 开了追踪/指标但无数据 | 还需配置 `pilot.trace.*` / `pilot.metric.*` 及采集端 |
| Sonic 与新版 Go 不兼容 | 使用仓库当前依赖（Sonic `v1.15.5`），或临时 `GOTOOLCHAIN=go1.24.1` |

## 开发与测试

```bash
go test ./pkg/conf
go test ./pkg/util/xstring
```

部分测试会访问本地 Redis、etcd，或运行时间较长；跑 `go test ./...` 前请确认环境。

## 许可证

本项目采用 [Apache License 2.0](LICENSE)。

Copyright 2026 5idu
