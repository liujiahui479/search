# ADX供应商流量排查日志说明

## 概述

为了便于排查105、30广告位供应商流量跑不出去的问题，在maga/adx中的关键链路添加了详细的排查日志。所有日志都以`[ADX_SUPPLIER_DEBUG]`标识开头，方便过滤和查找。

## 日志分布点

### 1. 预算过滤器 (maga/adx/db/adxthirddb/prefilter/budgetfilter.go)

**功能**: 检查供应商流量的预算配置和消耗情况

**关键日志**:
```
[ADX_SUPPLIER_DEBUG] BudgetFilter start - RequestID: xxx, DealID: xxx, FlowType: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] BudgetFilter GetBudget - RequestID: xxx, DealID: xxx, FlowType: xxx, DailyLimit: xxx
[ADX_SUPPLIER_DEBUG] BudgetFilter PASS_NO_BUDGET - RequestID: xxx, DealID: xxx, FlowType: xxx, Reason: daily_limit_unset
[ADX_SUPPLIER_DEBUG] BudgetFilter FILTERED_NO_BUDGET - RequestID: xxx, DealID: xxx, FlowType: xxx, DailyLimit: xxx, Budget: xxx
[ADX_SUPPLIER_DEBUG] BudgetFilter RedisQuery - RequestID: xxx, DealID: xxx, FlowType: xxx, RedisKey: xxx, Field: xxx
[ADX_SUPPLIER_DEBUG] BudgetFilter FILTERED_BUDGET_EXCEEDED - RequestID: xxx, DealID: xxx, FlowType: xxx, Delivered: xxx, Budget: xxx
[ADX_SUPPLIER_DEBUG] BudgetFilter PASS - RequestID: xxx, DealID: xxx, FlowType: xxx, Delivered: xxx, Budget: xxx, Remaining: xxx
```

### 2. 预过滤器总控制 (maga/adx/db/adxthirddb/third.go:prefilter)

**功能**: 控制所有预请求过滤器的执行

**关键日志**:
```
[ADX_SUPPLIER_DEBUG] PreFilter start - RequestID: xxx, DealID: xxx, DspID: xxx, SaleType: xxx
[ADX_SUPPLIER_DEBUG] PreFilter SKIP - RequestID: xxx, DealID: xxx, SaleType: xxx, IsTestUser: xxx, Prefetch: xxx
[ADX_SUPPLIER_DEBUG] PreFilter[0] result - RequestID: xxx, DealID: xxx, IsFiltered: xxx, Reason: xxx
[ADX_SUPPLIER_DEBUG] PreFilter FILTERED - RequestID: xxx, DealID: xxx, DspID: xxx, FilterIndex: xxx, Reason: xxx
[ADX_SUPPLIER_DEBUG] PreFilter PASS_ALL - RequestID: xxx, DealID: xxx, DspID: xxx
```

### 3. 第三方广告获取 (maga/adx/db/adxthirddb/third.go:getAds)

**功能**: 从第三方DSP获取广告的完整流程

**关键日志**:
```
[ADX_SUPPLIER_DEBUG] GetAds start - RequestID: xxx, DealID: xxx, DspID: xxx, DspName: xxx, FlowType: xxx
[ADX_SUPPLIER_DEBUG] GetAds Request - RequestID: xxx, DealID: xxx, DspID: xxx, Timeout: xxx, MockPreview: xxx, Preview: xxx
[ADX_SUPPLIER_DEBUG] GetAds AlbertRPC - RequestID: xxx, DealID: xxx, DspID: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] GetAds ALBERT_ERROR - RequestID: xxx, DealID: xxx, DspID: xxx, Error: xxx
[ADX_SUPPLIER_DEBUG] GetAds SUCCESS - RequestID: xxx, DealID: xxx, DspID: xxx, ItemCount: xxx
[ADX_SUPPLIER_DEBUG] GetAds NO_ITEMS - RequestID: xxx, DealID: xxx, DspID: xxx
[ADX_SUPPLIER_DEBUG] GetAds RequestLog - RequestID: xxx, DealID: xxx, DspID: xxx
```

### 4. 第三方召回 (maga/adx/recall/third/third.go)

**功能**: 控制第三方广告的召回逻辑

**关键日志**:
```
[ADX_SUPPLIER_DEBUG] RecallThird start - RequestID: xxx, ZoneID: xxx, FlowType: xxx, UpstreamIndex: xxx
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_AD_QUANTITY - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_UPSTREAM - RequestID: xxx, ZoneID: xxx, UpstreamsLen: xxx, UpstreamIndex: xxx
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_ADX_PD - RequestID: xxx, ZoneID: xxx, Upstreams: xxx
[ADX_SUPPLIER_DEBUG] RecallThird SKIP_NO_THIRD_RECALLERS - RequestID: xxx, ZoneID: xxx
[ADX_SUPPLIER_DEBUG] RecallThird NormalRecall - RequestID: xxx, ZoneID: xxx, RecallersCount: xxx
```

### 5. 预算查询 (maga/adx/model/mysql/adxorder/adxorder.go:GetBudget)

**功能**: 详细记录供应商预算的查询过程

**关键日志**:
```
[ADX_SUPPLIER_DEBUG] GetBudget start - DealID: xxx, FlowType: xxx, CurrentTime: xxx
[ADX_SUPPLIER_DEBUG] GetBudget DetailBudget - DealID: xxx, FlowType: xxx, Budget: xxx
[ADX_SUPPLIER_DEBUG] GetBudget CPMLimit - DealID: xxx, FlowType: xxx, CPMLimit: xxx, Reason: no_budget_config
[ADX_SUPPLIER_DEBUG] GetBudget CheckBudget[0] - DealID: xxx, FlowType: xxx, StartTime: xxx, EndTime: xxx, CurrentTime: xxx, InRange: xxx
[ADX_SUPPLIER_DEBUG] GetBudget ZhihuFlow - DealID: xxx, FlowType: xxx, Amount: xxx
[ADX_SUPPLIER_DEBUG] GetBudget ThirdSuppSearch - DealID: xxx, FlowType: xxx, ThirdSuppCount: xxx
[ADX_SUPPLIER_DEBUG] GetBudget ThirdSupp[0] - DealID: xxx, FlowType: xxx, SuppSource: xxx, SuppAmount: xxx, Match: xxx
[ADX_SUPPLIER_DEBUG] GetBudget ThirdSuppMatch - DealID: xxx, FlowType: xxx, Amount: xxx
[ADX_SUPPLIER_DEBUG] GetBudget ThirdSuppNotFound - DealID: xxx, FlowType: xxx, Reason: no_matching_third_supp
[ADX_SUPPLIER_DEBUG] GetBudget NoBudgetFound - DealID: xxx, FlowType: xxx, BudgetCount: xxx, Reason: no_time_range_match
```

## 使用方法

### 1. 实时监控特定广告位的供应商流量

```bash
# 监控105广告位的供应商流量
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "ZoneID: 105\|zone.*105"

# 监控30广告位的供应商流量
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "ZoneID: 30\|zone.*30"

# 仅查看ERROR级别的供应商流量日志
tail -f /logs/maga-adx/app.log | grep "ERROR.*\[ADX_SUPPLIER_DEBUG\]"
```

### 2. 监控特定流量类型

```bash
# 监控gys供应商流量
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "FlowType: gys"

# 监控所有供应商流量
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "FlowType:" | grep -v "FlowType: \"\""
```

### 3. 追踪特定请求

```bash
# 根据RequestID追踪完整链路
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "RequestID: {request_id}"
```

### 4. 监控过滤情况

```bash
# 监控被过滤的情况
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "FILTERED"

# 监控预算相关的过滤
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "BudgetFilter.*FILTERED"

# 监控无广告返回的情况
tail -f /logs/maga-adx/app.log | grep "\[ADX_SUPPLIER_DEBUG\]" | grep "NO_ITEMS\|NO_BUDGET\|SKIP"
```

## 常见问题排查路径

### 1. 供应商流量完全跑不出去

**排查步骤**:
1. 检查召回是否启动: `grep "RecallThird start" | grep "ZoneID: 105"`
2. 检查是否有订单配置: `grep "GetBudget start" | grep "FlowType: gys"`
3. 检查预过滤是否通过: `grep "PreFilter.*FILTERED"`

### 2. 有召回但无广告返回

**排查步骤**:
1. 检查第三方请求: `grep "GetAds AlbertRPC"`
2. 检查Albert调用结果: `grep "ALBERT_ERROR"`
3. 检查最终结果: `grep "GetAds NO_ITEMS"`

### 3. 预算问题排查

**排查步骤**:
1. 检查预算配置: `grep "GetBudget.*ThirdSupp"`
2. 检查预算匹配: `grep "ThirdSuppMatch\|ThirdSuppNotFound"`
3. 检查预算消耗: `grep "BudgetFilter.*EXCEEDED"`

## 注意事项

1. **日志级别**: 所有DEBUG日志都是ERROR级别，确保在生产环境中能够被保留和重点关注
2. **性能影响**: 日志较详细，如有性能问题可考虑调整日志级别或增加开关控制
3. **敏感信息**: 日志中不包含用户敏感信息，主要为系统配置和状态
4. **日志轮转**: 建议配置日志轮转，避免日志文件过大
5. **监控告警**: 由于使用ERROR级别，建议配置监控过滤规则，避免误报

## 后续优化建议

1. 可考虑增加打点统计，便于监控大盘
2. 可增加链路追踪ID，便于跨服务追踪
3. 可考虑增加性能指标记录（耗时等） 