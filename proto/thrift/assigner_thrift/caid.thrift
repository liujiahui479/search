namespace py assigner_thrift.caid
namespace go assigner_thrift.caid
namespace java com.zhihu.assigner_thrift.caid

struct CAIDRequest {
    1: required string x_suger,    // suger 通过 suger 解析caid 十几个参数
    2: required string client_id,  // client_id 标识设备
}

struct CAID {
    1: required string caid,        // caid值
    2: required string version,     // caid 版本
}

struct CAIDResponse {
    1: required list<CAID> caids,      // SDK数据
}
