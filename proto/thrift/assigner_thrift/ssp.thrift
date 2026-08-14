namespace py assigner_thrift.ssp
namespace go assigner_thrift.ssp
namespace cpp assigner_thrift
namespace java com.zhihu.assigner_thrift.ssp

struct SSPBase {
    1:  required i64          creative_id,        // 广告id
    2:  required i64          user_id,            // 广告主 id
    3:  required string       ad_description,     // 广告语
    4:  required i64          operation_type,     // 广告操作类型：1=app下载；2=H5
    5:  required string       action_description, // 广告action文本描述
    6:  optional string       app_name,           // app名称
    7:  required string       app_icon_url,       // app应用icon
    8:  optional string       app_package_name,   // app包名
    9:  optional i64          ecpm,               // 千次展现预估出价
    10: optional string       product_name,       // 产品名称
    11: required list<string> show_url,           // 展现上报 url
    12: required list<string> click_url,          // 点击上报 url
    13: required list<string> conv_url,           // 转化链路上报 url
    14: optional string       app_version,        // app版本
    15: optional string       corporation_name,   // 开发者名称
    16: optional i64          package_size,       // 下载包大小
    17: required string       ad_title,           // 广告标题
    18: optional string       logo_url,           // 广告标识 url
    19: required list<string> close_url,          // 关闭上报 url
    20: optional i64          banner_auto_rf,     // oppo: Banner 广告刷新时间，单位毫秒
    21: optional i64          ss_countdown,       // oppo: 闪屏读秒时间 ,单位毫秒
    22: optional bool         full_image_flag,    // oppo: 是否全屏
    23: optional bool         vertical_flag,      // oppo: 是否竖屏
}

struct SSPConversion {
    1: optional string h5_url,           // h5落地页
    2: optional string app_download_url, // app下载链接
    3: optional string deep_link_url,    // deeplink链接
}

struct SSPMaterialFeature {
    1: required i64    type,            // 1=视频；2=图片
    2: required string material_url,    // 素材URL
    3: optional string cover_url,       // 视频素材封面
    4: optional string first_frame,     // 视频第一帧
    5: optional i64    video_duration,  // 视频播放时长
    6: optional i64    video_width,     // 视频宽度
    7: optional i64    video_height,    // 视频高度
    8: optional i64    material_width,  // 素材宽度
    9: optional i64    material_height, // 素材高度
}

struct SSPMaterial {
    1: required i64                      material_type,    // 素材类型：1=视频；2=单图；3=多图
    2: required list<SSPMaterialFeature> material_feature, // 素材信息
}

struct SSPDownloadSafeInfo {
    1: optional string permission_info, // 权限信息
    2: optional string app_privacy_url, // 隐私政策
}

struct SSPTrack {
    1: optional list<string> show,  // 第三方监控展示
    2: optional list<string> click, // 第三方监控点击
}

struct SSPAd {
   1: required SSPBase             base,          // 广告基本信息
   2: required SSPConversion       conversion,    // 广告操作相关信息
   3: required SSPMaterial         material,      // 素材信息
   4: optional SSPDownloadSafeInfo download_safe, // 下载类广告信息
   5: optional SSPTrack            track,         // 第三发监控
   6: optional string              session_id,    // 下发ID
}

struct SSPImpAd {
    1: required i64         pos_id, // 请求的广告位ID
    2: required list<SSPAd> ad,     // 广告信息
}

struct SSPResponse {
    1: required i64            code,   // 1:表示成功请求
    2: optional list<SSPImpAd> imp_ad, // 广告信息
    3: optional string         msg,    // 响应结果描述信息
    4: optional string         resp_id, // oppo 响应 ID，响应唯一标识
    5: optional i64            req_interval, // 两次请求间隔最少时间，单位秒
}

struct SSPApp {
    1: required string app_id,        // app id
    2: optional string name,          // app name
    3: required string package_name,  // 包名
    4: optional string app_version,   // app版本
}

struct SSPImp {
    1: required i64 pos_id,        // 广告位ID，由知乎分配
    2: optional i64 ad_num,        // 请求广告数，默认为1
    3: optional i64 width,         // 广告位宽度
    4: optional i64 height,        // 广告位高度
    5: optional i64 cpm_bid_floor, // cpm底价
}

struct SSPDevice {
    1:  required string idfa,           // iOS设备标识
    2:  required string imei,           // android设备标识
    3:  required string imei_md5,       // MD5加密后的imei
    4:  required string oa_id,          // android设备标识
    5:  required string android_id,     // android设备标识
    6:  required string android_id_md5, // MD5后的android ID
    7:  required i64    os,             // 操作系统类型：0=unknown;1=iOS;2=android
    8:  required string os_version,     // 操作系统版本
    9:  optional string language,       // 系统语言
    10: required i64    screen_width,   // 手机屏幕宽度
    11: required i64    screen_height,  // 手机屏幕高度
    12: required string device_model,   // 设备型号
    13: required string device_brand,   // 设备品牌
    14: required string device_vendor,  // 设备厂商
    15: required i64    platform,       // 平台类型：0=unknown;1=iphone;2=ipad;3=android_phone;4=android_pad
    16: required string va_id,          // AndroidQ: Vender Anonymous Device ID，开发者匿名设备标识符
    17: optional string color_os_version, // oppo colorOs 版本
    18: optional string rom_version,    // oppo: ROM 版本
    19: optional double density,        // oppo: 屏幕密度
    20: optional i64    ori,            // oppo: 屏幕旋转角度
    21: optional string vercode_of_hms, // huawei: 华为设备专用，HMS Core版本号
    22: optional string vercode_of_ag,  // huawei: 华为设备专用，应用市场版本号
}

struct SSPNetwork {
    1: required string ip,              // 客户端ip
    2: required string ua,              // 客户端User-Agent
    3: required string mac,             // mac地址
    4: required string mac_md5,         // MD5加密后的mac
    5: required i64    connection_type, // 网络链接类型：0=unknown;1=WIFI;2=2G;3=3G;4=4G;5=5G
    6: optional i64    operator_type,   // 网络运营商：0=unknown;1=移动;2=电信;3=联通;99=其他
    7: optional i64    link_speed,      // oppo: Wifi 强度
}

struct SSPGeo {
    1: required double latitude,  // 设备所处纬度
    2: required double longitude, // 设备所处经度
    3: optional i64    time_stamp_ms, // 获取经纬度的时间戳，单位毫秒
}

struct SSPUser {
    1: optional i64 gender, // 性别： 0=femal;1=male
    2: optional i64 age,    // 年龄
}

struct SSPRequest {
    1: required string       protocol_version, // 协议版本号
    2: required SSPApp       app,              // 媒体APP信息
    3: required list<SSPImp> imp,              // 广告位信息
    4: required SSPDevice    device,           // 设备信息
    5: required SSPNetwork   network,          // 网络状态信息
    6: optional SSPGeo       geo,              // 地理位置信息
    7: optional SSPUser      user,             // 用户信息
    8: optional string       request_id,       // 请求 id
}
