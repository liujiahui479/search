package followtopic

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-topic-go/topic_go_thrift/follow"
	"github.com/chenyanchen/breaker"
)

type followBreaker struct {
	breaker breaker.Breaker
	service follow.FollowService
}

func NewBreaker(service follow.FollowService) *followBreaker {
	return &followBreaker{
		breaker: breaker.NewGoogleBreaker(),
		service: service,
	}
}

func (f *followBreaker) GetFollowedTopicIds(ctx context.Context, params *follow.GetFollowedTopicIdsParam) (r []int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.GetFollowedTopicIds(ctx, params)
		return innerErr
	})
	return
}

func (f *followBreaker) MgetFollowedTopicIds(ctx context.Context, params *follow.BatchGetFollowedTopicIdsParam) (r map[int64][]int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.MgetFollowedTopicIds(ctx, params)
		return innerErr
	})
	return
}

func (f *followBreaker) GetFollowedTopicIdsWithTime(ctx context.Context, params *follow.GetFollowedTopicIdsWithTimeParam) (r []*follow.FollowedDetail, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.GetFollowedTopicIdsWithTime(ctx, params)
		return innerErr
	})
	return
}

func (f *followBreaker) GetTopicFollows(ctx context.Context, params *follow.GetTopicFollowParam) (r []*follow.MemberFolowedItem, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.GetTopicFollows(ctx, params)
		return innerErr
	})
	return
}

//nolint:stylecheck
func (f *followBreaker) IsFollowed(ctx context.Context, member_id int64, topic_id int64) (r bool, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.IsFollowed(ctx, member_id, topic_id)
		return innerErr
	})
	return
}

func (f *followBreaker) IsFollowingTopics(ctx context.Context, param *follow.IsFollowingTopicsParam) (r []bool, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.IsFollowingTopics(ctx, param)
		return innerErr
	})
	return
}

func (f *followBreaker) FollowTopic(ctx context.Context, param *follow.FollowTopicParam) (r int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.FollowTopic(ctx, param)
		return innerErr
	})
	return
}

func (f *followBreaker) FollowTopics(ctx context.Context, param *follow.FollowTopicsParam) (err error) {
	err = f.breaker.Do(func() (innerErr error) {
		err = f.service.FollowTopics(ctx, param)
		return innerErr
	})
	return
}

func (f *followBreaker) UnfollowTopic(ctx context.Context, param *follow.UnFollowTopicParam) (r int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.UnfollowTopic(ctx, param)
		return innerErr
	})
	return
}

//nolint:stylecheck
func (f *followBreaker) GetFollowedMembersCount(ctx context.Context, topic_id int64) (r int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.GetFollowedMembersCount(ctx, topic_id)
		return innerErr
	})
	return
}

//nolint:stylecheck
func (f *followBreaker) MgetGetFollowedMembersCount(ctx context.Context, topic_ids []int64) (r []int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.MgetGetFollowedMembersCount(ctx, topic_ids)
		return innerErr
	})
	return
}

//nolint:stylecheck
func (f *followBreaker) GetFollowedTopicsCount(ctx context.Context, member_id int64) (r int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.GetFollowedTopicsCount(ctx, member_id)
		return innerErr
	})
	return
}

//nolint:stylecheck
func (f *followBreaker) MgetFollowedTopicsCounts(ctx context.Context, member_ids []int64) (r []int64, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.MgetFollowedTopicsCounts(ctx, member_ids)
		return innerErr
	})
	return
}

func (f *followBreaker) GetFollowedMemberIds(ctx context.Context, param *follow.GetFollowedMemberIdsParam) (r *follow.GetFollowedMemberIdsResponse, err error) {
	err = f.breaker.Do(func() (innerErr error) {
		r, innerErr = f.service.GetFollowedMemberIds(ctx, param)
		return innerErr
	})
	return
}
