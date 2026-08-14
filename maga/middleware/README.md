# Maga Middleware 中间件系统

## 概述

Maga Middleware 是一套基于责任链模式（Chain of Responsibility）的中间件系统，为六大逻辑接口（User、Recall、Merge、Split、Filter、Mapping）提供统一的横切关注点处理，包括日志记录、监控埋点、链路追踪、分片处理等功能。

## 目录结构

```
middleware/
├── middleware.go           # 中间件通用接口定义
├── user/                   # User 中间件
│   ├── user.go            # Parent Logic 实现
│   └── common/            # 通用中间件
│       ├── logger.go      # 日志中间件
│       └── telemetry.go   # 监控中间件
├── recall/                 # Recall 中间件
│   ├── recall.go
│   └── common/
├── filter/                 # Filter 中间件
│   ├── filter.go
│   ├── common/            # 通用中间件
│   ├── zplus/             # Zplus专用中间件
│   └── plutus/            # Plutus专用中间件
├── merge/                  # Merge 中间件
├── split/                  # Split 中间件
└── mapping/                # Mapping 中间件
    ├── mapping.go
    └── common/
        ├── logger.go
        ├── telemetry.go
        └── paginator.go   # 分片中间件
```

## 核心概念

### 1. 中间件链（Middleware Chain）

中间件采用责任链模式，多个中间件可以按顺序组合，每个中间件处理完后调用下一个中间件：

```
Request
  ↓
Middleware1 (Logger)
  ↓
Middleware2 (Telemetry)
  ↓
Middleware3 (Paginator)
  ↓
Business Logic (ProcessXXX)
  ↓
Middleware3 (Paginator)
  ↓
Middleware2 (Telemetry)
  ↓
Middleware1 (Logger)
  ↓
Response
```

### 2. 业务线隔离（Business Line Isolation）

中间件系统支持多业务线（Zplus、Plutus、ADX）独立配置不同的中间件链：

- **Zplus**: 可以有专用的链路追踪、特殊监控
- **Plutus**: 可以有专用的统计埋点
- **ADX**: 可以有独立的处理逻辑
- **Default**: 通用处理逻辑

### 3. 统一接口规范

所有中间件都遵循统一的接口规范：

```go
type XXXChild interface {
    GenXXXFunc(next XXXFunc) XXXFunc
}
```

## 实现方法

### 步骤1: 定义中间件接口

为每个逻辑类型定义专用的中间件接口和函数类型：

```go
// 以 User 为例
package user

// UserChild 中间件接口
type UserChild interface {
    GenUserFunc(next UserFunc) UserFunc
}

// UserFunc 业务逻辑函数类型
type UserFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error
```

### 步骤2: 实现 Parent Logic

Parent Logic 负责组装中间件链和业务线路由：

```go
type UserParentLogic struct {
    *model.FrameUserLogic
    zplusChild   UserFunc    // Zplus业务线中间件链
    plutusChild  UserFunc    // Plutus业务线中间件链
    adxChild     UserFunc    // ADX业务线中间件链
    defaultChild UserFunc    // 默认中间件链
}

func NewUserParentLogic(name string, config map[string]string, process any) (any, error) {
    var u maga.User = process.(maga.User)

    // 1. 定义通用中间件
    commonChildren := []UserChild{
        common.NewLogger(name), 
        common.NewTelemetry(name, config),
    }

    // 2. 构建中间件链（从后向前包装）
    var defaultUserFunc UserFunc = u.ProcessUser
    for _, child := range commonChildren {
        defaultUserFunc = child.GenUserFunc(defaultUserFunc)
    }

    // 3. 创建 Parent Logic
    res := &UserParentLogic{
        FrameUserLogic: model.NewFrameUserLogic(name, config),
        zplusChild:     defaultUserFunc,
        plutusChild:    defaultUserFunc,
        adxChild:       defaultUserFunc,
        defaultChild:   defaultUserFunc,
    }
    res.UserFunc = res.parent

    return res, nil
}

// parent 根据业务线类型路由到对应的中间件链
func (u *UserParentLogic) parent(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
    switch requestCtx.GetBizContext().Pandora.(type) {
    case *zplusContext.Context:
        return u.zplusChild(ctx, requestCtx, user)
    case *plutusContext.Context:
        return u.plutusChild(ctx, requestCtx, user)
    case *adxContext.Context:
        return u.adxChild(ctx, requestCtx, user)
    }
    return u.defaultChild(ctx, requestCtx, user)
}
```

### 步骤3: 实现具体中间件

每个中间件都实现对应的 `GenXXXFunc` 方法：

```go
package common

type Logger struct {
    enabled      bool
    name         string
    ctxLogConfig string
}

func NewLogger(name string) *Logger {
    return &Logger{
        enabled:      os.Getenv("DEBUG") == "true",
        name:         name,
        ctxLogConfig: os.Getenv("ctx_log_config"),
    }
}

// GenUserFunc 实现 UserChild 接口
func (l *Logger) GenUserFunc(next UserFunc) UserFunc {
    return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
        if !l.enabled {
            return next(ctx, requestCtx, user)
        }

        // 前置处理
        logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)
        logger.CtxLogBefore(nil, requestCtx, user)
        
        // 调用下一个中间件
        err := next(ctx, requestCtx, user)
        
        // 后置处理
        logger.CtxLogAfter(nil, requestCtx, user)
        
        return err
    }
}
```

## 使用示例

### 示例1: 基础使用

```go
// 算子实现 User 接口
type MyUserLogic struct {
    DB *redis.KV `inject:"UserDB"`
}

func (m *MyUserLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
    // 业务逻辑
    return nil
}

// 中间件会自动应用，无需手动配置
```

**执行流程**:
```
Logger.Before → Telemetry.Start → ProcessUser → Telemetry.End → Logger.After
```

### 示例2: 业务线专用中间件

为 Zplus 业务线添加专用的链路追踪：

```go
func NewFilterParentLogic(name string, config map[string]string, process any) (any, error) {
    var c maga.Filter = process.(maga.Filter)

    // 通用中间件
    commonChildren := []FilterChild{
        common.NewTelemetryFilter(name, config), 
        common.NewLogger(name),
    }
    
    // Zplus专用中间件链
    zplusChildren := []FilterChild{
        zplus.NewTelemetryFilter(name, config),  // Zplus专用监控
        zplus.NewTracer(name, config),            // Zplus专用链路追踪
    }
    zplusChildren = append(zplusChildren, commonChildren...)

    // Plutus专用中间件链
    plutusChildren := []FilterChild{
        plutus.NewTelemetryFilter(name, config),  // Plutus专用监控
    }
    plutusChildren = append(plutusChildren, commonChildren...)

    // 构建不同的中间件链
    var zplusFinalFunc FilterFunc = c.ProcessFilter
    for _, child := range zplusChildren {
        zplusFinalFunc = child.GenFilterFunc(zplusFinalFunc)
    }

    var plutusFinalFunc FilterFunc = c.ProcessFilter
    for _, child := range plutusChildren {
        plutusFinalFunc = child.GenFilterFunc(plutusFinalFunc)
    }

    res := &FilterParentLogic{
        FrameFilterLogic: model.NewFrameFilterLogic(name, config),
        zplusChild:       zplusFinalFunc,
        plutusChild:      plutusFinalFunc,
        adxChild:         defaultFinalFunc,
        defaultChild:     defaultFinalFunc,
    }
    res.FilterFunc = res.parent

    return res, nil
}
```

**执行流程**:
- **Zplus请求**: Tracer → ZplusTelemetry → CommonTelemetry → Logger → ProcessFilter
- **Plutus请求**: PlutusTelemetry → CommonTelemetry → Logger → ProcessFilter

### 示例3: 配置化中间件（Paginator）

Mapping 的 Paginator 中间件支持通过配置启用：

```yaml
# graph 配置
mapping:
  - name: PredictLogic
    type: mapping
    config:
      pageSize: "100"  # 启用分片，每批处理100个items
```

```go
func NewMappingParentLogic(name string, config map[string]string, process any) (any, error) {
    var m maga.Mapping = process.(maga.Mapping)

    // 基础中间件
    commonChildren := []MappingChild{
        common.NewPaginator(name, config),      // 可选的分片中间件
        common.NewLogger(name), 
        common.NewTelemetry(name, config),
    }

    var defaultMappingFunc MappingFunc = m.ProcessMapping
    for _, child := range commonChildren {
        defaultMappingFunc = child.GenMappingFunc(defaultMappingFunc)
    }

    // ...
}
```

当配置了 `pageSize` 时，1000个items会被分成10批，每批100个并发处理。

### 示例4: 自定义中间件

创建一个自定义的性能监控中间件：

```go
package custom

import (
    "context"
    "time"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    "git.in.zhihu.com/go/base/telemetry/log"
)

type PerformanceMonitor struct {
    name      string
    threshold time.Duration
}

func NewPerformanceMonitor(name string, threshold time.Duration) *PerformanceMonitor {
    return &PerformanceMonitor{
        name:      name,
        threshold: threshold,
    }
}

// 实现 RecallChild 接口
func (p *PerformanceMonitor) GenRecallFunc(next RecallFunc) RecallFunc {
    return func(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
        start := time.Now()
        
        // 调用下一个中间件
        result, err := next(ctx, reqContext, user)
        
        // 性能检查
        elapsed := time.Since(start)
        if elapsed > p.threshold {
            log.Warnf(ctx, "[%s] Performance warning: took %v (threshold: %v)", 
                p.name, elapsed, p.threshold)
        }
        
        return result, err
    }
}
```

使用自定义中间件：

```go
commonChildren := []RecallChild{
    custom.NewPerformanceMonitor(name, 100*time.Millisecond),  // 性能监控
    common.NewLogger(name),
    common.NewTelemetry(name, config),
}
```

## 内置中间件说明

### 1. Logger（日志中间件）

- **位置**: `*/common/logger.go`
- **功能**: 记录处理前后的上下文日志
- **启用**: 环境变量 `DEBUG=true` 和 `ctx_log_config`
- **适用**: 所有逻辑类型

### 2. Telemetry（监控中间件）

- **位置**: `*/common/telemetry.go`
- **功能**: 记录请求计数、处理耗时、数据量等指标
- **启用**: 自动启用
- **适用**: 所有逻辑类型

### 3. Paginator（分片中间件）

- **位置**: `mapping/common/paginator.go`
- **功能**: 将大量items分片并发处理
- **配置**: `pageSize` 配置项
- **适用**: Mapping 类型

### 4. Tracer（链路追踪）

- **位置**: `filter/zplus/tracer.go`
- **功能**: Zplus业务线的链路追踪
- **启用**: 自动启用
- **适用**: Zplus Filter

### 5. 业务线专用 Telemetry

- **Zplus**: `filter/zplus/telemetry.go`
- **Plutus**: `filter/plutus/telemetry.go`
- **功能**: 业务线特定的监控指标
- **启用**: 自动启用

## 注意事项

### 1. 中间件顺序很重要

中间件的执行顺序遵循 **后进先出（LIFO）** 原则：

```go
// 构建顺序
commonChildren := []UserChild{
    common.NewLogger(name),           // 第一个添加
    common.NewTelemetry(name, config), // 第二个添加
}

// 实际执行顺序
// 请求: Telemetry → Logger → Business Logic
// 响应: Business Logic → Logger → Telemetry
```

**原因**: 中间件链是从后向前包装的：
```go
func1 := business.ProcessUser
func2 := logger.GenUserFunc(func1)      // logger包装business
func3 := telemetry.GenUserFunc(func2)   // telemetry包装logger
```

**最佳实践**:
- 日志中间件应该在最外层（最后添加）
- 监控中间件在日志之前（倒数第二添加）
- 业务特定中间件在最内层（最先添加）

### 2. 错误处理

中间件应该正确处理和传递错误：

```go
func (m *MyMiddleware) GenUserFunc(next UserFunc) UserFunc {
    return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
        // 前置处理
        if err := m.beforeProcess(); err != nil {
            return err  // 返回错误，中断处理链
        }
        
        // 调用下一个中间件
        err := next(ctx, requestCtx, user)
        
        // 后置处理（即使有错误也要执行）
        m.afterProcess()
        
        return err  // 传递错误
    }
}
```

### 3. 并发安全

中间件可能在并发环境中执行，注意线程安全：

```go
type MyMiddleware struct {
    counter int64  // 使用 atomic 操作
}

func (m *MyMiddleware) GenRecallFunc(next RecallFunc) RecallFunc {
    return func(...) {
        // 使用 atomic 进行并发安全的计数
        atomic.AddInt64(&m.counter, 1)
        
        // ...
    }
}
```

### 4. 性能考虑

中间件会增加处理开销，应注意性能：

- **避免重复计算**: 缓存可重用的结果
- **延迟初始化**: 只在需要时初始化资源
- **异步处理**: 非关键路径的操作可以异步执行

```go
func (t *Telemetry) GenFilterFunc(next FilterFunc) FilterFunc {
    return func(...) {
        // 前置处理尽量轻量
        now := time.Now()
        
        result, err := next(...)
        
        // 后置处理，非关键操作异步执行
        go t.asyncReport(time.Since(now))
        
        return result, err
    }
}
```

### 5. 配置管理

中间件配置应该从 config 参数获取：

```go
func NewMyMiddleware(name string, config map[string]string) *MyMiddleware {
    // 从 config 读取配置
    threshold := 100
    if str, ok := config["threshold"]; ok {
        if num, err := strconv.Atoi(str); err == nil {
            threshold = num
        }
    }
    
    return &MyMiddleware{
        name:      name,
        threshold: threshold,
    }
}
```

### 6. 业务线隔离

为不同业务线配置中间件时要注意：

- **不要共享可变状态**: 每个业务线应该有独立的中间件实例
- **配置独立**: 业务线特定的配置应该独立管理
- **测试隔离**: 确保业务线之间不相互影响

```go
// ❌ 错误：共享同一个中间件实例
middleware := common.NewTelemetry(name, config)
zplusChild := middleware.GenFilterFunc(c.ProcessFilter)
plutusChild := middleware.GenFilterFunc(c.ProcessFilter)  // 可能导致状态污染

// ✅ 正确：每个业务线独立创建
zplusMiddleware := common.NewTelemetry(name, zplusConfig)
zplusChild := zplusMiddleware.GenFilterFunc(c.ProcessFilter)

plutusMiddleware := common.NewTelemetry(name, plutusConfig)
plutusChild := plutusMiddleware.GenFilterFunc(c.ProcessFilter)
```

### 7. 环境变量依赖

某些中间件依赖环境变量（如Logger的DEBUG），部署时要注意：

```bash
# 开发环境启用详细日志
export DEBUG=true
export ctx_log_config='{"need_log_logics":["RecallLogic","FilterLogic"]}'

# 生产环境关闭调试日志
export DEBUG=false
```

### 8. 兼容性

添加新中间件时要考虑兼容性：

- **向后兼容**: 新中间件不应该破坏现有功能
- **可选启用**: 使用配置控制是否启用
- **降级处理**: 中间件失败时应该有降级方案

```go
func (p *Paginator) GenMappingFunc(next MappingFunc) MappingFunc {
    return func(...) {
        // 如果pageSize未配置，直接调用next，保持向后兼容
        if p.pageSize <= 0 {
            return next(ctx, requestCtx, user, items)
        }
        
        // 分片处理
        return p.paginateProcess(ctx, requestCtx, user, items, next)
    }
}
```

## 最佳实践

### 1. 单一职责

每个中间件只负责一个关注点：

- ✅ Logger: 只负责日志
- ✅ Telemetry: 只负责监控
- ✅ Paginator: 只负责分片

### 2. 可测试性

编写可测试的中间件：

```go
func TestLogger(t *testing.T) {
    logger := common.NewLogger("test")
    
    var called bool
    next := func(...) error {
        called = true
        return nil
    }
    
    wrapped := logger.GenUserFunc(next)
    err := wrapped(ctx, requestCtx, user)
    
    assert.NoError(t, err)
    assert.True(t, called)
}
```

### 3. 文档完整

每个中间件都应该有清晰的文档：
- 功能说明
- 配置参数
- 使用示例
- 注意事项

### 4. 监控指标

为中间件添加监控指标，便于观察：

```go
statsd.Increment("middleware.logger.called")
statsd.Timing("middleware.telemetry.duration", elapsed)
statsd.Gauge("middleware.paginator.batch_size", batchSize)
```

## 扩展指南

### 添加新的中间件类型

要为新的逻辑类型（如Sort）添加中间件支持：

1. **创建目录结构**:
```
middleware/
└── sort/
    ├── sort.go
    └── common/
        ├── logger.go
        └── telemetry.go
```

2. **定义接口**:
```go
type SortChild interface {
    GenSortFunc(next SortFunc) SortFunc
}

type SortFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
```

3. **实现 Parent Logic**:
```go
func NewSortParentLogic(name string, config map[string]string, process any) (any, error) {
    // 参考其他中间件的实现
}
```

4. **实现通用中间件**: Logger, Telemetry 等

## 参考文档

- [Filter 中间件详细说明](./filter/README.md)
- [Mapping 中间件详细说明](./mapping/README.md)
- [Plutus Filter 中间件说明](./filter/plutus/README.md)
- [Maga Logics 接口文档](../LOGICS_README.md)

## 总结

Maga Middleware 系统通过责任链模式提供了灵活、可扩展的横切关注点处理能力。正确使用中间件可以：

- ✅ 统一处理日志、监控等通用功能
- ✅ 实现业务线隔离和差异化处理
- ✅ 提升代码复用性和可维护性
- ✅ 简化业务逻辑，关注核心功能

在开发新算子时，无需关心中间件的细节，框架会自动应用合适的中间件链。如需扩展功能，只需实现对应的中间件接口即可。

