namespace py assigner_thrift.sdkinfo
namespace go assigner_thrift.sdkinfo
namespace cpp assigner_thrift
namespace java com.zhihu.assigner_thrift.sdkinfo


struct SDKInfo {
    1: required string platform,     // SDK名称
    2: required string position_id,  // SDK广告位ID
    3: required i64 ad_count,        // 广告数量
    4: optional i64 view_interval,   // 广告展示间隔
    5: optional i64 expire_interval, // 广告有效期
    6: optional bool auto_refresh_cache, // 广告自动刷新缓存
}

typedef map<string,string> StyleUnit      // 样式说明，"download":"pw_30_d"
typedef map<string,StyleUnit> StyleInfo   // 各类型说明，"word": map
typedef map<string,StyleInfo> ZoneStyle   // 各位置说明，"30": map

typedef map<string,i64> RatioUnit         // 比例说明，"word": 100
typedef map<string,RatioUnit> ZoneRatio   // 各位置说明，"30": map

typedef map<string,i64> LaunchSwitch // 开屏sdk开关, "GDT": 1

struct SDKResponse {
    1: optional list<SDKInfo> SDK,      // SDK数据
    2: optional i64 sdk_pull_interval,   // 同步间隔
    3: optional ZoneStyle style_mapping, // 样式数据
    4: optional ZoneRatio ratio_mapping, // 比例数据
    5: optional LaunchSwitch launch_switch, // 开屏开关
}
