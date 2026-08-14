namespace py assigner_thrift.adzone
namespace go assigner_thrift.adzone
namespace cpp assigner_thrift
namespace java com.zhihu.assigner_thrift.adzone

enum AdZoneID {
    ADZONE_WEB_HOME_RECTANGLES         = 1,     // '知乎 Web 首页矩形'
    ADZONE_WEB_HOME_FOLLOW_RECTANGLES  = 2,     // '知乎 Web 首页跟随矩形'
    ADZONE_WEB_RECTANGLES              = 3,     // '知乎 Web 内页矩形'
    ADZONE_WEB_FOLLOW_RECTANGLES       = 4,     // '知乎 Web 内页跟随矩形'
    ADZONE_WEB_ROUNDTABLE_RECTANGLES   = 5,     // '圆桌页矩形广告'
    ADZONE_WEB_TEST_MEMBER             = 6,     // '个人页右下测试位置'
    ADZONE_WEB_FEED                    = 7,     // '知乎 Web 信息流'
    ADZONE_WEB_ARTICLE_RIGHT           = 6001,  // 'Web文章详情页矩形右侧'
    ADZONE_WEB_ARTICLE_SEARCH          = 6002,  // 'Web文章详情页矩形-搜索发现'

    ADZONE_APP_FEED                    = 8,  // '知乎 APP 信息流'
    ADZONE_APP_DAILY_FEED              = 9,  // '知乎日报 Feed'
    ADZONE_APP_DISCOVER_CAROUSEL       = 10, // '知乎 APP 发现页焦点图'
    ADZONE_APP_DAILY_LAUNCH            = 11, // '知乎日报 APP 开屏'
    ADZONE_APP_LAUNCH_GRAY             = 13, // '日报开屏灰度测试'
    ADZONE_MOBILE_QA_ACROSS            = 14, // '知乎 M 问答页通栏'
    ADZONE_APP_LAUNCH                  = 15, // '知乎 APP 开屏'
    ADZONE_APP_ANSWER_FEED_OLD         = 16, // '知乎 APP 答案页信息流-旧'
    ADZONE_APP_SHARE_BOARD             = 17, // '分享面板广告位'
    ADZONE_APP_QUESTION_BOTTOM         = 18, // '提问下栏广告位'
    ADZONE_MOBILE_ANSWER_RECOMMEND     = 19, // '知乎 M 问答页信息流'
    ADZONE_APP_ANSWER_RECOMMEND        = 20, // '知乎App回答页推荐阅读'
    ADZONE_APP_SLIDE_LAUNCH            = 21, // '知乎轮播开屏'
    ADZONE_APP_DAILY_SLIDE_LAUNCH      = 22, // '知乎日报轮播开屏'
    ADZONE_APP_PULL_REFRESH            = 23, // '下拉刷新广告位'
    ADZONE_APP_TOPSTORY_BANNER         = 24, // '知乎 APP 首页焦点图'
    ADZONE_APP_QUESTION_BANNER         = 25, // '知乎提问页banner'
    ADZONE_APP_ANSWER_BANNER           = 26, // '回答页问题下方banner'

    ADZONE_APP_ANSWER_FLOAT_BANNER     = 27, // 'APP 答案页彩蛋广告'
    ADZONE_APP_SEARCH_RECOMMEND_NS     = 28, // '知乎APP搜索框热词推荐'
    ADZONE_HTML5                       = 29, // 'H5页面'
    ADZONE_APP_QUESTION_FEED           = 30, // 'App问题页信息流'
    ADZONE_APP_COMMENTS_CARD           = 31, // 'App评论页大图'
    ADZONE_APP_SEARCH_PAGE             = 33, // 'App搜索结果页广告'
    ADZONE_APP_SECOND_FLOOR            = 104, // 'App下拉二楼广告位'
    ADZONE_APP_ANSWER_NEW_BIG          = 105, // 'APP 问答大图'
    ADZONE_APP_REWARD_VIDEO            = 106, //  APP激励视频
    ADZONE_APP_REWARD_TASK             = 107, //  个人中心激励任务
    ADZONE_APP_WELFARE_REWARD          = 108, //  福利社激励福利
    ADZONE_APP_WELFARE_SELF_TREWARD    = 109, //  福利社激励自营广告福利
    ADZONE_APP_ARTICLE_RECOMMEND       = 118, // '知乎App文章页推荐阅读'
    ADZONE_APP_TOPIC_CAROUSEL          = 142, // '知乎App专题页焦点图'
    ADZONE_APP_TOPIC_SPONSOR           = 143, // '知乎App专题页赞助商广告'
    ADZONE_APP_ACTIVITES               = 147, // '知乎商业活动广告位'
    ADZONE_APP_FLOAT_CORNER            = 777, // '内容页悬浮广告位'

    ADZONE_EXTREME_HOME                = 152, //  '152 知乎极速版首页'
    ADZONE_EXTREME_ANSWER              = 153, //  '153 知乎极速回答页'
    ADZONE_WX_FEED_RECOMMEND           = 180, // '知乎热榜_为你推荐信息流'
    ADZONE_WX_ANSWER_RECOMMEND         = 181, // '知乎热榜_答案页推荐阅读'
    ADZONE_WX_FEED_HOT                 = 182, // '知乎热榜_热榜信息流'
    ADZONE_APP_HOT_LIST_S              = 190, // '知乎 App 热榜榜单_S级' （注：2021-05-01后下线，订单售卖截止日期为4.30，热榜第5位）
    ADZONE_APP_HOT_LIST_A              = 191, // '知乎 App 热榜榜单_A级' （注：2021-05-01后下线，订单售卖截止日期为4.30，热榜第10位）
    ADZONE_APP_HOT_LIST_B              = 192, // '知乎 App 热榜榜单_B级'（注：2021-05-01后下线，订单售卖截止日期为4.30，热榜第15位）
    ADZONE_APP_HOT_LIST_SS             = 685, // '知乎 App 热榜榜单_S+级'（注：2021-05-01后下线，订单售卖截止日期为4.30，热榜第3位）
    ADZONE_APP_HOT_LIST_C              = 686, // '知乎 App 热榜榜单_C级'（注：2021-05-01后下线，订单售卖截止日期为4.30，热榜第30位）
    ADZONE_APP_HOT_LIST_3TH            = 1297, // '知乎 App 热榜榜单第3位'（注：2021-05-01前流量上线，订单售卖起始日期为5.1，热榜第3位）
    ADZONE_APP_HOT_LIST_8TH            = 1298, // '知乎 App 热榜榜单第8位'（注：2021-05-01前流量上线，订单售卖起始日期为5.1，热榜第8位）
    ADZONE_APP_HOT_LIST_20TH           = 1549, // '知乎 App 热榜榜单第20位'
    ADZONE_APP_HOT_LIST_25TH           = 1550, // '知乎 App 热榜榜单第25位'

    ADZONE_APP_SEARCH_SPEED            = 1551, // 'App搜索速荐'

    ADZONE_PC_TOP_BANNER               = 1580, //PC 顶部通栏
    ADZONE_PC_RIGHT_BANNER             = 1581, //PC 右侧banner

    ADZONE_MOBILE_HOME_RECOMMEND       = 197, //M端首页推荐
    ADZONE_MOBILE_HOME_LIFE            = 198, //M端首页生活
    ADZONE_MOBILE_HOME_EDUCATION       = 199, //M端首页教育
    ADZONE_MOBILE_HOME_AMUSE           = 200, //M端首页娱乐

    ADZONE_MOBILE_HOME_CAR             = 201, //M端首页汽车
    ADZONE_MOBILE_HOME_FINANCE         = 202, //M端首页金融
    ADZONE_MOBILE_HOME_WORKPLACE       = 203, //M端首页职场
    ADZONE_MOBILE_HOME_TECH            = 204, //M端首页科技
    ADZONE_MOBILE_HOME_SPORT           = 205, //M端首页体育
    ADZONE_APP_SUBJECT                 = 208, // 知乎内容专题页广告
    ADZONE_MOBILE_QA_ACROSS2           = 218,  //M问答页通栏2
    ADZONE_MOBILE_QA_HOTRECOMMEND      = 219,  //M问答页热门推荐
    ADZONE_MOBILE_QA_BOTTOM            = 1627, //M问答页底部

    ADZONE_WEB_OA_FEED                 = 236,  //知乎 Web 问题页信息流
    ADZONE_APP_HOT_SEARCH              = 250,  //知乎品牌热搜词
    ADZONE_APP_FLOAT_LAYER             = 315,  // 首页浮层广告
    ADZONE_APP_VIDEO_BLACK_FEED        = 314,  // 视频黑流广告
    ADZONE_APP_SEARCH_EGG              = 365,  // 搜索彩蛋
    ADZONE_APP_SECOND_FLOAT_LAYER      = 389,  // 二屏浮层广告
    ADZONE_APP_FEED_EGG                = 399,  // 首页彩蛋
    ADZONE_APP_HOT_LIST_MARQUEE        = 450,  // 知乎 App 热榜走马灯
    ADZONE_APP_HOT_SEARCH_8            = 542,  // 知乎品牌热搜词第8位

    ADZONE_APP_VIDEO_PAUSE             = 701,  // 视频/短剧暂停广告位
    ADZONE_APP_VIDEO_POST              = 1286, // 短剧后贴广告位
    ADZONE_APP_VIDEO_CORNER_MARK       = 1287, // 短剧角标广告位
    ADZONE_APP_VIDEO_FRAME_OUT_BANNER  = 1288, // 短剧框外banner

    ADZONE_XIAOMI_BROWSER_DETAIL_BOTTOM = 1000, //小米浏览器_详情页正文结束
    ADZONE_XIAOMI_BROWSER_DETAIL_RECOMM = 1001, //小米浏览器_详情页相关推荐
    ADZONE_XIAOMI_HAOKAN_DETAIL_BOTTOM  = 1002, //小米好看_详情页正文结束
    ADZONE_XIAOMI_HAOKAN_DETAIL_RECOMM  = 1003, //小米好看_详情页相关推荐

    ADZONE_XIAOCHENXU_QUESTION_LIST    = 1008, //小程序_问题列表页
    ADZONE_XIAOCHENXU_ANSWER_BOTTOM    = 1009, //小程序_回答页正文结束
    ADZONE_XIAOCHENXU_ANSWER_RECOMMEND = 1010, //小程序_回答页热门推荐列表
    ADZONE_XIAOCHENXU_FEED_RECOMMEND   = 1011, //小程序_首页推荐列表页

    ADZONE_APP_TOPSTORY_BANNER_TURN1   = 1350, //首页焦点图轮播第一位
    ADZONE_APP_TOPSTORY_BANNER_TURN2   = 1351, //首页焦点图轮播第二位
    ADZONE_APP_TOPSTORY_BANNER_TURN3   = 1352, //首页焦点图轮播第三位

    ADZONE_TEXTMIDDLE_ANSWER  = 417, //文中广告-回答
    ADZONE_TEXTMIDDLE_ARTICLE = 419, //文中广告-文章

    ADZONE_APP_SEARCH_MATE    = 1317 // 搜索 mate 页
    ADZONE_APP_ARTICLE_BOTTOM = 1620 // 文章页底部
    ADZONE_APP_SHORT_CONTAINER_ANSWER  = 1621 // 短容器回答
    ADZONE_APP_SHORT_CONTAINER_ARTICLE = 1622 // 短容器文章
    ADZONE_APP_FIRST_PAGE_PRESET = 1625 // 首刷预置词
    ADZONE_APP_FOLLOW_FEED       = 1650,  // 知乎 APP 关注页信息流

    ADZONE_ZHIMENG_FEED  = 10005  // 知盟信息流
    ADZONE_ZHIMENG_VIDEO = 2001   // 知盟激励视频
    ADZONE_ZHIMENG_INSTALL = 5209 // 知盟用户已安装知乎
    ADZONE_SEARCH_MIDDLE_PAGE = 5320 // 搜索中间页

    ADZONE_UNSET = 0, // 用于特殊请求，SDK预加载


    ADZONE_PC_ANSWER_FEED = 1628, // web回答信息流
    ADZONE_PC_ARTICLE_BOTTOM = 1629, // web文章页文末
}
