//go:build integration

package logic

import (
	"context"
	"testing"

	pb "esx/kitex_gen/user"

	"github.com/stretchr/testify/require"
)

func TestGetUserReadsCurrentViewerRelationIntegration(t *testing.T) {
	// TestMain supplies disposable MySQL/Redis containers, never the dev database.
	testEnv.TruncateAll(t, "user_follow", "user_profile", "event_outbox")
	ctx := context.Background()
	for _, id := range []int64{1, 2, 3} {
		_, err := testSvcCtx.UserProfileModel.Insert(ctx, sampleUser(id, string(rune('a'+id))))
		require.NoError(t, err)
	}
	logic := New(ctx, testSvcCtx)
	read := func(viewer int64, want bool) {
		t.Helper()
		response, err := logic.GetUser(&pb.GetUserReq{UserId: 2, ViewerId: viewer})
		require.NoError(t, err)
		require.Equal(t, want, response.IsFollowing)
	}
	read(1, false)
	_, err := logic.Follow(&pb.FollowReq{UserId: 1, TargetUserId: 2})
	require.NoError(t, err)
	read(1, true)
	read(0, false)
	read(2, false)
	read(3, false)
	_, err = logic.Unfollow(&pb.UnfollowReq{UserId: 1, TargetUserId: 2})
	require.NoError(t, err)
	read(1, false)
}
