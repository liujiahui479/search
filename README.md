# Tower Context Analysis Tool

Go 代码结构分析工具，支持深度控制和多结构体分析。

## 功能特性

- 🔍 **多结构体分析**: 支持同时分析多个不同路径下的结构体
- 📊 **深度控制**: 可配置分析深度，避免无限递归
- 🎯 **灵活配置**: 支持环境变量、请求头和参数配置
- 🔄 **向后兼容**: 保持与现有代码的兼容性
- 📦 **依赖分析**: 自动分析模块依赖关系
- 🌳 **字段树**: 以树状结构显示结构体字段关系

## 快速开始

### 1. 单结构体分析（默认）

```bash
cd demo
go run context_analysis_demo.go /path/to/project 3
```

### 2. 多结构体分析

```bash
cd demo
go run context_analysis_demo.go /path/to/project 3 '[
  {
    "packagePath": "./zplus/model/user", 
    "structName": "User", 
    "alias": "User"
  },
  {
    "packagePath": "./zplus/model/content", 
    "structName": "Content", 
    "alias": "Content"
  }
]'
```

## API 使用

### 通过 HTTP 请求头配置

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -H "X-Max-Depth: 5" \
  -H "X-Scan-Targets: [{\"packagePath\":\"./model/user\",\"structName\":\"User\",\"alias\":\"UserInfo\"}]" \
  -d '{"ref":"refs/heads/master","after":"commit-sha"}' \
  http://localhost:8080/api/webhook/context_meta
```

### 通过环境变量配置

```bash
export ANALYSIS_MAX_DEPTH=5
export SCAN_TARGETS='[{"packagePath":"./model/user","structName":"User","alias":"UserInfo"}]'
```

## 配置选项

### 深度控制

- **默认深度**: 3
- **最大深度**: 10
- **配置优先级**: 请求头 > 环境变量 > 默认值

### 扫描目标配置

```json
{
  "packagePath": "./zplus/model/user",  // Go 包路径
  "structName": "User",                 // 结构体名称
  "alias": "UserStruct"                 // 别名（用于标识）
}
```

## 输出格式

### 新的多结构体格式

```json
{
  "structs": [
    {
      "target": {
        "packagePath": "./zplus/model/user",
        "structName": "User",
        "alias": "User"
      },
      "fieldInfo": {
        "name": "User",
        "type": "git.in.zhihu.com/project/model/user.User",
        "children": [...]
      },
      "packageName": "user",
      "fullType": "git.in.zhihu.com/project/model/user.User"
    }
  ],
  "branch": "master",
  "commit": "abc123",
  "repository": "https://git.example.com/repo.git",
  "modulePath": "git.example.com/project",
  "dependencies": ["github.com/gin-gonic/gin", ...],
  "maxDepth": 3,
  "actualDepth": 2,
  "scanTargets": [...]
}
```

## 使用示例

### 1. 基本用法

```go
// 创建分析器
analyzer := api.NewCodeAnalyzerWithDepth("/path/to/project", 3)

// 单结构体分析（向后兼容）
contextMeta, err := analyzer.AnalyzeUserContext()

// 多结构体分析
targets := []api.ScanTarget{
    {
        PackagePath: "./model/user",
        StructName:  "User",
        Alias:       "UserInfo",
    },
    {
        PackagePath: "./model/order",
        StructName:  "Order",
        Alias:       "OrderInfo",
    },
}
contextMeta, err := analyzer.AnalyzeMultipleTargets(targets)
```

### 2. 错误处理

工具具有良好的错误处理机制：
- 无效的包路径会被跳过，继续处理其他有效目标
- 不存在的结构体会输出警告，但不会终止整个分析过程
- 循环引用会被自动检测和处理

### 3. 深度控制

```go
// 浅层分析 - 适合概览
analyzer := api.NewCodeAnalyzerWithDepth(workDir, 1)

// 中等深度 - 平衡性能和详细度
analyzer := api.NewCodeAnalyzerWithDepth(workDir, 3)

// 深度分析 - 获取完整结构（注意性能）
analyzer := api.NewCodeAnalyzerWithDepth(workDir, 10)
```

## 测试

```bash
# 运行所有测试
cd backend/api
go test -v

# 运行特定测试
go test -v -run TestAnalyzeMultipleTargets

# 运行 demo
cd demo
go run context_analysis_demo.go /path/to/project 3
```

## 性能优化

### 优化前后对比

| 场景 | 原格式大小 | 新格式大小 | 优化比例 |
|------|------------|------------|----------|
| 深度1 | 25KB | 19KB | 24%↓ |
| 深度3 | 2.4MB | 498KB | 80%↓ |
| 深度10 | 2.98GB | 内存控制 | 显著改善 |

### 最佳实践

1. **选择合适的深度**: 大多数场景深度 2-3 已足够
2. **目标精确性**: 只分析必要的结构体，避免过度分析
3. **监控内存**: 深度超过 5 时需要监控内存使用
4. **缓存结果**: 对于大型项目，考虑缓存分析结果

## 故障排除

### 常见问题

1. **包路径不存在**
   - 检查 `packagePath` 是否正确
   - 确保是相对于项目根目录的路径

2. **结构体未找到**
   - 验证 `structName` 拼写是否正确
   - 确保结构体是导出的（首字母大写）

3. **内存不足**
   - 降低分析深度
   - 减少同时分析的结构体数量

4. **分析超时**
   - 检查是否存在复杂的循环引用
   - 考虑使用更小的深度值

## 版本历史

- **v2.0.0**: 添加多结构体分析支持，数据结构优化
- **v1.0.0**: 基础单结构体分析功能

## 贡献

欢迎提交 Issue 和 Pull Request 来改进这个工具。

# Tower 使用指南

## 1. 什么是 Tower
Tower 是基于基于zag调度的引擎统一服务投放平台，管理被托管服务及其资源的生命周期，提供服务的注册、调度、监控、治理等功能。  
Tower 会托管服务、算子及其资源的元信息，有了这些元信息，我们就可以仅通过配置文件，像搭积木一样快速实例化服务和其所依赖的资源和算子。


起名为 Tower，是因为 Tower 像一个灯塔，指挥广告业务的高效运行，塔也象征着高度、稳定、安全，这也是我们对 Tower 的期望。

## 2. Tower 的使用

### 启动 Tower
```shell
make
./bin/launch
```

### 1.1 配置文件
配置文件是Tower管理被托管服务的核心，配置文件中包含了服务、资源、算子的配置信息，以及服务的调度信息。

#### 1.2服务配置

知+搜索服务配置示例
```yaml
Name: deliver-search
driver: SearchService # 服务驱动（服务元信息）
service:
  target: deliver-search # grpc 服务Target
  port:
    http: 7070 # http 服务端口
    grpc: 5127 # grpc 服务端口
    pprof: 3030 # pprof 服务端口

loglevel: 5 # 日志级别
sentryPath: commercial/zplus-engine/deliver # sentry路径

graphs: # 服务调度配置：调度图名称、路径、响应逻辑、超时时间
  - scene: search # 物理执行图名称
    path: business/search/config/graph/search.toml # 物理执行图配置路径
    responseLogic: fill # 响应结束算子名称
    timeOut: 200ms # 执行图超时时间
```

#### 1.3 算子配置
#### 算子配置示例：
```toml
stage = "recall"

[[logics]]
class = "ad-engine/maga/plutus/recall/indexrecall.RecallIndexLogic" # 算子元信息
name = "adIndexLogic" # 算子名称
# 算子配置
config = { index = "indexClient",recallNum = "200"  }
```
算子如果依赖资源，则可以在config中配置资源名，资源名与资源配置文件中的资源名对应。

#### 算子依赖注入
算子所依赖的资源或配置可以被自动注入到算子的对应字段中，如下：
```go

type RecallIndexLogic struct {
    *recall.Logger

    Index     adindex_thrift.AdIndexService `inject:"index"`
    RecallNum int64                         `inject:"recallNum"`
}
```
打了inject标签的字段，Tower会自动注入对应的资源或配置，inject标签的值为算子配置中对应的资源名或配置名。

#### 1.4 资源配置
资源配置示例：
```yaml
version: 1.0.0
resources:
  - name: embRecall #资源名 （不同的算子可能使用相同的资源）
    driver: Zrecall #资源元信息 （不同的资源可能会使用相同的资源类型）
    rpc:
      service: ThriftRecallService
      target: zplus-search-emb-exp
      timeOut: 200ms

  - name: termRecall
    driver: Zrecall
    rpc:
      service: ThriftRecallService
      target: zplus-search-term
      timeOut: 150ms

  - name: indexClient
    driver: AdIndex
    rpc:
      service: ThriftRecallService
      target: zplus-search-term
      timeOut: 150ms
```


### 2.1 服务元信息实现
Tower 提供了服务元信息注册的接口，通过该接口可以向 Tower 注册服务接口。
服务接口是处理rpc请求时绑定的proto协议接口。

```go
type Meta interface {
	RegisterService(s grpc.ServiceRegistrar, scheduler *GraphScheduler)
}
```
示例
```go
type SearchService struct {
	api.UnimplementedPromotionDeliverServiceServer

	scheduler *service.GraphScheduler
}

// 实现register接口
func (s *SearchService) RegisterService(grpc grpc.ServiceRegistrar, scheduler *service.GraphScheduler) {
	api.RegisterPromotionDeliverServiceServer(grpc, s)
	s.scheduler = scheduler
}

// 实现服务接口
func (s *SearchService) GetPromotionContent(ctx context.Context, request *api.GetPromotionContentRequest) (*api.GetPromotionContentResponse, error) {
	
	//TODO 把请求数据转换为调度的上下文frameworkContext
	frameworkContext := &data_frame.FrameworkContext[model.Context, model.User, model.Item]{}
	
	// 运行zag调度引擎
	response, err := s.scheduler.Run(ctx, "search", frameworkContext)
	if err != nil {
		return nil, err
	}
	// 解析响应结果
	r, _ := response.RequestContext.GetBizContext().Response.(*api.GetPromotionContentResponse)
	return r, err
}
```
该示例展示了知+搜索服务的元信息实现。注册到Tower之后，SearchService就被视为一种服务的类型（driver），可以被服务配置文件所使用。

### 3.1资源元信息实现
服务所依赖的资源是人为定义的，主要是指算子所依赖的第三方数据源，目前大致为redis、rpc、kv， 其元信息接口如下：
```go
// Meta 资源元信息接口，定义资源初始化方式与类型
type Meta interface {
	GenerateResource(opt Option) (any, error)
}
```
该接口有一个方法GenerateResource需要实现，传入资源的配置，生成资源的实例。

示例：
```go
type AdIndex struct {
}

func (a AdIndex) GenerateResource(opt resource.Option) (any, error) {
	thriftClient, err := rpc.NewThriftClient(opt)
	if err != nil {
		return nil, err
	}
	return plutus_adindex_thrift.NewAdIndexServiceClient(thriftClient), nil
}
```
该示例展示了adIndex的RPC客户端元信息的实现。注册到Tower之后，AdInex就被视为一种资源的类型（driver），可以被资源配置文件所使用。（所有redis视为一种资源类型，每一种rpc都视为不同种类资源）

注：当前kv被视为一种基本资源类型（与rpc使用相似）。为了简化kv的使用，kv内部的依赖当前不会自动注入，需要手动组合。

### 3.2算子元信息实现
算子是zag调度引擎的最小单元，也是业务逻辑执行的基本模块，算子元信息就是其本身的代码实现.
```go
// Meta 算子元信息接口，定义资源初始化方式与类型
type Meta interface {
	InitLogic(name string, config map[string]string) (any, error)
}
```
该接口有一个方法InitLogic需要实现，传入算子的配置，生成算子的实例。

召回算子示例：
```go
type RecallIndexLogic struct {
	*recall.Logger

	Index     adindex_thrift.AdIndexService `inject:"index"`
	RecallNum int64                         `inject:"recall_num"`
}

func (r *RecallIndexLogic) InitLogic(name string, config map[string]string) (any, error) {
    r.Logger = recall.NewLogger(name, config)
    r.LogFunc = r.getList
    return r, nil
}

func (r *RecallIndexLogic) getList(
	ctx context.Context,
	requestCtx *data_frame.RequestContext[model.Context, model.User, model.Item],
	user *data_frame.UserData[model.User],
) ([]*data_frame.ItemData[model.Item], error) {
	// convert index request.
	indexRequest := r.buildIndexRequest(ctx, requestCtx, user)

	b, _ := json.Marshal(indexRequest)
	log.Warnf(ctx, "[Debug] buildIndexRequest: %s", string(b))

	// call rpc.
	indexResponse, err := r.Index.GetAds(ctx, indexRequest)
	if err != nil {
		log.Errorf(ctx, "[RecallIndexLogic] get adindex fail, error: %v", err)
		return nil, nil
	}

	// convert response to ItemData.
	return r.buildItems(ctx, requestCtx, indexResponse), nil
}
```

#### 3.2.1 额外补充： kv的元信息实现
本来第一期设计kv是作为基本资源使用，因为现阶段存在很多kv被滥用的情况，而且kv的嵌套也很复杂。如果kv被作为一种基本资源类型，框架不会自动注入其依赖资源，需要手动组合。   


示例： 手动组合kv，作为一种不可拆分的基本资源：
```go
type AdvertiserDB struct {
}

func (a AdvertiserDB) GenerateResource(opt resource.Option) (any, error) {
	rdb, err := redis.NewCmdRedisClient(opt)
	if err != nil {
		return nil, err
	}

	advertiserKV := advertiserdb.NewClickedAdvertiserKV(rdb)
	batch, err := kv.NewCache[int64, []int64](opt.Name, opt.KV, advertiserKV)

	return batch, err
}
```
但是，考虑到存量的kv设计仍然较多，而且手动组合情况下kv的依赖的资源没有办法被框架管理，可能会增加很多冗余实现。  

所以我们为kv的元信息设计了第二种实现，这种方式下，kv元信息管理与资源和算子类似，可以被框架管理，自动注入依赖资源。
```go
// Meta kv元信息接口
type Meta interface {
	InitKV(config map[string]string) (any, error)
}
```
该接口有一个方法InitKV需要实现，传入kv的配置，生成kv的实例。

示例 : kv不被视为基本资源，被视为与算子类似的一种元信息，可以被框架管理，自动注入依赖资源。
```go
// ClickedAdvertiserKV 用户 24 小时点击过的广告主列表.
type ClickedAdvertiserKV struct {
	Client adindex_thrift.AdIndexService `inject:"index"` // 依赖自动注入，标签的值为kv配置中source的Name
}

// 实现InitKV接口，被框架管理
func (s *ClickedAdvertiserKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}
```


### 4. 元信息的注册

在Tower启动时，需要将服务、资源、算子的元信息注册到Tower中，以便Tower能够识别这些元信息。  
因为go语言是静态编译型语言，在不使用动态链接的情况下，必须手动注册所有元信息：

```go
receiver.AddResourceMeta("AdIndex", adindex.AdIndex{})
receiver.AddServiceMeta("SearchService", search.SearchService{})
```

但是，本次我们使用了ast（抽象语法数）生成代码的方式，去扫描指定路径下的所有元信息的实现，自动生成代码注册这些元信息到Tower（不需要手动注册）。
扫描元信息的路径以常量的方式写在cmd/component/ast/meta.go文件中，如下：
```go
consts (
    resourceTarget = `/resource`
    serviceTarget  = `/business`
    logicTarget    = `/plutus/recall`
)
```
定义三个常量，分别代表资源、服务、算子的元信息实现的路径。其中算子的路径为maga算子库中的相对路径。



