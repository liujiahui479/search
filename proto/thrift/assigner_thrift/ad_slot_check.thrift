namespace py assigner_thrift.ad_slot_check
namespace go assigner_thrift.ad_slot_check
namespace cpp assigner_thrift
namespace java com.zhihu.assigner_thrift.ad_slot_check

// CheckAdSlotRequest 广告槽位填充检查请求。
struct CheckAdSlotRequest {
    1: optional i64    member_id,       // 用户 ID，0 表示未登录匿名用户
    2: optional string position_id,     // 内容位 ID（position ID）
    3: optional string client_version,  // 客户端版本
}

// CheckAdSlotResponse 广告槽位填充检查响应。
struct CheckAdSlotResponse {
    1: required bool   is_filled,       // 是否填充广告
    2: optional i32    lock_duration,   // 槽位锁定时长（秒），0 表示不锁定；用户进入槽位后需等待倒计时结束才可滑走
}
