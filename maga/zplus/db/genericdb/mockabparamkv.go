package genericdb

import (
	"context"

	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type mockAbParamKV[T any] struct {
	value T
}

func (m *mockAbParamKV[T]) Get(ctx context.Context, k zplusUser.AbID) (T, error) {
	return m.value, nil
}

func (m *mockAbParamKV[T]) Set(ctx context.Context, k zplusUser.AbID, v T) error {
	return nil
}

func (m *mockAbParamKV[T]) Del(ctx context.Context, k zplusUser.AbID) error {
	return nil
}

func NewMockAbParamKV[T any](value T) *mockAbParamKV[T] {
	res := &mockAbParamKV[T]{
		value: value,
	}
	return res
}
