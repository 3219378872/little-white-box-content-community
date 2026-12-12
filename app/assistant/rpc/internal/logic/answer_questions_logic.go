package logic

import (
	"encoding/json"

	"esx/app/assistant/internal/runtime"
	"esx/app/assistant/internal/store"
	"esx/pkg/errx"

	pb "esx/kitex_gen/assistant"
)

// AnswerQuestions 解码回答 JSON 后提交，返回更新后的追问。
func (l *Logic) AnswerQuestions(in *pb.AnswerQuestionsReq) (*pb.AnswerQuestionsResp, error) {
	if in == nil {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Store == nil {
		return nil, unavailableUntilStore()
	}
	var answers []store.QuestionAnswer
	if err := json.Unmarshal([]byte(in.AnswersJson), &answers); err != nil {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	question, err := runtime.AnswerQuestions(l.ctx, l.svcCtx.Store, in.UserId, in.RunId, in.QuestionRequestId, in.RequestId, answers)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(question)
	if err != nil {
		return nil, err
	}
	return &pb.AnswerQuestionsResp{QuestionRequestJson: string(raw)}, nil
}
