# Mapping 中间件使用说明

## 概述

Mapping 中间件提供了一套完整的中间件链，用于处理 mapping 逻辑的日志记录、监控和分片处理。

## 中间件组件

### 1. Logger (日志记录)
- **文件**: `common/logger.go`
- **功能**: 记录 mapping 处理前后的上下文日志
- **配置**: 通过环境变量 `DEBUG=true` 和 `ctx_log_config` 启用

### 2. Telemetry (监控埋点)
- **文件**: `common/telemetry.go`
- **功能**: 记录请求计数、items数量和处理耗时
- **指标**:
  - `tower.mapping.app.%s.logic.%s.req` - 请求计数
  - `tower.mapping.app.%s.logic.%s.items_len` - items数量
  - `%s.graph.%s.mapping.%s.zone.%d.time` - 处理耗时

### 3. Paginator (分片处理)
- **文件**: `common/paginator.go`
- **功能**: 将大量items分片并发处理，提高性能
- **配置**: 在config中设置 `pageSize` 参数
- **特性**:
  - 自动分片：当items数量超过pageSize时自动分片
  - 并发处理：使用errgroup进行并发处理
  - 错误聚合：收集所有分片的错误并合并返回
  - Panic恢复：自动捕获并恢复goroutine中的panic

## 使用方式

### 基本使用

中间件会自动应用到所有mapping逻辑上，无需手动配置。

```go
// 在graph配置中定义mapping节点
{
    "name": "MyMapping",
    "type": "mapping",
    "config": {
        // 可选：配置pageSize启用分片处理
        "pageSize": "100"
    }
}
```

### 启用分片处理

只需在config中添加 `pageSize` 配置即可启用Paginator中间件：

```go
config := map[string]string{
    "pageSize": "100",  // 每个分片处理100个items
}
```

**工作原理**：
1. 如果items数量 ≤ pageSize，直接处理所有items
2. 如果items数量 > pageSize，自动分片并发处理：
   - 将items分成多个大小为pageSize的分片
   - 每个分片在独立的goroutine中并发处理
   - 等待所有分片处理完成
   - 聚合所有错误并返回

### 示例

```go
// 实现一个mapping逻辑
type MyMappingLogic struct {
    // 依赖注入
}

func (m *MyMappingLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
    // 处理每个item
    for _, item := range items {
        // 业务逻辑
    }
    return nil
}
```

**不配置pageSize时**：
- 中间件链: Logger -> Telemetry -> ProcessMapping
- 所有1000个items一次性处理

**配置pageSize=100时**：
- 中间件链: Logger -> Telemetry -> Paginator -> ProcessMapping
- 1000个items分成10个分片，每个分片100个items
- 10个goroutine并发处理
- 性能提升约10倍

## 中间件链顺序

中间件按以下顺序执行（从外到内）：

```
Request
  ↓
Logger (记录开始)
  ↓
Telemetry (开始计时)
  ↓
Paginator (可选，分片处理)
  ↓
ProcessMapping (实际业务逻辑)
  ↓
Paginator (聚合结果)
  ↓
Telemetry (记录指标)
  ↓
Logger (记录结束)
  ↓
Response
```

## 注意事项

1. **Paginator的使用场景**：
   - 适用于需要处理大量items的场景
   - 每个item的处理是独立的，没有相互依赖
   - 可以并发处理以提升性能

2. **PageSize的选择**：
   - 过小：goroutine开销大，性能提升有限
   - 过大：并发度低，性能提升不明显
   - 建议：50-200之间，根据实际场景调整

3. **错误处理**：
   - Paginator会收集所有分片的错误
   - 使用errors.Join聚合多个错误
   - 即使某个分片失败，其他分片仍会继续执行

4. **并发安全**：
   - 确保ProcessMapping实现是并发安全的
   - 避免在ProcessMapping中修改共享状态
   - 如需修改items，使用适当的同步机制

## 性能优化建议

1. **合理设置pageSize**：根据items的处理复杂度和数量调整
2. **避免过度分片**：items数量较少时（<100），不建议使用分片
3. **监控指标**：通过telemetry指标观察性能表现
4. **优化业务逻辑**：在ProcessMapping中优化处理逻辑以获得更好的整体性能

