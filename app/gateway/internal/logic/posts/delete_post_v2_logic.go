package posts

import (
	"esx/app/content/rpc/contentservice"
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// DeletePostV2 删除当前用户自己的帖子，要求携带期望版本号。
func (l *Logic) DeletePostV2(req *types.DeletePostV2Req) (resp *types.DeletePostResp, err error) {
	// CORE-013：v2 写接口强制乐观锁，缺失或为 0 一律按参数错误拒绝。
	if req.ExpectedRevision <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}

	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.ContentService.DeletePost(l.ctx, &contentservice.DeletePostReq{
		PostId:           req.PostId,
		AuthorId:         userId,
		ExpectedRevision: req.ExpectedRevision,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "ContentService.DeletePost", err, logging.Field("postId", req.PostId))
	}

	return &types.DeletePostResp{}, nil
}
