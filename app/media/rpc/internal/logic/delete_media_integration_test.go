//go:build integration

package logic

import (
	"context"
	"encoding/json"
	pb "esx/kitex_gen/media"
	"esx/pkg/errx"
	"esx/pkg/event"
	"esx/pkg/mqx"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeleteMedia_Integration(t *testing.T) {
	ctx := context.Background()

	t.Run("成功软删并同事务写 outbox", func(t *testing.T) {
		id := insertTestMedia(t, 3001, 1)
		l := New(ctx, testSvcCtx)
		_, err := l.DeleteMedia(&pb.DeleteMediaReq{MediaId: id, UserId: 3001})
		require.NoError(t, err)

		gl := New(ctx, testSvcCtx)
		_, err = gl.GetMedia(&pb.GetMediaReq{MediaId: id})
		assertBizError(t, err, errx.MediaNotFound)

		// 只统计本次媒体的清理事件，原图和缩略图各一条。
		rows, err := testEnv.DB.QueryContext(ctx, `SELECT payload FROM event_outbox WHERE topic = ? AND message_key <> ''`, mqx.TopicMediaDelete)
		require.NoError(t, err)
		defer rows.Close()
		var keys []string
		for rows.Next() {
			var payload []byte
			var msg event.MediaDeletedEvent
			require.NoError(t, rows.Scan(&payload))
			require.NoError(t, json.Unmarshal(payload, &msg))
			if msg.MediaID == id {
				keys = append(keys, msg.S3ObjectKey)
			}
		}
		require.NoError(t, rows.Err())
		require.ElementsMatch(t, []string{"test/obj.jpg", "thumb/test.jpg"}, keys)
	})

	t.Run("user_id 不匹配返 PermissionDenied", func(t *testing.T) {
		id := insertTestMedia(t, 3002, 1)
		l := New(ctx, testSvcCtx)
		_, err := l.DeleteMedia(&pb.DeleteMediaReq{MediaId: id, UserId: 9999})
		assertBizError(t, err, errx.PermissionDenied)
	})

	t.Run("不存在返 MediaNotFound", func(t *testing.T) {
		l := New(ctx, testSvcCtx)
		_, err := l.DeleteMedia(&pb.DeleteMediaReq{MediaId: 99999999, UserId: 3003})
		assertBizError(t, err, errx.MediaNotFound)
	})

	t.Run("重复删除幂等", func(t *testing.T) {
		id := insertTestMedia(t, 3004, 1)
		l := New(ctx, testSvcCtx)
		_, err := l.DeleteMedia(&pb.DeleteMediaReq{MediaId: id, UserId: 3004})
		require.NoError(t, err)
		_, err = l.DeleteMedia(&pb.DeleteMediaReq{MediaId: id, UserId: 3004})
		require.NoError(t, err, "重复删除应幂等不报错")
	})

	t.Run("非法参数", func(t *testing.T) {
		l := New(ctx, testSvcCtx)
		_, err := l.DeleteMedia(&pb.DeleteMediaReq{MediaId: 0, UserId: 1})
		assertBizError(t, err, errx.ParamError)
	})
}
