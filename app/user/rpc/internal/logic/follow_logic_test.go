package logic

import (
	"context"
	"errors"
	"testing"

	"esx/app/user/rpc/internal/model"
	pb "esx/kitex_gen/user"
	"esx/pkg/errx"
	"esx/pkg/event"
	"esx/pkg/outboxx"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestFollowAndUnfollow(t *testing.T) {
	for _, action := range []string{event.BehaviorActionFollow, event.BehaviorActionUnfollow} {
		following := action == event.BehaviorActionFollow
		for _, tt := range []struct {
			name                string
			user, target        int64
			lookupErr, writeErr error
			wantCode            int
		}{
			{"valid", 1, 2, nil, nil, 0},
			{"zero user", 0, 2, nil, nil, errx.ParamError},
			{"zero target", 1, 0, nil, nil, errx.ParamError},
			{"negative target", 1, -1, nil, nil, errx.ParamError},
			{"self", 2, 2, nil, nil, errx.CannotFollowSelf},
			{"missing target", 1, 2, model.ErrNotFound, nil, errx.UserNotFound},
			{"profile failure", 1, 2, errors.New("read failed"), nil, errx.SystemError},
			{"transaction failure", 1, 2, nil, errors.New("write failed"), errx.SystemError},
		} {
			t.Run(action+"/"+tt.name, func(t *testing.T) {
				profiles := new(MockUserProfileModel)
				follows := new(MockUserFollowStore)
				if tt.user == 1 && tt.target == 2 {
					profiles.On("FindOne", mock.Anything, tt.target).Return(sampleUser(2, "target"), tt.lookupErr).Once()
					if tt.lookupErr == nil {
						valid := mock.MatchedBy(func(evt outboxx.Event) bool {
							return evt.Tag == action && evt.Validate() == nil
						})
						follows.On("SetFollowing", mock.Anything, tt.user, tt.target, following, valid).Return(tt.writeErr).Once()
					}
				}
				logic := New(context.Background(), newUnitSvcCtx(profiles, follows))
				var err error
				var resp any
				if following {
					resp, err = logic.Follow(&pb.FollowReq{UserId: tt.user, TargetUserId: tt.target})
				} else {
					resp, err = logic.Unfollow(&pb.UnfollowReq{UserId: tt.user, TargetUserId: tt.target})
				}
				if tt.wantCode == 0 {
					require.NoError(t, err)
					require.NotNil(t, resp)
				} else {
					require.Error(t, err)
					require.Equal(t, tt.wantCode, errx.GetCode(err))
					require.Nil(t, resp)
				}
				profiles.AssertExpectations(t)
				follows.AssertExpectations(t)
			})
		}
	}
}
