package logic

import (
	"encoding/json"

	"esx/app/assistant/internal/store"
	"esx/app/assistant/internal/tool"
	"esx/pkg/errx"

	"esx/app/assistant/internal/runtime"
	pb "esx/kitex_gen/assistant"
)

// SubscribeRunEvents 推送 run 事件流；回答展示在发送前按当前可见性重新校验来源。
func (l *Logic) SubscribeRunEvents(in *pb.SubscribeRunEventsReq, stream pb.AssistantService_SubscribeRunEventsServer) error {
	if in == nil {
		return requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return err
	}
	if l.svcCtx == nil || l.svcCtx.Store == nil {
		return unavailableUntilStore()
	}
	ctx := l.ctx
	if stream != nil {
		ctx = stream.Context()
	}
	return runtime.Subscribe(ctx, l.svcCtx.Store, in.UserId, in.RunId, in.AfterSeq, func(ev *pb.RunEvent) error {
		if ev.AnswerPresentationJson != "" {
			var answer store.AnswerPresentation
			if err := json.Unmarshal([]byte(ev.AnswerPresentationJson), &answer); err != nil {
				return err
			}
			msg, err := l.svcCtx.Store.GetMessage(ctx, in.UserId, answer.MessageID)
			if err != nil || msg.DeletedAtMs > 0 {
				return errx.NewWithCode(errx.NotFound)
			}
			tool.RevalidatePresentation(ctx, tool.Clients{Content: l.svcCtx.ContentService, Store: l.svcCtx.Store}, in.UserId, &answer)
			raw, err := json.Marshal(answer)
			if err != nil {
				return err
			}
			ev.AnswerPresentationJson = string(raw)
		}
		return stream.Send(ev)
	})
}
