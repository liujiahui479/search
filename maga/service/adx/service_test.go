package adx

import (
	"context"
	"errors"
	"testing"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/ad_slot_check"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type fakeGraphScheduler struct {
	response *model.FrameworkContext
	err      error
	scene    string
}

func (f *fakeGraphScheduler) Run(_ context.Context, scene string, _ *model.FrameworkContext) (*model.FrameworkContext, error) {
	f.scene = scene
	return f.response, f.err
}

func TestCheckAdSlotFailOpenOnSchedulerError(t *testing.T) {
	scheduler := &fakeGraphScheduler{err: errors.New("scheduler timeout")}
	service := &AdAssignerService{scheduler: scheduler}

	resp, err := service.CheckAdSlot(context.Background(), &ad_slot_check.CheckAdSlotRequest{
		MemberID:      typeconv.ToPointer(int64(42)),
		PositionID:    typeconv.ToPointer("172108"),
		ClientVersion: typeconv.ToPointer("10.104.0"),
	})

	if err != nil {
		t.Fatalf("CheckAdSlot() error = %v, want nil", err)
	}
	if resp == nil || !resp.GetIsFilled() {
		t.Fatalf("CheckAdSlot() response = %+v, want fail-open filled response", resp)
	}
	if scheduler.scene != "ad_slot_check" {
		t.Fatalf("scheduler scene = %q, want ad_slot_check", scheduler.scene)
	}
}
