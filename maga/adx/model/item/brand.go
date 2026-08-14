package item

import "git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

type Brand struct {
	ID        int64
	Name      string
	Logo      string
	ClickInfo *assigner_thrift.ClickInfo
	Source    *string
}
