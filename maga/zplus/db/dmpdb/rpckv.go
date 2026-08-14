package dmpdb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
)

type DmpKV struct {
	Service dmp_user_thrift.UserService `inject:"dmpService"`
}

func (d *DmpKV) InitKV(config map[string]string) (any, error) {
	return d, nil
}

func (d *DmpKV) Get(ctx context.Context, memberID int64) (*dmp_user_thrift.UserProfile, error) {
	dmpParam := &dmp_user_thrift.GetUserProfileParam{
		MemberID: strconv.FormatInt(memberID, 10),
		WithFields: []dmp_user_thrift.WithField{
			dmp_user_thrift.WithField_FieldGeneral,
			dmp_user_thrift.WithField_FieldCrowds,
		},
	}
	dmpFeature, err := d.Service.GetUserProfile(ctx, dmpParam)
	if err != nil {
		return nil, err
	}
	return dmpFeature, nil
}

func (d *DmpKV) Set(ctx context.Context, k int64, v *dmp_user_thrift.UserProfile) error {
	return nil
}

func (d *DmpKV) Del(ctx context.Context, k int64) error {
	return nil
}

func NewDmpKV(service dmp_user_thrift.UserService) *DmpKV {
	return &DmpKV{
		Service: service,
	}
}
