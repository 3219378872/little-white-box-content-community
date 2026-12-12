//go:build integration

package logic

import (
	"context"
	"database/sql"
	"esx/app/media/rpc/internal/model"
	pb "esx/kitex_gen/media"
	"esx/pkg/errx"
	"esx/pkg/idempotencyx"
	"esx/pkg/util"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func insertTestMedia(t *testing.T, userId, status int64) int64 {
	t.Helper()
	id, err := util.NextID()
	require.NoError(t, err)
	row := &model.Media{
		Id:                 id,
		ThumbnailObjectKey: sql.NullString{String: "thumb/test.jpg", Valid: true},
		FileSize:           123,
		UserId:             userId,
		FileName:           "test.jpg",
		FileType:           "image",
		Url:                "http://example.com/test.jpg",
		StorageType:        3,
		Status:             status,
		ObjectKey:          sql.NullString{String: "test/obj.jpg", Valid: true},
		Bucket:             sql.NullString{String: "xbh-media-test", Valid: true},
	}
	result, err := testSvcCtx.MediaCommandModel.CreateMedia(t.Context(), row, idempotencyx.IdempotencyRecord{})
	require.NoError(t, err)
	require.True(t, result.Created)
	require.Equal(t, id, result.MediaID)
	return id
}

func TestGetMedia_Integration(t *testing.T) {
	ctx := context.Background()

	t.Run("成功获取", func(t *testing.T) {
		id := insertTestMedia(t, 1001, 1)
		l := New(ctx, testSvcCtx)
		resp, err := l.GetMedia(&pb.GetMediaReq{MediaId: id})
		require.NoError(t, err)
		assert.Equal(t, id, resp.Media.Id)
		assert.Equal(t, int64(1001), resp.Media.UserId)
	})

	t.Run("id 非法", func(t *testing.T) {
		l := New(ctx, testSvcCtx)
		_, err := l.GetMedia(&pb.GetMediaReq{MediaId: 0})
		assertBizError(t, err, errx.ParamError)
	})

	t.Run("不存在返 MediaNotFound", func(t *testing.T) {
		l := New(ctx, testSvcCtx)
		_, err := l.GetMedia(&pb.GetMediaReq{MediaId: 99999999})
		assertBizError(t, err, errx.MediaNotFound)
	})

	t.Run("软删返 MediaNotFound", func(t *testing.T) {
		id := insertTestMedia(t, 1002, 0)
		l := New(ctx, testSvcCtx)
		_, err := l.GetMedia(&pb.GetMediaReq{MediaId: id})
		assertBizError(t, err, errx.MediaNotFound)
	})
}

func TestCreateMediaPersistsObjectKeys(t *testing.T) {
	id := insertTestMedia(t, 1080, 1)
	stored, err := testSvcCtx.MediaModel.FindOne(t.Context(), id)
	require.NoError(t, err)
	require.Equal(t, sql.NullString{String: "test/obj.jpg", Valid: true}, stored.ObjectKey)
	require.Equal(t, sql.NullString{String: "thumb/test.jpg", Valid: true}, stored.ThumbnailObjectKey)
	require.Equal(t, int64(123), stored.FileSize)
}
