package logic

import (
	"context"
	model2 "esx/app/content/rpc/internal/model"
	"esx/app/content/rpc/internal/svc"

	"github.com/stretchr/testify/mock"

	"esx/pkg/util"
)

func init() {
	// 单元测试初始化雪花算法（worker=1, datacenter=1）
	_ = util.InitSnowflake(1, 1)
}

type MockPostModel struct {
	mock.Mock
}

func (m *MockPostModel) FindPostById(ctx context.Context, id int64) (*model2.Post, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model2.Post), args.Error(1)
}

func (m *MockPostModel) FindUserPostsByCursor(ctx context.Context, authorId int64, cur *model2.PostListCursor, pageSize int) ([]*model2.Post, bool, error) {
	args := m.Called(ctx, authorId, cur, pageSize)
	return args.Get(0).([]*model2.Post), args.Bool(1), args.Error(2)
}

func (m *MockPostModel) FindListByCursor(ctx context.Context, cur *model2.PostListCursor, pageSize int) ([]*model2.Post, bool, error) {
	args := m.Called(ctx, cur, pageSize)
	return args.Get(0).([]*model2.Post), args.Bool(1), args.Error(2)
}

func (m *MockPostModel) FindByIds(ctx context.Context, ids []int64) ([]*model2.Post, error) {
	args := m.Called(ctx, ids)
	return args.Get(0).([]*model2.Post), args.Error(1)
}

func (m *MockPostModel) InvalidatePostCache(context.Context, int64) error {
	return nil
}

func (m *MockPostModel) IncrViewCount(ctx context.Context, postId int64) error {
	return m.Called(ctx, postId).Error(0)
}

// ─── MockCommentModel ─────────────────────────────────────────────────────────

type MockCommentModel struct {
	mock.Mock
}

func (m *MockCommentModel) FindCommentById(ctx context.Context, id int64) (*model2.Comment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model2.Comment), args.Error(1)
}

func (m *MockCommentModel) FindByPostId(ctx context.Context, postId int64, page, pageSize, sortBy int) ([]*model2.Comment, int64, error) {
	args := m.Called(ctx, postId, page, pageSize, sortBy)
	return args.Get(0).([]*model2.Comment), args.Get(1).(int64), args.Error(2)
}

func (m *MockCommentModel) FindByParentId(ctx context.Context, parentId int64, page, pageSize int) ([]*model2.Comment, int64, error) {
	args := m.Called(ctx, parentId, page, pageSize)
	return args.Get(0).([]*model2.Comment), args.Get(1).(int64), args.Error(2)
}

func (m *MockCommentModel) FindByParentIds(ctx context.Context, postId int64, parentIds []int64, perParent int) ([]*model2.Comment, error) {
	args := m.Called(ctx, postId, parentIds, perParent)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model2.Comment), args.Error(1)
}

func (m *MockCommentModel) FindActiveByIds(ctx context.Context, postID int64, ids []int64) ([]*model2.Comment, error) {
	args := m.Called(ctx, postID, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model2.Comment), args.Error(1)
}

func (m *MockCommentModel) InvalidateCommentCache(context.Context, int64) error {
	return nil
}

// ─── MockTagModel ─────────────────────────────────────────────────────────────

type MockTagModel struct {
	mock.Mock
}

func (m *MockTagModel) FindList(ctx context.Context, limit int) ([]*model2.Tag, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]*model2.Tag), args.Error(1)
}

// ─── MockPostTagModel ─────────────────────────────────────────────────────────

type MockPostTagModel struct {
	mock.Mock
}

func (m *MockPostTagModel) FindTagNamesByPostId(ctx context.Context, postId int64) ([]string, error) {
	args := m.Called(ctx, postId)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockPostTagModel) FindTagNamesByPostIds(ctx context.Context, postIds []int64) (map[int64][]string, error) {
	args := m.Called(ctx, postIds)
	if args.Get(0) == nil {
		return map[int64][]string{}, args.Error(1)
	}
	return args.Get(0).(map[int64][]string), args.Error(1)
}

func (m *MockPostTagModel) FindPostIdsByTagName(ctx context.Context, tagName string, page, pageSize int) ([]int64, int64, error) {
	args := m.Called(ctx, tagName, page, pageSize)
	return args.Get(0).([]int64), args.Get(1).(int64), args.Error(2)
}

// ─── 辅助构造 ─────────────────────────────────────────────────────────────────

func newUnitSvcCtx(pm model2.PostModel, cm model2.CommentModel, tm model2.TagModel, ptm model2.PostTagModel) *svc.ServiceContext {
	return &svc.ServiceContext{
		PostModel:    pm,
		CommentModel: cm,
		TagModel:     tm,
		PostTagModel: ptm,
	}
}
