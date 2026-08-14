package usercore

import (
	"context"
	"errors"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	RegisterAt int64
	PhoneNo    string
}

type RPCClient struct {
	client user_core.UserServiceClient
}

func NewRPCClient(client user_core.UserServiceClient) *RPCClient {
	return &RPCClient{client: client}
}

func (c *RPCClient) GetUserWithTimeout(ctx context.Context, userID int64, timeout time.Duration) (*User, error) {
	ctx2, cancle := context.WithTimeout(ctx, timeout)
	defer cancle()

	param := &user_core.BatchGetUserRequest{
		Ids: []int64{userID},
		WithFields: []user_core.BatchGetUserRequest_WithField_WithFieldType{
			user_core.BatchGetUserRequest_WithField_sensitive_field,
		},
	}

	objectProfiles, err := c.client.BatchGetUser(ctx2, param)
	if err != nil {
		return nil, err
	}

	if objectProfiles == nil || len(objectProfiles.Users) == 0 {
		return nil, ErrUserNotFound
	}

	return c.parseUser(objectProfiles.Users[0]), nil
}

func (c *RPCClient) parseUser(u *user_core.User) *User {
	if u == nil {
		return nil
	}
	var registerAt int64
	if u.Meta != nil {
		registerAt = u.Meta.RegisterAt
	} else {
		registerAt = time.Now().Unix()
	}

	var phoneNo string
	if u.Sensitive != nil {
		phoneNo = c.desensitizePhoneNum(u.Sensitive.PhoneNo)
	}
	return &User{
		RegisterAt: registerAt,
		PhoneNo:    phoneNo,
	}
}

const PhoneNum = 14

func (c *RPCClient) desensitizePhoneNum(phoneNum string) string {
	if len(phoneNum) != PhoneNum {
		return phoneNum
	}
	return phoneNum[:6] + "****" + phoneNum[10:]
}
