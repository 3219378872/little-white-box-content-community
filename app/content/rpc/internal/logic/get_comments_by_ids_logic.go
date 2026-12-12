package logic

import (
	"errors"

	"esx/app/content/rpc/internal/model"
	"esx/pkg/errx"
	"esx/pkg/visibilityx"

	pb "esx/kitex_gen/content"
)

// GetCommentsByIds 按 ID 批量返回某帖子下仍有效的评论；帖子不可见时整体返回内容不存在。
func (l *Logic) GetCommentsByIds(in *pb.GetCommentsByIdsReq) (*pb.GetCommentsByIdsResp, error) {
	if in == nil || in.PostId <= 0 || len(in.Ids) == 0 || len(in.Ids) > 80 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	for _, id := range in.Ids {
		if id <= 0 {
			return nil, errx.NewWithCode(errx.ParamError)
		}
	}
	post, err := l.svcCtx.PostModel.FindPostById(l.ctx, in.PostId)
	if errors.Is(err, model.ErrNotFound) {
		return nil, errx.NewWithCode(errx.ContentNotFound)
	}
	if err != nil {
		return nil, errx.NewWithCode(errx.SystemError)
	}
	if !visibilityx.IsPublished(int32(post.Status)) {
		return nil, errx.NewWithCode(errx.ContentNotFound)
	}
	comments, err := l.svcCtx.CommentModel.FindActiveByIds(l.ctx, in.PostId, in.Ids)
	if err != nil {
		return nil, errx.NewWithCode(errx.SystemError)
	}
	out := &pb.GetCommentsByIdsResp{Comments: []*pb.CommentInfo{}}
	for _, comment := range comments {
		if comment.PostId == in.PostId && comment.Status == 1 {
			out.Comments = append(out.Comments, CommentToCommentInfo(comment))
		}
	}
	return out, nil
}
