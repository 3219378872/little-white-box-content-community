package fanout

import (
	"context"
	"errors"
	"testing"

	"github.com/cloudwego/kitex/client/callopt"

	"esx/app/feed/internal/model"
	"esx/app/user/rpc/userservice"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- mocks ---

type mockOutboxModel struct{ mock.Mock }

func (m *mockOutboxModel) InsertIgnore(ctx context.Context, row *model.FeedOutbox) error {
	return m.Called(ctx, row).Error(0)
}

type mockInboxModel struct{ mock.Mock }

func (m *mockInboxModel) BatchInsertIgnore(ctx context.Context, rows []*model.FeedInbox) (int64, error) {
	args := m.Called(ctx, rows)
	return args.Get(0).(int64), args.Error(1)
}

type mockUserService struct{ mock.Mock }

func (m *mockUserService) GetUser(ctx context.Context, in *userservice.GetUserReq, opts ...callopt.Option) (*userservice.GetUserResp, error) {
	args := m.Called(ctx, in)
	if v := args.Get(0); v != nil {
		return v.(*userservice.GetUserResp), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockUserService) GetFollowers(ctx context.Context, in *userservice.GetFollowersReq, opts ...callopt.Option) (*userservice.GetFollowersResp, error) {
	args := m.Called(ctx, in)
	if v := args.Get(0); v != nil {
		return v.(*userservice.GetFollowersResp), args.Error(1)
	}
	return nil, args.Error(1)
}

// --- tests ---

func TestFanout_SmallV_WritesInboxAndOutbox(t *testing.T) {
	outbox := new(mockOutboxModel)
	inbox := new(mockInboxModel)
	userSvc := new(mockUserService)
	event := PostPublished{PostId: 1001, AuthorId: 9, CreatedAt: 1710000000000}

	userSvc.On("GetUser", mock.Anything, &userservice.GetUserReq{UserId: 9}).
		Return(&userservice.GetUserResp{User: &userservice.UserInfo{Id: 9, FollowerCount: 99}}, nil).Once()
	outbox.On("InsertIgnore", mock.Anything, &model.FeedOutbox{AuthorId: 9, PostId: 1001, CreatedAt: 1710000000000}).
		Return(nil).Once()
	userSvc.On("GetFollowers", mock.Anything, &userservice.GetFollowersReq{UserId: 9, Page: 1, PageSize: 500}).
		Return(&userservice.GetFollowersResp{Users: []*userservice.UserInfo{{Id: 1}, {Id: 2}, {Id: 3}}}, nil).Once()
	inbox.On("BatchInsertIgnore", mock.Anything, mock.MatchedBy(func(rows []*model.FeedInbox) bool {
		return len(rows) == 3 && rows[0].UserId == 1 && rows[1].UserId == 2 && rows[2].UserId == 3
	})).Return(int64(3), nil).Once()

	pushed, err := HandlePostPublished(context.Background(), outbox, inbox, userSvc, 10000, 500, event)

	require.NoError(t, err)
	require.Equal(t, int64(3), pushed)
}

func TestFanout_BigV_OutboxOnly(t *testing.T) {
	outbox := new(mockOutboxModel)
	inbox := new(mockInboxModel)
	userSvc := new(mockUserService)
	event := PostPublished{PostId: 1001, AuthorId: 9, CreatedAt: 1710000000000}

	userSvc.On("GetUser", mock.Anything, &userservice.GetUserReq{UserId: 9}).
		Return(&userservice.GetUserResp{User: &userservice.UserInfo{Id: 9, FollowerCount: 10000}}, nil).Once()
	outbox.On("InsertIgnore", mock.Anything, &model.FeedOutbox{AuthorId: 9, PostId: 1001, CreatedAt: 1710000000000}).
		Return(nil).Once()

	pushed, err := HandlePostPublished(context.Background(), outbox, inbox, userSvc, 10000, 500, event)

	require.NoError(t, err)
	require.Zero(t, pushed)
	inbox.AssertNotCalled(t, "BatchInsertIgnore", mock.Anything, mock.Anything)
}

func TestFanout_UserRPCFailure_ReturnsError(t *testing.T) {
	outbox := new(mockOutboxModel)
	inbox := new(mockInboxModel)
	userSvc := new(mockUserService)
	event := PostPublished{PostId: 1001, AuthorId: 9, CreatedAt: 1710000000000}

	userSvc.On("GetUser", mock.Anything, mock.Anything).
		Return(nil, errors.New("rpc unavailable")).Once()

	_, err := HandlePostPublished(context.Background(), outbox, inbox, userSvc, 10000, 500, event)

	require.Error(t, err)
}

func TestFanout_PaginatesFollowers(t *testing.T) {
	outbox := new(mockOutboxModel)
	inbox := new(mockInboxModel)
	userSvc := new(mockUserService)
	event := PostPublished{PostId: 1001, AuthorId: 9, CreatedAt: 1710000000000}

	userSvc.On("GetUser", mock.Anything, &userservice.GetUserReq{UserId: 9}).
		Return(&userservice.GetUserResp{User: &userservice.UserInfo{Id: 9, FollowerCount: 3}}, nil).Once()
	outbox.On("InsertIgnore", mock.Anything, mock.Anything).Return(nil).Once()
	userSvc.On("GetFollowers", mock.Anything, &userservice.GetFollowersReq{UserId: 9, Page: 1, PageSize: 2}).
		Return(&userservice.GetFollowersResp{Users: []*userservice.UserInfo{{Id: 1}, {Id: 2}}, Total: 3}, nil).Once()
	userSvc.On("GetFollowers", mock.Anything, &userservice.GetFollowersReq{UserId: 9, Page: 2, PageSize: 2}).
		Return(&userservice.GetFollowersResp{Users: []*userservice.UserInfo{{Id: 3}}, Total: 3}, nil).Once()
	inbox.On("BatchInsertIgnore", mock.Anything, mock.MatchedBy(func(rows []*model.FeedInbox) bool {
		return len(rows) == 3
	})).Return(int64(3), nil).Once()

	pushed, err := HandlePostPublished(context.Background(), outbox, inbox, userSvc, 10000, 2, event)

	require.NoError(t, err)
	require.Equal(t, int64(3), pushed)
}

func TestFanout_OutboxInsertFailure_ReturnsError(t *testing.T) {
	outbox := new(mockOutboxModel)
	inbox := new(mockInboxModel)
	userSvc := new(mockUserService)
	event := PostPublished{PostId: 1001, AuthorId: 9, CreatedAt: 1710000000000}

	userSvc.On("GetUser", mock.Anything, mock.Anything).
		Return(&userservice.GetUserResp{User: &userservice.UserInfo{Id: 9, FollowerCount: 99}}, nil).Once()
	outbox.On("InsertIgnore", mock.Anything, mock.Anything).
		Return(errors.New("db offline")).Once()

	_, err := HandlePostPublished(context.Background(), outbox, inbox, userSvc, 10000, 500, event)

	require.Error(t, err)
}

func TestFanout_NilUserReturnsErrorAfterOutbox(t *testing.T) {
	inbox := new(mockInboxModel)
	outbox := new(mockOutboxModel)
	userSvc := new(mockUserService)
	event := PostPublished{PostId: 1001, AuthorId: 9, CreatedAt: 1710000000000}
	userSvc.On("GetUser", mock.Anything, &userservice.GetUserReq{UserId: 9}).Return(&userservice.GetUserResp{}, nil).Once()
	outbox.On("InsertIgnore", mock.Anything, &model.FeedOutbox{AuthorId: 9, PostId: 1001, CreatedAt: 1710000000000}).Return(nil).Once()

	pushed, err := HandlePostPublished(context.Background(), outbox, inbox, userSvc, 10000, 500, event)

	// 作者资料缺失与 MQ 路径一致：outbox 已写，但不静默成功，交由调用方感知。
	require.Error(t, err)
	require.Zero(t, pushed)
	inbox.AssertNotCalled(t, "BatchInsertIgnore", mock.Anything, mock.Anything)
	outbox.AssertExpectations(t)
	userSvc.AssertExpectations(t)
}
