# CtxLogger - 简化的上下文日志记录组件

CtxLogger 是一个简化的无状态日志记录组件，用于记录算子执行过程中 Item、Context 和 User 数据。每次调用时传入配置JSON字符串和输出文件路径，使用原始的 `ctxlog.CtxLog` 结构格式。

## 特性

- **无状态设计**: 每次调用都是独立的，无需初始化和状态管理
- **简单的异步写入**: 使用简单的 goroutine 异步写入文件，不使用复杂的任务队列
- **原生配置格式**: 直接使用 `ctxlog.CtxLog` 结构作为配置格式
- **字段路径访问**: 支持嵌套字段路径，如 `DeviceInfo.Platform`
- **类型安全**: 支持多种字段类型（string、int、float、bool、object）

## 快速开始

### 基本用法

```go
package main

import (
    "git.in.zhihu.com/ad-engine/tower/maga/util/ctxlogger"
    "git.in.zhihu.com/ad-engine/tower/maga/model/item"
    "git.in.zhihu.com/ad-engine/tower/maga/model/context"
    "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

func main() {
    // 1. 准备配置JSON字符串（使用原始ctxlog.CtxLog结构）
    configJSON := `{
        "ID": "",
        "LogicCtxLogs": {
            "ranking": {
                "ItemCtxLogs": [
                    {
                        "RootAlias": "item",
                        "Fields": [
                            {
                                "Name": "ad_id",
                                "Path": "AdID",
                                "PackageType": "int64",
                                "Type": "int",
                                "Value": ""
                            },
                            {
                                "Name": "bid_price",
                                "Path": "BidPrice",
                                "PackageType": "float64",
                                "Type": "float",
                                "Value": ""
                            }
                        ]
                    }
                ],
                "UserCtxLog": {
                    "RootAlias": "user",
                    "Fields": [
                        {
                            "Name": "user_track_id",
                            "Path": "UserTrackID",
                            "PackageType": "string",
                            "Type": "string",
                            "Value": ""
                        }
                    ]
                },
                "RequestCtxLog": {
                    "RootAlias": "context",
                    "Fields": [
                        {
                            "Name": "zone_id",
                            "Path": "ZoneID",
                            "PackageType": "int64",
                            "Type": "int",
                            "Value": ""
                        }
                    ]
                }
            }
        }
    }`

    // 2. 准备数据
    var items []*item.Item
    var ctx *context.Context
    var usr *user.User

    // 3. 直接调用日志记录函数
    ctxlogger.LogToFile("ranking", items, ctx, usr, configJSON, "./logs/ctx.log")
}
```

### 在算子中使用

```go
// 在排序算子中记录日志
func RankingLogic(items []*item.Item, ctx *context.Context, usr *user.User) {
    // 执行排序逻辑...
    
    // 记录日志
    configJSON := getRankingLogConfig() // 获取配置
    ctxlogger.LogToFile("ranking", items, ctx, usr, configJSON, "./logs/ranking.log")
}

// 在过滤算子中记录日志  
func FilteringLogic(items []*item.Item, ctx *context.Context, usr *user.User) {
    // 执行过滤逻辑...
    
    // 记录日志
    configJSON := getFilteringLogConfig() // 获取配置
    ctxlogger.LogToFile("filtering", items, ctx, usr, configJSON, "./logs/filtering.log")
}
```

## 配置格式

配置使用原始的 `ctxlog.CtxLog` 结构，JSON 格式如下：

```json
{
  "ID": "",
  "LogicCtxLogs": {
    "算子名称": {
      "ItemCtxLogs": [
        {
          "RootAlias": "item",
          "Fields": [
            {
              "Name": "字段显示名称",
              "Path": "字段路径（如AdID或DeviceInfo.Platform）",
              "PackageType": "字段类型（如int64）",
              "Type": "字段类型标识（int/string/float/bool/object）",
              "Value": ""
            }
          ]
        }
      ],
      "UserCtxLog": {
        "RootAlias": "user",
        "Fields": [...]
      },
      "RequestCtxLog": {
        "RootAlias": "context", 
        "Fields": [...]
      }
    }
  }
}
```

### 字段类型

- `"int"`: 整数类型 
- `"string"`: 字符串类型
- `"float"`: 浮点数类型
- `"bool"`: 布尔类型
- `"object"`: 复杂对象，会序列化为 JSON

### 字段路径

支持嵌套访问，例如：
- `"AdID"` - 直接字段访问
- `"DeviceInfo.Platform"` - 嵌套字段访问
- `"PrivacySettings.IsEnabled"` - 多层嵌套访问

## 输出格式

日志以 JSON 格式输出，每行一条记录：

```json
{
  "ID": "1640995200000000000_1640995200",
  "LogicCtxLogs": {
    "ranking": {
      "ItemCtxLogs": [
        {
          "RootAlias": "item",
          "Fields": [
            {
              "Name": "ad_id",
              "Path": "AdID",
              "PackageType": "int64", 
              "Type": "int",
              "Value": "12345"
            }
          ]
        }
      ],
      "UserCtxLog": {
        "RootAlias": "user",
        "Fields": [
          {
            "Name": "user_track_id",
            "Path": "UserTrackID",
            "PackageType": "string",
            "Type": "string", 
            "Value": "track_123"
          }
        ]
      },
      "RequestCtxLog": {
        "RootAlias": "context",
        "Fields": [
          {
            "Name": "zone_id",
            "Path": "ZoneID",
            "PackageType": "int64",
            "Type": "int",
            "Value": "9999"
          }
        ]
      }
    }
  }
}
```

## API

### LogToFile

```go
func LogToFile(logicName string, items []*item.Item, ctx *context.Context, usr *user.User, configJSON, outputFile string)
```

**参数:**
- `logicName`: 算子名称，必须在配置中存在
- `items`: Item 切片
- `ctx`: Context 指针，可以为 nil
- `usr`: User 指针，可以为 nil  
- `configJSON`: 配置 JSON 字符串
- `outputFile`: 输出文件路径

**特性:**
- 无状态，每次调用都是独立的
- 异步写入，不阻塞主流程
- 自动创建输出目录
- 如果算子名称在配置中不存在，会静默跳过

### ParseConfig

```go
func ParseConfig(configJSON string) (*ctxlog.CtxLog, error)
```

**参数:**
- `configJSON`: 配置 JSON 字符串

**返回:**
- `*ctxlog.CtxLog`: 解析后的配置对象
- `error`: 解析错误

## 完整示例

```go
package main

import (
    "git.in.zhihu.com/ad-engine/tower/maga/util/ctxlogger"
    "git.in.zhihu.com/ad-engine/tower/maga/model/item"
    "git.in.zhihu.com/ad-engine/tower/maga/model/context"
    "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

func main() {
    // 配置多个算子
    configJSON := `{
        "ID": "",
        "LogicCtxLogs": {
            "ranking": {
                "ItemCtxLogs": [
                    {
                        "RootAlias": "item",
                        "Fields": [
                            {
                                "Name": "ad_id",
                                "Path": "AdID",
                                "PackageType": "int64",
                                "Type": "int",
                                "Value": ""
                            }
                        ]
                    }
                ]
            },
            "filtering": {
                "ItemCtxLogs": [
                    {
                        "RootAlias": "item",
                        "Fields": [
                            {
                                "Name": "bid_type", 
                                "Path": "BidType",
                                "PackageType": "int64",
                                "Type": "int",
                                "Value": ""
                            }
                        ]
                    }
                ]
            }
        }
    }`

    // 模拟数据
    items := []*item.Item{
        {AdID: 12345, BidType: 1},
    }
    
    // 记录不同算子的日志
    ctxlogger.LogToFile("ranking", items, nil, nil, configJSON, "./logs/app.log")
    ctxlogger.LogToFile("filtering", items, nil, nil, configJSON, "./logs/app.log")
}
```

## 性能和注意事项

1. **异步写入**: 使用简单的 goroutine 异步写入，不会阻塞主流程
2. **无状态**: 每次调用都是独立的，没有状态管理开销
3. **反射性能**: 字段提取使用反射，有一定性能开销
4. **文件并发**: 多个 goroutine 可能同时写入同一文件，但 OS 通常能处理这种情况
5. **错误处理**: 错误会打印到标准输出，不会中断程序执行
6. **配置验证**: 建议在使用前验证配置 JSON 的正确性

## 迁移指南

从之前的有状态版本迁移：

**之前:**
```go
// 初始化
ctxlogger.InitGlobalLogger("config.json")
defer ctxlogger.CloseGlobalLogger()

// 使用
ctxlogger.LogWithGlobalLogger("ranking", items, ctx, usr)
```

**现在:**
```go
// 直接使用，无需初始化
configJSON := `{...}` // 配置字符串
ctxlogger.LogToFile("ranking", items, ctx, usr, configJSON, "./logs/ctx.log")
``` 