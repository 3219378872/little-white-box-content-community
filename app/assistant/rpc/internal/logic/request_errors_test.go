package logic

import (
	"testing"

	"esx/app/assistant/rpc/internal/svc"
	pb "esx/kitex_gen/assistant"
	"esx/pkg/errx"
)

func TestAssistantRequestErrorsPrecedeMissingDependencies(t *testing.T) {
	l := New(t.Context(), &svc.ServiceContext{})
	check := func(action string, err error, code int) {
		t.Helper()
		if !errx.Is(err, code) {
			t.Errorf("%s: got %v, want code %d", action, err, code)
		}
	}
	_, err := l.AddMemory(nil)
	check("missing memory request", err, errx.LoginRequired)
	_, err = l.PostMessage(nil)
	check("missing message", err, errx.LoginRequired)
	check("missing subscription", l.SubscribeRunEvents(nil, nil), errx.LoginRequired)
	_, err = l.AnswerQuestions(nil)
	check("missing answers", err, errx.ParamError)
	_, err = l.AnswerQuestions(&pb.AnswerQuestionsReq{})
	check("unsigned answers", err, errx.LoginRequired)
	_, err = l.SubmitRecommendFeedback(&pb.SubmitRecommendFeedbackReq{UserId: 1})
	check("incomplete feedback", err, errx.ParamError)
	_, err = l.PostMessage(&pb.PostMessageReq{UserId: 1})
	check("message without acceptor", err, errx.ServiceUnavailable)
}
