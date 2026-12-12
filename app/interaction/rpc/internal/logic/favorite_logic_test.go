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

type mockFavoriteModel struct {
	mock.Mock
}

func (m *mockFavoriteModel) FindOneByUserIdPostId(ctx context.Context, userID int64, postID int64) (*model2.Favorite, error) {
	args := m.Called(ctx, userID, postID)
	record, _ := args.Get(0).(*model2.Favorite)
	return record, args.Error(1)
}

func (m *mockFavoriteModel) FindActivePostIds(ctx context.Context, userID int64, page, pageSize int32) ([]int64, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	postIDs, _ := args.Get(0).([]int64)
	return postIDs, args.Get(1).(int64), args.Error(2)
}

func (m *mockFavoriteModel) FindFavoriteStatusByUserAndPosts(ctx context.Context, userId int64, postIds []int64) (map[int64]bool, error) {
	args := m.Called(ctx, userId, postIds)
	result, _ := args.Get(0).(map[int64]bool)
	return result, args.Error(1)
}

func (m *mockFavoriteModel) InvalidateFavoriteCache(ctx context.Context, id, userId, postId int64) error {
	return m.Called(ctx, id, userId, postId).Error(0)
}

func TestFavoriteLogic_Favorite_UnpublishedPost(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{
		ContentService: &fakeContentService{assertFn: func(_ context.Context, in *contentservice.AssertInteractableReq) (*contentservice.AssertInteractableResp, error) {
			if in.TargetType != 1 || in.TargetId != 100 {
				t.Fatalf("unexpected target %+v", in)
			}
			return nil, errx.NewWithCode(errx.ContentNotFound)
		}},
	})
	_, err := logic.Favorite(&pb.FavoriteReq{UserId: 1, PostId: 100})
	require.Error(t, err)
	assert.True(t, errx.Is(err, errx.ContentNotFound))
}

func TestFavoriteLogic_Favorite_InvalidParam(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{})

	cases := []*pb.FavoriteReq{
		{UserId: 0, PostId: 100},
		{UserId: 1, PostId: 0},
		{UserId: -1, PostId: 100},
	}
	for _, req := range cases {
		_, err := logic.Favorite(req)
		require.Error(t, err)
		assert.True(t, errx.Is(err, errx.ParamError))
	}
}

func TestUnfavoriteLogic_Unfavorite_InvalidParam(t *testing.T) {
	logic := New(context.Background(), &svc.ServiceContext{})

	cases := []*pb.UnfavoriteReq{
		{UserId: 0, PostId: 100},
		{UserId: 1, PostId: 0},
		{UserId: -1, PostId: 100},
	}
	for _, req := range cases {
		_, err := logic.Unfavorite(req)
		require.Error(t, err)
		assert.True(t, errx.Is(err, errx.ParamError))
	}
}
