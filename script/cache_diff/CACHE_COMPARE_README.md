# 缓存差异对比脚本

## 概述

这个脚本用于对比 `ContentCPKV` 和 `IndexLoader` 两个缓存的差异，帮助识别数据不一致的问题。

## 文件说明

- `compare_cache.go`: 主要的对比脚本，包含所有核心功能

## 核心功能

### 1. CacheDiffer 结构体
- 主要的对比器，包含两个缓存实例
- 提供完整的对比功能

### 2. 主要方法

#### CompareCaches
```go
func (cd *CacheDiffer) CompareCaches(ctx context.Context) ([]DiffResult, error)
```
- 对比两个缓存的所有数据
- 返回差异结果列表

#### CompareCreativePromotion
```go
func (cd *CacheDiffer) CompareCreativePromotion(contentKey model.FrameUniqueID, cp1, cp2 *promotion.CreativePromotion) []DiffResult
```
- 对比单个 CreativePromotion 的差异

#### PrintDiffs
```go
func (cd *CacheDiffer) PrintDiffs(diffs []DiffResult)
```
- 打印详细的差异信息

## 使用方法

### 方法一：在服务中集成

在 zplus-search 服务中添加 HTTP 接口：

```go
// 在服务的HTTP路由中添加
func (s *SearchService) CompareCacheHandler(c *gin.Context) {
    // 从依赖注入获取实例
    contentCPKV := s.getContentCPKV() // 根据实际获取方式调整
    indexLoader := s.getIndexLoader() // 根据实际获取方式调整
    
    differ := NewCacheDiffer(contentCPKV, indexLoader)
    diffs, err := differ.CompareCaches(c.Request.Context())
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    
    // 返回差异统计
    stats := calculateStats(diffs)
    c.JSON(200, gin.H{
        "total_diffs": len(diffs),
        "statistics": stats,
        "diffs": diffs, // 可选：返回详细差异
    })
}
```

调用方式：
```bash
GET /admin/compare-cache
```

### 方法二：作为独立程序运行

```go
package main

import (
    "context"
    "log"
    // ... 其他导入
)

func main() {
    // 初始化配置和依赖注入
    config, err := loadConfig("auto_config/zplus-search/service/service.yaml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }
    
    registryCenter := register.NewMetaRegistry()
    if err := registryCenter.RegistryResource(config); err != nil {
        log.Fatalf("Failed to registry resource: %v", err)
    }
    
    // 获取缓存实例
    contentCPKV, _ := registryCenter.GetResource("contentCPKV")
    indexLoader, _ := registryCenter.GetResource("index")
    
    // 执行对比
    differ := NewCacheDiffer(
        contentCPKV.(*contentcpdb.ContentCPKV),
        indexLoader.(*indexdb.IndexLoader),
    )
    
    ctx := context.Background()
    diffs, err := differ.CompareCaches(ctx)
    if err != nil {
        log.Fatalf("Compare failed: %v", err)
    }
    
    differ.PrintDiffs(diffs)
}
```

## 返回结果说明

### DiffResult 结构
```go
type DiffResult struct {
    ContentKey     model.FrameUniqueID  // 内容唯一标识
    CreativeID     string               // 创意ID
    FieldName      string               // 差异字段名
    ContentCPValue interface{}          // ContentCPKV中的值
    IndexValue     interface{}          // IndexLoader中的值
}
```

### 统计信息

API 返回的统计信息包括：
- `status`: "identical" 或 "different"
- `total_diffs`: 总差异数量
- `field_counts`: 各字段的差异统计
- `affected_content_keys`: 受影响的内容数量
- `affected_creative_ids`: 受影响的创意数量
- `top_different_fields`: 差异最多的前10个字段

## 对比逻辑

1. **获取数据**: 从 ContentCPKV 获取所有 ContentKey 及其对应的 CreativePromotion 列表
2. **逐一对比**: 对每个 ContentKey，从 IndexLoader 获取对应数据进行对比
3. **结构对比**: 使用反射深度对比 Creative 和 Promotion 结构体的所有字段
4. **差异记录**: 记录所有发现的差异，包括字段级别的不同

## 性能考虑

- 对比过程可能比较耗时，建议在低峰期执行
- 如果数据量很大，可以考虑分批对比
- 建议为 HTTP 接口设置合理的超时时间

## 故障排查

### 常见问题

1. **依赖注入失败**
   - 检查资源是否正确配置
   - 确认服务启动时依赖注入是否成功

2. **内存使用过高**
   - 数据量过大时考虑分批处理
   - 适当调整对比粒度

3. **执行超时**
   - 增加 context 超时时间
   - 考虑异步执行大数据量对比

## 扩展功能

可以考虑添加的功能：
- 支持指定 ContentKey 范围进行部分对比
- 添加对比结果的持久化存储
- 支持定时自动对比
- 添加邮件或钉钉通知
- 支持对比结果的可视化展示

## 注意事项

1. 确保两个缓存都已正确初始化
2. 对比过程中避免缓存数据发生变更
3. 大数据量对比时注意监控内存使用
4. 建议在测试环境先验证脚本功能
