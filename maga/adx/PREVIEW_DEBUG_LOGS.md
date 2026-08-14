# ADX预览请求排查日志说明

## 概述

为了便于排查第三方返回的广告（预览请求）没有成功下发的问题，在maga/adx中的关键链路添加了详细的预览请求排查日志。所有日志都以`[ADX_SUPPLIER_DEBUG]`标识开头，使用ERROR级别，方便过滤和查找。

## 新增日志分布点

### 1. 第三方广告获取阶段 (maga/adx/db/adxthirddb/third.go)

**功能**: 处理预览请求的缓存获取、Albert RPC调用等

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] PreviewRequest start - RequestID: xxx, DealID: xxx, DspID: xxx, DspName: xxx, MockKey: xxx, PreviewKey: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest MOCK_CACHE_ERROR - RequestID: xxx, DealID: xxx, DspID: xxx, MockKey: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest MOCK_CACHE_EMPTY - RequestID: xxx, DealID: xxx, DspID: xxx, MockKey: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest CACHE_ERROR - RequestID: xxx, DealID: xxx, DspID: xxx, PreviewKey: xxx, PreviewDate: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest CACHE_EMPTY - RequestID: xxx, DealID: xxx, DspID: xxx, PreviewKey: xxx, PreviewDate: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest ALBERT_RPC_ERROR - RequestID: xxx, DealID: xxx, DspID: xxx, Timeout: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest NO_RESPONSE - RequestID: xxx, DealID: xxx, DspID: xxx, HasResponse: xxx, BidsCount: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest SUCCESS - RequestID: xxx, DealID: xxx, DspID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] PreviewRequest NO_ITEMS_CONSTRUCTED - RequestID: xxx, DealID: xxx, DspID: xxx, ResponseBidsCount: xxx
```

### 2. 预览缓存处理阶段 (maga/adx/db/adxthirddb/preview/preview.go)

**功能**: 详细记录预览缓存的获取和处理过程

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] MockPreview EMPTY_KEY - Key: xxx
[ADX_SUPPLIER_DEBUG] MockPreview CACHE_MISS - Key: xxx, CacheKey: xxx
[ADX_SUPPLIER_DEBUG] MockPreview UNMARSHAL_ERROR - Key: xxx, CacheKey: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] MockPreview SUCCESS - Key: xxx, CacheKey: xxx, BidsCount: xxx
[ADX_SUPPLIER_DEBUG] PreviewCache CACHE_MISS - Date: xxx, CID: xxx, DealID: xxx, CacheKey: xxx
[ADX_SUPPLIER_DEBUG] PreviewCache UNMARSHAL_ERROR - Date: xxx, CID: xxx, DealID: xxx, CacheKey: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] PreviewCache SUCCESS - Date: xxx, CID: xxx, DealID: xxx, CacheKey: xxx, BidsCount: xxx
```

### 3. 广告数量过滤阶段 (maga/adx/filter/adquantityfilter/adquantityfilter.go)

**功能**: 记录预览无响应时的处理逻辑

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] AdQuantityFilter PREVIEW_HAS_ADS - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] AdQuantityFilter PREVIEW_NO_ADS - RequestID: xxx, ZoneID: xxx, SettingPreviewToFalse: true
```

### 4. 第三方召回阶段 (maga/adx/recall/third/third.go)

**功能**: 控制第三方广告的召回逻辑，包括预览召回

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] RecallThird start - RequestID: xxx, ZoneID: xxx, UpstreamIndex: xxx, IsPreview: true
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_AD_QUANTITY - RequestID: xxx, ZoneID: xxx, IsAdQuantity: true
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_UPSTREAM - RequestID: xxx, ZoneID: xxx, UpstreamsLen: xxx, UpstreamIndex: xxx
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_ADX_PD - RequestID: xxx, ZoneID: xxx, Upstreams: xxx
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_PREVIEW_RECALLERS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] RecallThird PreviewRecall - RequestID: xxx, ZoneID: xxx, RecallersCount: 1
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_THIRD_RECALLERS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] RecallThird NormalRecall - RequestID: xxx, ZoneID: xxx, RecallersCount: xxx
```

### 5. 预检查阶段 (maga/adx/prepare/precheck/preparer.go)

**功能**: 记录预览模式跳过过滤的情况

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] PreCheck PREVIEW_SKIP_FILTER - RequestID: xxx, ZoneID: xxx, PreviewMode: true
```

### 6. 用户第三方算子阶段 (maga/adx/user/thirds/thirds.go)

**功能**: 处理第三方DSP订单筛选和召回器生成

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] UserThirds start - RequestID: xxx, ZoneID: xxx, UpstreamsLen: xxx
[ADX_SUPPLIER_DEBUG] UserThirds SKIP_NO_UPSTREAMS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds SKIP_NO_THIRD_UPSTREAM - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds SKIP_SVIP_USER - RequestID: xxx, ZoneID: xxx, VIPType: xxx
[ADX_SUPPLIER_DEBUG] UserThirds SKIP_THIRD_AD_CLOSED - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds SKIP_BLACK_USER - RequestID: xxx, ZoneID: xxx, MemberID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds NO_ORDERS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds TARGETING_FILTER - RequestID: xxx, ZoneID: xxx, OriginalOrders: xxx, FilteredOrders: xxx
[ADX_SUPPLIER_DEBUG] UserThirds FILTER_STRATEGY - RequestID: xxx, ZoneID: xxx, DealID: xxx, BelongAdx: xxx, Priority: xxx
[ADX_SUPPLIER_DEBUG] UserThirds FILTER_SALE_TYPE - RequestID: xxx, ZoneID: xxx, DealID: xxx, SaleType: xxx
[ADX_SUPPLIER_DEBUG] UserThirds FILTER_SSP_FLOW - RequestID: xxx, ZoneID: xxx, DealID: xxx, FlowType: xxx, ZhihuDealID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds FILTER_BID_FLOOR - RequestID: xxx, ZoneID: xxx, DealID: xxx, OrderPrice: xxx, BidFloorPrice: xxx
[ADX_SUPPLIER_DEBUG] UserThirds FILTER_PREFETCH_DSP_EXISTS - RequestID: xxx, ZoneID: xxx, DealID: xxx, DspID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds FILTER_DSP_NOT_FOUND - RequestID: xxx, ZoneID: xxx, DealID: xxx, DspID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds ORDER_VALID - RequestID: xxx, ZoneID: xxx, DealID: xxx, DspID: xxx, DspName: xxx, TemplateName: xxx
[ADX_SUPPLIER_DEBUG] UserThirds ORDERS_PROCESSED - RequestID: xxx, ZoneID: xxx, TotalOrders: xxx, ValidOrders: xxx, ThirdRecallersGenerated: xxx
[ADX_SUPPLIER_DEBUG] UserThirds NO_THIRDS_GENERATED - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] UserThirds SUCCESS - RequestID: xxx, ZoneID: xxx, ThirdRecallersCount: xxx
```

### 7. 素材过滤阶段 (maga/adx/filter/materialfilter/materialfilter.go)

**功能**: 程序化素材创意基本字段过滤

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] MaterialFilter start - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter NO_ITEMS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter SKIP_NO_FILTER - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter FILTER_NO_CREATIVE - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter FILTER_CREATIVE_VALIDATE - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx, Reason: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter FILTER_TEMPLATE_VERSION - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx, ClientVersion: xxx, TemplateVersion: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter FILTER_KUAISHOU - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx, PartyID: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter PASS - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx
[ADX_SUPPLIER_DEBUG] MaterialFilter SUCCESS - RequestID: xxx, ZoneID: xxx, InputItems: xxx, FilteredItems: xxx, PassItems: xxx
```

### 8. 原因过滤阶段 (maga/adx/filter/reasonfilter/reasonfilter.go)

**功能**: 过滤截断，过滤reason != 0的广告并记录过滤原因

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] ReasonFilter start - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] ReasonFilter NO_ITEMS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] ReasonFilter PASS - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx
[ADX_SUPPLIER_DEBUG] ReasonFilter FILTER - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx, Reason: xxx, ReasonName: xxx, IsPrefetch: xxx
[ADX_SUPPLIER_DEBUG] ReasonFilter STATSD_PDB - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx, PDBAdID: xxx
[ADX_SUPPLIER_DEBUG] ReasonFilter STATSD_GLORY_PD - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, DspName: xxx, GloryAdID: xxx
[ADX_SUPPLIER_DEBUG] ReasonFilter SUCCESS - RequestID: xxx, ZoneID: xxx, InputItems: xxx, FilteredItems: xxx, PassItems: xxx, ResultItems: xxx
```

### 9. 竞价排序阶段 (maga/adx/rank/bidding/bidding.go)

**功能**: 处理广告竞价和排序逻辑

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] Bidding start - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] Bidding NO_ITEMS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] Bidding LAUNCH_PREFETCH_ALL - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] Bidding HOME_ADJOIN_SINGLE - RequestID: xxx, ZoneID: xxx, ReturnedItems: 1
[ADX_SUPPLIER_DEBUG] Bidding NON_BIDDING_ITEM - RequestID: xxx, ZoneID: xxx, Index: xxx, Priority: xxx, DealID: xxx
[ADX_SUPPLIER_DEBUG] Bidding BIDDING_ERROR - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] Bidding BIDDING_ITEM - RequestID: xxx, ZoneID: xxx, Index: xxx, DealID: xxx, WinPrice: xxx, SaleType: xxx
[ADX_SUPPLIER_DEBUG] Bidding OTHER_ITEM - RequestID: xxx, ZoneID: xxx, Index: xxx, Priority: xxx, DealID: xxx
[ADX_SUPPLIER_DEBUG] Bidding SUCCESS - RequestID: xxx, ZoneID: xxx, InputItems: xxx, OutputItems: xxx, BiddingItems: xxx, NonBiddingItems: xxx, NeedAdCount: xxx
```

### 10. 响应填充阶段 (maga/adx/fill/response/fill.go)

**功能**: 构建最终的广告响应

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] FillResponse start - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
[ADX_SUPPLIER_DEBUG] FillResponse THIRD_SDK_INFOS - RequestID: xxx, ZoneID: xxx, ThirdSDKInfosCount: xxx
[ADX_SUPPLIER_DEBUG] FillResponse NO_ITEMS_NO_SDK - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] FillResponse OLD_FORMAT - RequestID: xxx, ZoneID: xxx, DealID: xxx, HasAdjson: xxx, HasExt: xxx
[ADX_SUPPLIER_DEBUG] FillResponse NEW_ADS - RequestID: xxx, ZoneID: xxx, DealID: xxx, NewAdsCount: xxx, AdSlotPositionsLen: xxx, IsDreamZone: xxx
[ADX_SUPPLIER_DEBUG] FillResponse BLACK_FEED_SKIP - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] FillResponse SUCCESS - RequestID: xxx, ZoneID: xxx, DealID: xxx, AdsCount: xxx, HasAdjson: xxx, HasNewAds: xxx, HasExt: xxx
[ADX_SUPPLIER_DEBUG] FillResponse NO_ADS_BUILT - RequestID: xxx, ZoneID: xxx, DealID: xxx, ItemsCount: xxx
```

### 11. 上游合并阶段 (maga/adx/merge/upstreammerge/upstreammerge.go)

**功能**: 最终广告位合并

**新增关键日志**:
```
[ADX_SUPPLIER_DEBUG] UpstreamMerge start - RequestID: xxx, ZoneID: xxx, ItemsCount: xxx
```

## 使用方法

### 1. 实时监控预览请求

```bash
# 监控所有预览请求
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\].*Preview"

# 监控特定RequestID的预览请求完整链路
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "RequestID: {request_id}"

# 监控预览请求失败情况
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\].*Preview.*\(ERROR\|EMPTY\|MISS\|NO_\)"

# 监控所有算子链路的预览请求
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\].*\(UserThirds\|RecallThird\|MaterialFilter\|ReasonFilter\|Bidding\|FillResponse\|UpstreamMerge\).*RequestID: {request_id}"

# 监控过滤阶段
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\].*\(MaterialFilter\|ReasonFilter\).*FILTER"
```

### 2. 预览请求问题排查路径

#### 1. 预览请求完整链路跟踪

**排查步骤**:
1. 用户算子: `grep "UserThirds start.*RequestID: {request_id}"`
2. 第三方召回: `grep "RecallThird start.*RequestID: {request_id}"`  
3. 预览请求处理: `grep "PreviewRequest start.*RequestID: {request_id}"`
4. 素材过滤: `grep "MaterialFilter start.*RequestID: {request_id}"`
5. 原因过滤: `grep "ReasonFilter start.*RequestID: {request_id}"`
6. 竞价排序: `grep "Bidding start.*RequestID: {request_id}"`
7. 响应填充: `grep "FillResponse start.*RequestID: {request_id}"`
8. 上游合并: `grep "UpstreamMerge start.*RequestID: {request_id}"`

#### 2. 用户算子订单筛选问题

**排查步骤**:
1. 检查上游配置: `grep "UserThirds SKIP_NO_UPSTREAMS\|SKIP_NO_THIRD_UPSTREAM"`
2. 检查用户过滤: `grep "UserThirds SKIP_SVIP_USER\|SKIP_BLACK_USER\|SKIP_THIRD_AD_CLOSED"`
3. 检查订单获取: `grep "UserThirds NO_ORDERS\|TARGETING_FILTER"`
4. 检查订单过滤: `grep "UserThirds FILTER_.*RequestID: {request_id}"`
5. 检查有效订单: `grep "UserThirds ORDER_VALID\|ORDERS_PROCESSED"`

#### 3. 素材过滤问题

**排查步骤**:
1. 检查过滤开始: `grep "MaterialFilter start.*RequestID: {request_id}"`
2. 检查素材问题: `grep "MaterialFilter FILTER_.*RequestID: {request_id}"`
3. 检查通过情况: `grep "MaterialFilter PASS.*RequestID: {request_id}"`
4. 检查过滤统计: `grep "MaterialFilter SUCCESS.*RequestID: {request_id}"`

#### 4. 原因过滤问题

**排查步骤**:
1. 检查过滤开始: `grep "ReasonFilter start.*RequestID: {request_id}"`
2. 检查过滤原因: `grep "ReasonFilter FILTER.*RequestID: {request_id}"`
3. 检查通过情况: `grep "ReasonFilter PASS.*RequestID: {request_id}"`
4. 检查最终结果: `grep "ReasonFilter SUCCESS.*RequestID: {request_id}"`

#### 5. 竞价排序问题

**排查步骤**:
1. 检查输入广告: `grep "Bidding start.*RequestID: {request_id}"`
2. 检查特殊处理: `grep "Bidding LAUNCH_PREFETCH_ALL\|HOME_ADJOIN_SINGLE"`
3. 检查竞价过程: `grep "Bidding.*ITEM.*RequestID: {request_id}"`
4. 检查最终结果: `grep "Bidding SUCCESS.*RequestID: {request_id}"`

#### 6. 响应构建问题

**排查步骤**:
1. 检查响应开始: `grep "FillResponse start.*RequestID: {request_id}"`
2. 检查空响应处理: `grep "FillResponse NO_ITEMS_NO_SDK\|THIRD_SDK_INFOS"`
3. 检查格式构建: `grep "FillResponse OLD_FORMAT\|NEW_ADS"`
4. 检查最终构建: `grep "FillResponse SUCCESS\|NO_ADS_BUILT"`

## 常见问题及解决方案

### 1. 用户算子阶段问题
- **订单筛选被过滤**: 检查 `FILTER_` 系列日志，确认订单配置是否正确
- **无有效订单**: 检查 `NO_ORDERS` 或 `NO_THIRDS_GENERATED` 日志
- **定向过滤过多**: 检查 `TARGETING_FILTER` 日志中的原始订单数和过滤后订单数

### 2. 素材过滤阶段问题
- **创意缺失**: 检查 `FILTER_NO_CREATIVE` 日志
- **创意验证失败**: 检查 `FILTER_CREATIVE_VALIDATE` 日志中的具体原因
- **模板版本不兼容**: 检查 `FILTER_TEMPLATE_VERSION` 日志，确认客户端版本和模板版本
- **特殊DSP过滤**: 检查 `FILTER_KUAISHOU` 等特殊过滤日志

### 3. 原因过滤阶段问题
- **广告被原因过滤**: 检查 `ReasonFilter FILTER` 日志中的具体 `Reason` 和 `ReasonName`
- **过滤统计异常**: 检查 `STATSD_PDB` 或 `STATSD_GLORY_PD` 日志
- **预加载处理**: 注意 `IsPrefetch` 字段，预加载时不记录统计

### 4. 竞价排序阶段问题
- **广告被过滤**: 检查各种 `ITEM` 类型日志，确认优先级和竞价逻辑
- **竞价失败**: 检查 `BIDDING_ERROR` 日志中的具体错误信息
- **输出广告数量异常**: 对比 `InputItems` 和 `OutputItems` 数量

### 5. 响应构建阶段问题
- **无广告构建**: 检查 `NO_ADS_BUILT` 日志，确认广告项目状态
- **格式构建异常**: 检查 `OLD_FORMAT` 和 `NEW_ADS` 日志
- **第三方SDK处理**: 检查 `THIRD_SDK_INFOS` 日志

### 6. 预览缓存问题
- **缓存获取失败**: 检查 `CACHE_MISS` 或 `CACHE_EMPTY` 日志
- **反序列化错误**: 检查 `UNMARSHAL_ERROR` 日志
- **Mock预览问题**: 检查 `MockPreview` 系列日志

## 注意事项

1. **日志级别**: 所有预览DEBUG日志都是ERROR级别，确保重要性
2. **性能影响**: 仅对预览请求记录详细日志，对正常请求性能影响最小
3. **敏感信息**: 日志中不包含用户敏感信息，主要为系统状态和配置
4. **监控告警**: 建议配置基于这些日志的监控和告警规则
5. **完整链路**: 新增日志覆盖了从用户算子到响应填充的完整预览请求链路
6. **过滤链路**: 特别增强了素材过滤和原因过滤的详细日志，便于定位素材问题

## 与现有日志的关系

本预览请求排查日志与现有的 SUPPLIER_DEBUG_LOGS.md 中的供应商流量排查日志互补：
- 现有日志主要针对105、30广告位的供应商流量
- 新增日志专门针对预览请求的完整链路
- 两套日志共用 `[ADX_SUPPLIER_DEBUG]` 标识，便于统一管理
- 新增日志覆盖了更完整的算子链路，从用户处理到最终响应构建
- 特别加强了过滤阶段的日志覆盖，包括素材过滤和原因过滤 