# 线程安全Map实现集合

## 概述

针对不同并发场景，我们提供了四种线程安全Map实现，每种都有其最适合的使用场景和性能特点。所有实现都经过了泛型化改造，去除了"Index"后缀，并拆分到独立的包中便于维护。

## 项目结构

```
mapIndex/
├── interfaces.go        # 通用SafeMap接口定义
├── maps_test.go        # 通用功能测试
├── maps_bench_test.go  # 性能基准测试
├── mutexMap/           # 基于RWMutex的实现
│   └── mutexMap.go
├── syncMap/            # 基于sync.Map的实现
│   └── syncMap.go
├── cowMap/             # Copy-On-Write实现
│   └── cowMap.go
├── shardedMap/         # 分片锁实现
│   └── shardedMap.go
└── README.md           # 本文档
```

## SafeMap 接口说明

所有Map实现都遵循统一的`SafeMap[K, V]`接口：

```go
type SafeMap[K comparable, V any] interface {
    Get(key K) V                    // 获取值
    GetWithExists(key K) (V, bool)  // 获取值并返回是否存在
    Set(key K, value V)             // 设置键值对
    Delete(key K)                   // 删除键
    GetAll() map[K]V               // 获取所有数据
    Clear()                        // 清空所有数据
    UpdateAll(data map[K]V)        // 🆕 全量更新数据
    Size() int                     // 获取元素数量
    Keys() []K                     // 获取所有键
    Values() []V                   // 获取所有值
    Has(key K) bool                // 检查键是否存在
    Range(fn func(key K, value V) bool) // 遍历所有元素
}
```

### 🆕 UpdateAll 方法特点

`UpdateAll(data map[K]V)` 是新增的全量更新接口，用于高效地替换Map中的所有数据：

**功能**: 将Map中的所有数据完全替换为提供的新数据
**特点**: 
- 原子操作，保证数据一致性
- 比逐个Set更高效
- 适合批量数据更新场景

**性能表现** (10,000条数据全量更新):
- **COWMap**: 282μs (最快) - 直接创建新map
- **MutexMap**: 283μs (几乎一样快) - 直接替换内部map
- **ShardedMap**: 690μs (中等) - 需要清空分片后重新分配
- **SyncMap**: 2,439μs (最慢) - 需要逐个删除后逐个添加

## 实现对比

### 1. MutexMap（通用实现）
- **位置**: `mutexMap/mutexMap.go`
- **实现方式**: `sync.RWMutex` + `map`
- **特点**: 
  - 简单可靠，易于理解和维护
  - 读写锁支持并发读取
  - 在极高并发读取时存在锁竞争
- **适用场景**: 
  - 中等并发场景（< 1000 QPS）
  - 数据量中等（< 100万条记录）
  - 对内存使用敏感的场景
  - 通用场景的默认选择

### 2. SyncMap（读多写少推荐）
- **位置**: `syncMap/syncMap.go`
- **实现方式**: Go标准库 `sync.Map`
- **特点**:
  - 读操作几乎无锁，性能优异
  - 写操作性能一般
  - Go官方针对读多写少场景的优化
- **适用场景**:
  - 读写比例 > 8:2 
  - 高并发读取场景
  - 键值变更频率较低

### 3. COWMap（极致读性能）
- **位置**: `cowMap/cowMap.go`
- **实现方式**: Copy-On-Write + `atomic.Value`
- **特点**:
  - 读操作完全无锁，性能最佳
  - 写操作需要复制整个map，性能最差
  - 内存使用较高（写时复制开销）
- **适用场景**:
  - 读写比例 > 95:5
  - 数据变更极少（配置、字典等）
  - 读性能要求极高
  - 数据量相对较小（< 10万条记录）

### 4. ShardedMap（高并发平衡方案）
- **位置**: `shardedMap/shardedMap.go`
- **实现方式**: 分片锁 + 多个独立map
- **特点**:
  - 将锁竞争分散到多个分片
  - 读写性能平衡
  - 支持配置分片数量
  - 包含高性能hash函数
- **适用场景**:
  - 读写比例 6:4 到 9:1
  - 高并发读写混合场景
  - 需要平衡读写性能
  - 大数据量场景（> 100万条记录）

## 使用方式

### 基本用法

```go
import (
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex"
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/mutexMap"
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/syncMap"
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/cowMap"
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/shardedMap"
)

// 1. 直接使用具体实现
mutexM := mutexMap.New[string, int]()
syncM := syncMap.New[string, int]()
cowM := cowMap.New[string, int]()
shardedM := shardedMap.New[string, int](16) // 16个分片

// 2. 使用统一接口
var m mapIndex.SafeMap[string, int]
switch scenario {
case "read_heavy":
    m = cowMap.New[string, int]()
case "balanced":
    m = shardedMap.New[string, int](16)
case "sync_optimized":
    m = syncMap.New[string, int]()
default:
    m = mutexMap.New[string, int]()
}

// 统一的操作接口
m.Set("key", 100)
value := m.Get("key")
exists := m.Has("key")
allData := m.GetAll()

// 🆕 全量更新数据
newData := map[string]int{
    "key1": 1,
    "key2": 2,
    "key3": 3,
}
m.UpdateAll(newData) // 高效替换所有数据
```

### 向后兼容使用

为了保持与原有代码的兼容性，我们提供了向后兼容的接口：

```go
// 原有的使用方式仍然有效
creativIndex := creativeindex.NewCreativeMutexMapIndex()
creativIndex.Set(12345, cpData)
data := creativIndex.Get(12345)

// 其他向后兼容的构造函数
mutexIdx := creativeindex.NewMutexMapIndex[string, int]()
syncIdx := creativeindex.NewSyncMapIndex[string, int]()
cowIdx := creativeindex.NewCOWMapIndex[string, int]()
shardedIdx := creativeindex.NewShardedMapIndex[string, int](16)
```

## 性能基准测试

运行所有性能测试：
```bash
cd /path/to/creativeIndex
go test -bench=. -benchmem -run=^$
```

运行特定类型的测试：
```bash
# 读性能测试
go test -bench=BenchmarkMutexMap_Read -benchmem

# 并发读测试  
go test -bench=BenchmarkSyncMap_ConcurrentRead -benchmem

# 读多写少场景测试
go test -bench=BenchmarkCOWMap_ReadHeavy -benchmem
```

### 预期性能排序

#### 单线程读性能
```
COWMap > SyncMap ≈ ShardedMap > MutexMap
```

#### 并发读性能（16协程）
```
COWMap > SyncMap > ShardedMap > MutexMap
```

#### 写性能
```
MutexMap ≈ ShardedMap > SyncMap >> COWMap
```

#### 内存使用
```
MutexMap ≈ ShardedMap < SyncMap << COWMap
```

## 选择指南

### 快速决策表

| 读写比例 | 并发度 | 数据量 | 推荐实现 | 原因 |
|---------|-------|--------|----------|------|
| > 95:5 | 高 | < 10万 | COWMap | 读性能最佳 |
| > 90:10 | 高 | 任意 | SyncMap | 读多写少优化 |
| 80:20 - 90:10 | 中高 | > 10万 | ShardedMap | 平衡性能 |
| < 80:20 | 中 | 任意 | MutexMap | 通用可靠 |

### 详细选择考虑

1. **MutexMap**: 默认选择，简单可靠
2. **SyncMap**: 读多写少场景，Go官方优化
3. **COWMap**: 配置数据、字典等极少变更的场景
4. **ShardedMap**: 大数据量、高并发场景

## 配置建议

### ShardedMap 分片数量
```go
import "runtime"

// 推荐配置
cpuCount := runtime.NumCPU()
shardCount := cpuCount * 2  // 通常为CPU核心数的2-4倍
shardedM := shardedMap.New[K, V](shardCount)
```

### COWMap 使用注意事项
```go
// ✅ 适合的使用模式：配置数据
configMap := cowMap.New[string, Config]()

// 初始化阶段批量写入
for key, config := range configs {
    configMap.Set(key, config)
}

// 运行时主要读取
config := configMap.Get("feature_flag")

// ❌ 不适合的使用模式：频繁写入
// 每次写入都会复制整个map，性能很差
```

## 监控建议

在生产环境中，建议监控以下指标：

1. **QPS**: 读写操作每秒次数
2. **延迟**: P50/P95/P99读写延迟
3. **内存使用**: 特别关注COWMap的内存增长
4. **GC压力**: COWMap可能产生更多GC压力
5. **锁竞争**: ShardedMap的分片负载均衡

## 迁移指南

从原有实现迁移到新的结构：

### 1. 评估现有使用场景
- 确定读写比例
- 测量当前性能指标
- 识别性能瓶颈

### 2. 选择合适实现
根据上述选择指南确定最适合的实现

### 3. 渐进式迁移
```go
// 方式一：使用向后兼容接口，无需修改代码
// 原代码保持不变，底层实现自动升级

// 方式二：逐步替换为新接口
// 将具体类型替换为SafeMap接口
var cache creativeindex.SafeMap[int64, Data]
cache = syncMap.New[int64, Data]()  // 选择合适的实现
```

### 4. 性能验证
- 进行A/B测试
- 监控关键性能指标
- 确认性能提升效果

## 最佳实践

1. **默认选择**: 优先使用MutexMap，性能足够且稳定可靠
2. **读多写少**: 读写比例 > 8:2时考虑SyncMap
3. **极致读性能**: 配置类数据使用COWMap
4. **高并发**: 大数据量、高并发场景使用ShardedMap
5. **接口编程**: 使用SafeMap接口而非具体类型，便于后续优化替换
6. **性能测试**: 在真实负载下进行性能测试，而非仅凭理论分析
7. **监控验证**: 部署后持续监控，确认性能改善效果

### UpdateAll 使用建议

**何时使用 UpdateAll**:
- 🎯 **批量数据刷新**: 从数据库或缓存重新加载全量数据
- 🎯 **配置更新**: 应用配置发生变化时的全量替换  
- 🎯 **定时数据同步**: 定期同步外部数据源
- 🎯 **内存缓存重建**: 缓存失效后的批量重建

**性能选择建议**:
- **COWMap + UpdateAll**: 最佳组合，适合配置数据的全量更新
- **MutexMap + UpdateAll**: 通用场景，性能优异
- **避免 SyncMap + UpdateAll**: 在频繁全量更新场景下性能较差

**使用示例**:
```go
// 配置更新场景 - 推荐使用COWMap
configMap := cowMap.New[string, Config]()
newConfigs := loadConfigsFromDB()
configMap.UpdateAll(newConfigs) // 高效原子替换

// 缓存重建场景 - 推荐使用MutexMap  
cacheMap := mutexMap.New[int64, CacheItem]()
freshData := fetchFromRemote()
cacheMap.UpdateAll(freshData) // 批量更新缓存
```

## 版本历史

- v2.1.0: 新增UpdateAll全量更新接口，支持高效批量数据替换
- v2.0.0: 重构为独立包结构，删除"Index"命名，添加泛型支持
- v1.0.0: 原始MutexMapIndex实现
