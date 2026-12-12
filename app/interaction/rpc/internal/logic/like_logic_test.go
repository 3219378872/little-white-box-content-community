package logic

import (
	"context"
	"esx/app/content/rpc/contentservice"
	model2 "esx/app/interaction/rpc/internal/model"
	"esx/app/interaction/rpc/internal/svc"
	pb "esx/kitex_gen/interaction"
	"testing"

	"esx/pkg/errx"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockLikeRecordModel struct {
	mock.Mock
}

func (m *mockLikeRecordModel) FindOneByUserIdTargetIdTargetType(ctx context.Context, userID int64, targetID int64, targetType int64) (*model2.LikeRecord, error) {
	args := m.Called(ctx, userID, targetID, targetType)
	record, _ := args.Get(0).(*model2.LikeRecord)
	return record, args.Error(1)
}

func (m *mockLikeRecordModel) InvalidateLikeRecordCache(ctx context.Context, id, userId, targetId, targetType int64) error {
	args := m.Called(ctx, id, userId, targetId, targetType)
	return args.Error(0)
}

func (m *mockLikeRecordModel) FindStatusByUserAndTargets(ctx context.Context, userId int64, targetIds []int64, targetType int64) (map[int64]bool, error) {
	args := m.Called(ctx, userId, targetIds, targetType)
	result, _ := args.Get(0).(map[int64]bool)
	return result, args.Error(1)
}

func (m *mockLikeRecordModel) FindActiveTargetIds(ctx context.Context, userID, targetType int64, page, pageSize int32) ([]int64, int64, error) {
	args := m.Called(ctx, userID, targetType, page, pageSize)
	ids, _ := args.Get(0).([]int64)
	return ids, args.Get(1).(int64), args.Error(2)
}

func TestLikeLogic_Like_UnpublishedTarget(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{
		ContentService: &fakeContentService{assertFn: func(_ context.Context, _ *contentservice.AssertInteractableReq) (*contentservice.AssertInteractableResp, error) {
			return nil, errx.NewWithCode(errx.ContentNotFound)
		}},
	})
	_, err := logic.Like(&pb.LikeReq{UserId: 1, TargetId: 100, TargetType: 1})
	require.Error(t, err)
	assert.True(t, errx.Is(err, errx.ContentNotFound))
}

func TestLikeLogic_Like_CommentOnUnpublishedParent(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{
		ContentService: &fakeContentService{assertFn: func(_ context.Context, in *contentservice.AssertInteractableReq) (*contentservice.AssertInteractableResp, error) {
			if in.TargetType != 2 || in.TargetId != 21 {
				t.Fatalf("unexpected target %+v", in)
			}
			return nil, errx.NewWithCode(errx.ContentNotFound)
		}},
	})
	_, err := logic.Like(&pb.LikeReq{UserId: 1, TargetId: 21, TargetType: 2})
	require.Error(t, err)
	assert.True(t, errx.Is(err, errx.ContentNotFound))
}

func TestLikeLogic_Like_InvalidParam(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{})

	cases := []*pb.LikeReq{
		{UserId: 0, TargetId: 100, TargetType: 1},
		{UserId: 1, TargetId: 0, TargetType: 1},
		{UserId: -1, TargetId: 100, TargetType: 1},
	}
	for _, req := range cases {
		_, err := logic.Like(req)
		require.Error(t, err)
		assert.True(t, errx.Is(err, errx.ParamError))
	}
}

func TestUnlikeLogic_Unlike_InvalidParam(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{})

	cases := []*pb.UnlikeReq{
		{UserId: 0, TargetId: 100, TargetType: 1},
		{UserId: 1, TargetId: 0, TargetType: 1},
		{UserId: -1, TargetId: 100, TargetType: 1},
	}
	for _, req := range cases {
		_, err := logic.Unlike(req)
		require.Error(t, err)
		assert.True(t, errx.Is(err, errx.ParamError))
	}
}
