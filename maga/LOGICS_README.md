# Maga Logics 接口使用文档

本文档说明 `tower/maga/logics.go` 中定义的所有接口的用法和示例。

## 目录

- [Load 接口](#load-接口)
- [User 接口](#user-接口)
- [Recall 接口](#recall-接口)
- [Merge 接口](#merge-接口)
- [Split 接口](#split-接口)
- [Filter 接口](#filter-接口)
- [Mapping 接口](#mapping-接口)

---

## Load 接口

**说明：** 可选接口，用于算子初始化场景。在算子需要预加载数据、建立连接或初始化资源时使用。

**接口定义：**
```go
type Load interface {
    Load(ctx context.Context, name string, config map[string]string) error
}
```

**参数说明：**
- `ctx`: 上下文对象，用于控制超时和传递请求级别的数据
- `name`: 算子名称，与配置中的 name 字段对应
- `config`: 算子配置，包含算子初始化所需的所有配置参数

**使用示例：**
```go
package example

import (
    "context"
    "fmt"
    "strconv"
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexredisdb"
)

type MyLogic struct {
    IndexDB *indexredisdb.RedisKV `inject:"IndexDB"`
    
    // 可以在Load中从config初始化的字段
    data      map[int64]string
}

// 实现 Load 接口
func (l *MyLogic) Load(ctx context.Context, name string, config map[string]string) error {
    
    //  在初始化时加载索引数据
    data, err := l.IndexDB.Load(ctx)
    if err != nil {
        return fmt.Errorf("load index data failed for %s: %w", name, err)
    }
    l.data = data
	
    return nil
}
```

**使用场景：**
1. **预加载数据**: 从数据库、Redis、文件等预加载常用数据到内存
2. **建立连接**: 初始化数据库连接、RPC客户端等
3. **初始化资源**: 创建缓存、线程池、定时器等资源
4. **配置解析**: 从 config 参数中读取和解析算子特定的配置
5. **状态初始化**: 初始化算子内部状态和计数器

**注意事项：**
1. Load 方法在算子启动时调用一次，不是每次请求都调用
2. 应该在 Load 中完成所有耗时的初始化操作，避免在请求处理时初始化
3. 如果 Load 返回错误，算子启动将失败
4. name 和 config 参数可以帮助算子根据配置进行差异化初始化
5. 可以利用 name 参数进行日志记录和错误追踪

---

## User 接口

**说明：** 用于处理和扩展用户信息。在需要获取用户特征、用户画像或其他用户相关数据时使用。

**接口定义：**
```go
type User interface {
    ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error
}
```

**使用示例：**
```go
package interaction

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    "git.in.zhihu.com/ad-engine/tower/maga/plutus/db/interactiondb"
    plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

// InteractionDataLogic 获取用户互动数据
type InteractionDataLogic struct {
    InteractionKV *interactiondb.RedisKV `inject:"interactionKV"`
}

// 实现 User 接口
func (l *InteractionDataLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
    memberID := user.MemberId()
    
    // 获取用户的互动数据
    interactionData, err := l.InteractionKV.GetUserInteractionData(ctx, memberID)
    if err != nil {
        return fmt.Errorf("get user interaction data error: %w", err)
    }
    
    // 将数据设置到 user 中
    plutusUser.PlutusUser(user.GetBizUser().Pandora).InteractionData = interactionData
    
    return nil
}
```

---

## Recall 接口

**说明：** 召回接口，用于从候选池中召回广告。返回召回的广告列表。

**接口定义：**
```go
type Recall interface {
    ProcessRecall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)
}
```

**使用示例：**
```go
package previewrecall

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexredisdb"
)

type PreviewRecallLogic struct {
    IndexDB *indexredisdb.RedisKV `inject:"IndexDB"`
}

// 实现 Recall 接口
func (r *PreviewRecallLogic) ProcessRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
    // 获取预览信息
    preview := requestCtx.GetBizContext().Preview
    if preview == nil {
        return nil, nil
    }
    
    // 从 Redis 获取订单信息
    cpStr, err := r.IndexDB.GetCP(ctx, preview.CreativeID)
    if err != nil {
        return nil, fmt.Errorf("get cp info failed: %w", err)
    }
    
    // 转换为 FrameItem
    frameItem, err := r.convertToFrameItem(ctx, requestCtx, cpStr)
    if err != nil {
        return nil, err
    }
    
    return []*model.FrameItem{frameItem}, nil
}
```

---

## Merge 接口

**说明：** 合并接口，用于将多个召回结果列表合并成一个列表。常用于多路召回后的结果合并。

**接口定义：**
```go
type Merge interface {
    ProcessMerge(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)
}
```

**使用示例：**
```go
package merge

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type MergeLogic struct{}

// 实现 Merge 接口
func (m *MergeLogic) ProcessMerge(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
    commonItems := make([]*model.FrameItem, 0)
    simRecallItems := make([]*model.FrameItem, 0)
    
    // 遍历所有召回列表
    for _, itemList := range itemLists {
        for _, item := range itemList {
            bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
            // 根据召回类型分组
            if bizItem.IsSimRecallType() {
                simRecallItems = append(simRecallItems, item)
            } else {
                commonItems = append(commonItems, item)
            }
        }
    }
    
    // 合并结果：普通召回 + 相似召回
    return append(commonItems, simRecallItems...), nil
}
```

---

## Split 接口

**说明：** 拆分接口，用于将一个广告列表拆分成多个列表。常用于将不同类型的广告分流处理。

**接口定义：**
```go
type Split interface {
    ProcessSplit(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error)
}
```

**使用示例：**
```go
package splitdeliver

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type SplitItem2Deliver struct{}

// 实现 Split 接口
func (s *SplitItem2Deliver) ProcessSplit(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error) {
    // 获取归因广告列表
    deliverItems := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Items
    
    // 过滤出非归因广告
    normalItems := make([]*model.FrameItem, 0)
    deliverMap := make(map[int64]bool)
    for _, d := range deliverItems {
        deliverMap[d.GetBizItem().UserID] = true
    }
    
    for _, item := range items {
        if !deliverMap[item.GetBizItem().UserID] {
            normalItems = append(normalItems, item)
        }
    }
    
    // 返回两个列表：[常规广告列表, 归因广告列表]
    return [][]*model.FrameItem{items, normalItems}, nil
}
```

---

## Filter 接口

**说明：** 过滤接口，用于根据各种规则过滤广告。返回过滤后的广告列表。

**接口定义：**
```go
type Filter interface {
    ProcessFilter(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}
```

**使用示例：**
```go
package platformfilter

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
    "git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type PlatformFilter struct{}

// 实现 Filter 接口
func (f *PlatformFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
    // 非 PC 端不过滤
    if !user.GetBizUser().DeviceInfo.IsPcRequest() {
        return items, nil
    }
    
    // PC 端流量过滤想法类型广告
    results := make([]*model.FrameItem, 0, len(items))
    for _, item := range items {
        bizItem := zplusItem.ZplusItem3(item)
        if bizItem.DocID.DocType == content.DocType_Pin {
            continue // 过滤掉想法
        }
        results = append(results, item)
    }
    
    return results, nil
}
```

---

## Mapping 接口

**说明：** 映射接口，用于对广告进行数据填充、特征计算等处理。注意：此接口直接修改 items，不返回新列表。

**接口定义：**
```go
type Mapping interface {
    ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error
}
```

**使用示例 1 - 预测 CTR：**
```go
package predict

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type PredictLogic struct {
    PredictService PredictService `inject:"PredictService"`
}

// 实现 Mapping 接口
func (p *PredictLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
    // 批量预测 CTR
    predictions, err := p.PredictService.BatchPredict(ctx, user, items)
    if err != nil {
        return fmt.Errorf("predict failed: %w", err)
    }
    
    // 将预测结果设置到每个 item 中
    for i, item := range items {
        bizItem := zplusItem.ZplusItem3(item)
        bizItem.PredictCTR = predictions[i].CTR
        bizItem.PredictCVR = predictions[i].CVR
    }
    
    return nil
}
```

**使用示例 2 - 填充广告物料：**
```go
package fill

import (
    "context"
    "git.in.zhihu.com/ad-engine/tower/maga/model"
    zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type FillLogic struct {
    MaterialService MaterialService `inject:"MaterialService"`
}

// 实现 Mapping 接口
func (f *FillLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
    for _, item := range items {
        bizItem := zplusItem.ZplusItem3(item)
        
        // 填充广告素材信息
        material, err := f.MaterialService.GetMaterial(ctx, bizItem.CreativeID)
        if err != nil {
            return fmt.Errorf("get material failed: %w", err)
        }
        
        // 设置素材到 item
        bizItem.Title = material.Title
        bizItem.ImageURL = material.ImageURL
        bizItem.VideoURL = material.VideoURL
    }
    
    return nil
}
```

---

## 接口使用建议

1. **Load 接口**：仅在算子需要初始化时实现，大多数情况下是可选的。
2. **接口组合**：一个算子结构体可以同时实现多个接口（如同时实现 Load 和 Filter）。
3. **依赖注入**：所有需要依赖注入的字段必须添加 `inject` 标签，例如：
   ```go
   type MyLogic struct {
       IndexDB *indexredisdb.RedisKV `inject:"IndexDB"`
       RedisClient redis.Client `inject:"RedisClient"`
   }
   ```
4. **错误处理**：所有接口都应该返回明确的错误信息，便于问题排查。
5. **性能考虑**：
   - Filter 接口应该预分配结果数组容量：`make([]*model.FrameItem, 0, len(items))`
   - Mapping 接口应该批量处理，避免逐个 RPC 调用
6. **日志打印**：建议在关键步骤添加日志，使用 `log.Debugf` 或 `log.Errorf`。

---

## 典型算子流程

一个完整的广告请求通常经过以下流程：

```
Request 
  ↓
User (用户信息获取)
  ↓
Recall (召回多路广告)
  ↓
Merge (合并召回结果)
  ↓
Filter (过滤不符合条件的广告)
  ↓
Split (拆分不同类型广告)
  ↓
Mapping (填充数据/预测/排序)
  ↓
Response
```

每个环节可以有多个算子串联或并行执行。

