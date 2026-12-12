package logic

import (
	"context"
	"testing"

	"esx/app/interaction/rpc/internal/model"
	"esx/app/interaction/rpc/internal/svc"
	pb "esx/kitex_gen/interaction"
	"esx/pkg/errx"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// commandResult 只提供事务结果。关系、计数与事件的一致性由 MySQL 集成测试验证。
type commandResult struct {
	err error
}

func (c commandResult) SetLike(context.Context, int64, int64, int64, bool, model.EventBuilder) (int64, error) {
	return 10, c.err
}

func (c commandResult) SetFavorite(context.Context, int64, int64, bool, model.EventBuilder) (int64, error) {
	return 20, c.err
}

func TestInteractionCommitBoundary(t *testing.T) {
	for _, tc := range []struct {
		name        string
		commandErr  error
		wantFailure bool
	}{
		{"transaction failed", assert.AnError, true},
		{"no change", model.ErrNoStateChange, false},
		{"cache failure after commit", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			likes := new(mockLikeRecordModel)
			favorites := new(mockFavoriteModel)
			if tc.commandErr == nil {
				likes.On("InvalidateLikeRecordCache", mock.Anything, int64(10), int64(1), int64(100), int64(1)).Return(assert.AnError).Twice()
				favorites.On("InvalidateFavoriteCache", mock.Anything, int64(20), int64(1), int64(100)).Return(assert.AnError).Twice()
			}
			service := &svc.ServiceContext{
				LikeRecordModel: likes, FavoriteModel: favorites,
				InteractionCommands: commandResult{tc.commandErr}, ContentService: &fakeContentService{},
			}
			logic := New(context.Background(), service)
			check := func(resp any, err error) {
				t.Helper()
				if tc.wantFailure {
					require.Nil(t, resp)
					require.True(t, errx.Is(err, errx.SystemError))
				} else {
					require.NoError(t, err)
					require.NotNil(t, resp)
				}
			}
			check(logic.Like(&pb.LikeReq{UserId: 1, TargetId: 100, TargetType: 1}))
			check(logic.Favorite(&pb.FavoriteReq{UserId: 1, PostId: 100}))
			// 取消操作在原目标下线或内容服务不可用时仍可执行。
			service.ContentService = nil
			check(logic.Unlike(&pb.UnlikeReq{UserId: 1, TargetId: 100, TargetType: 1}))
			check(logic.Unfavorite(&pb.UnfavoriteReq{UserId: 1, PostId: 100}))
			likes.AssertExpectations(t)
			favorites.AssertExpectations(t)
		})
	}
}
