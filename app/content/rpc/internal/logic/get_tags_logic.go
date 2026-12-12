package logic

import (
	pb "esx/kitex_gen/content"
	"esx/pkg/errx"
	"esx/pkg/pageutil"

	"esx/pkg/logging"
)

// GetTags 获取标签列表（按帖子数降序）
func (l *Logic) GetTags(in *pb.GetTagsReq) (*pb.GetTagsResp, error) {
	limit := int(pageutil.ClampPageSizeTo(in.Limit, 20, maxTagListLimit))

	tags, err := l.svcCtx.TagModel.FindList(l.ctx, limit)
	if err != nil {
		l.Errorw("TagModel.FindList failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}

	tagInfos := make([]*pb.TagInfo, 0, len(tags))
	for _, t := range tags {
		tagInfos = append(tagInfos, TagToTagInfo(t))
	}

	return &pb.GetTagsResp{
		Tags: tagInfos,
	}, nil
}
