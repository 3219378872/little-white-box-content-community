package logic

import (
	"encoding/json"
	"strings"

	"esx/app/content/rpc/internal/model"
	pb "esx/kitex_gen/content"
	"esx/pkg/errx"
	"esx/pkg/event"
	"esx/pkg/idempotencyx"
	"esx/pkg/mqx"
	"esx/pkg/visibilityx"

	"esx/pkg/logging"
)

// DeletePost 删除帖子（软删除，status=2）：幂等重放 → 读取并鉴权 → 事务内 CAS 删除并写 outbox → 清缓存。
func (l *Logic) DeletePost(in *pb.DeletePostReq) (*pb.DeletePostResp, error) {
	if in.PostId <= 0 || in.AuthorId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	idem, err := deletePostIdempotency(in)
	if err != nil {
		return nil, err
	}
	_, found, err := l.replayPostCommand(idem)
	if err != nil {
		return nil, err
	}
	if found {
		return &pb.DeletePostResp{}, nil
	}

	post, err := loadOwnedPost(l.ctx, l.Logger, l.svcCtx, in.PostId, in.AuthorId, in.ExpectedRevision)
	if err != nil {
		return nil, err
	}
	// 删除事件只携带身份与新修订号，下游据此下架帖子。
	outboxEvent, err := buildPostOutboxEvent(mqx.TopicPostDelete, event.PostEvent{
		Type:     event.PostEventDeleted,
		PostID:   post.Id,
		AuthorID: post.AuthorId,
		Revision: post.Revision + 1,
	})
	if err != nil {
		l.Errorw("build post-deleted event failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}
	err = l.applyPostChange("delete", model.PostChange{
		PostID: post.Id, ExpectedRevision: in.ExpectedRevision,
		Fields: map[string]any{"status": visibilityx.DeletedStatus},
		Event:  outboxEvent, Idempotency: idem, Result: post.Revision + 1,
	})
	if err != nil {
		return nil, err
	}

	return &pb.DeletePostResp{}, nil
}

// deletePostIdempotency 以帖子、作者与期望修订号作为删除命令摘要。
func deletePostIdempotency(in *pb.DeletePostReq) (idempotencyx.IdempotencyRecord, error) {
	key := strings.TrimSpace(in.GetIdempotencyKey())
	payload, err := json.Marshal(struct {
		PostID           int64 `json:"post_id"`
		AuthorID         int64 `json:"author_id"`
		ExpectedRevision int64 `json:"expected_revision"`
	}{in.PostId, in.AuthorId, in.ExpectedRevision})
	if err != nil {
		return idempotencyx.IdempotencyRecord{}, errx.NewWithCode(errx.ParamError)
	}
	row := idempotencyx.IdempotencyRecord{Scope: "post:delete", UserID: in.AuthorId,
		Key: key, CommandHash: idempotencyx.CommandHash(string(payload))}
	if !row.Valid() {
		return idempotencyx.IdempotencyRecord{}, errx.NewWithCode(errx.ParamError)
	}
	return row, nil
}
