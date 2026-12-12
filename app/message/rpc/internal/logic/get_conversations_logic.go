package logic

import (
	"strings"

	model2 "esx/app/message/rpc/internal/model"
	"esx/app/user/rpc/userservice"
	pb "esx/kitex_gen/message"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 获取会话列表
func (l *Logic) GetConversations(in *pb.GetConversationsReq) (*pb.GetConversationsResp, error) {
	if in == nil || in.UserId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	page, pageSize := normalizePage(in.Page, in.PageSize)
	rows, total, err := l.svcCtx.ConversationModel.FindByUser(l.ctx, in.UserId, page, pageSize)
	if err != nil {
		l.Errorw("ConversationModel.FindByUser failed", logging.Field("err", err.Error()))
		return nil, errx.Wrap(err, errx.SystemError)
	}
	targetIDs := uniqueConversationTargetIDs(rows)
	profiles := make(map[int64]*userservice.UserCard, len(targetIDs))
	if len(targetIDs) > 0 {
		if l.svcCtx.UserService == nil {
			l.Error("UserService is not configured")
			return nil, errx.NewWithCode(errx.SystemError)
		}
		users, err := l.svcCtx.UserService.BatchGetUserCards(l.ctx, &userservice.BatchGetUserCardsReq{UserIds: targetIDs})
		if err != nil {
			l.Errorw("UserService.BatchGetUserCards failed", logging.Field("err", err.Error()))
			return nil, errx.Wrap(err, errx.SystemError)
		}
		if users == nil {
			l.Error("UserService.BatchGetUserCards returned a nil response")
			return nil, errx.NewWithCode(errx.SystemError)
		}
		for _, profile := range users.Users {
			if profile != nil && profile.Id > 0 {
				profiles[profile.Id] = profile
			}
		}
	}
	items := make([]*pb.ConversationInfo, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		item := toConversationInfo(row)
		if profile := profiles[row.TargetUserId]; profile != nil {
			item.TargetUserName = conversationDisplayName(profile)
			item.TargetUserAvatar = profile.AvatarUrl
		}
		items = append(items, item)
	}
	return &pb.GetConversationsResp{Conversations: items, Total: total}, nil
}

// uniqueConversationTargetIDs 收集会话对方的用户 ID 并去重，用于批量查询资料卡。
func uniqueConversationTargetIDs(rows []*model2.Conversation) []int64 {
	ids := make([]int64, 0, len(rows))
	seen := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		if row == nil || row.TargetUserId <= 0 {
			continue
		}
		if _, exists := seen[row.TargetUserId]; exists {
			continue
		}
		seen[row.TargetUserId] = struct{}{}
		ids = append(ids, row.TargetUserId)
	}
	return ids
}

// conversationDisplayName 优先使用昵称，没有昵称时回退到用户名。
func conversationDisplayName(profile *userservice.UserCard) string {
	if profile == nil {
		return ""
	}
	if nickname := strings.TrimSpace(profile.Nickname); nickname != "" {
		return nickname
	}
	return strings.TrimSpace(profile.Username)
}
