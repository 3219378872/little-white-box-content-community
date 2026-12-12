//go:build integration

package logic

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"esx/app/pipeline/behaviorlog/internal/dedup"
	"esx/app/pipeline/behaviorlog/internal/store"
	"esx/app/pipeline/behaviorlog/internal/svc"
	"esx/pkg/event"
	"esx/pkg/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	chEnv   *testutil.ClickHouseEnv
	testEnv *testutil.TestEnv
)

func TestMain(m *testing.M) {
	chEnv = testutil.SetupClickHouseEnvM(testutil.ClickHouseSchemaPath("xbh_analytics.sql"))
	testEnv = testutil.SetupTestEnvM("xbh_test_behaviorlog", testutil.SchemaPath("xbh_user.sql"))

	code := m.Run()
	chEnv.Close()
	testEnv.Close()
	os.Exit(code)
}

func newIntegrationRecorder() *Recorder {
	s := store.NewClickHouseStore(chEnv.DB)
	d := dedup.NewExactDedup(svc.NewRedisExactStore(testEnv.Redis), 3600)
	return NewRecorder(s, d)
}

// 新事件要在原始行为表的 90 天 TTL 内；固定的历史时间可能让后台合并抢先清理测试数据。
func freshBehaviorEvent(id, userID, targetID int64, action string) event.BehaviorEvent {
	now := time.Now().UnixMilli()
	return event.BehaviorEvent{
		EventID: id, ClientEventID: fmt.Sprintf("integration-%d", id), SchemaVersion: event.BehaviorSchemaVersion,
		EventTime: now - 100, ReceivedAt: now, UserID: userID, Action: action, TargetID: targetID, TargetType: "post", Producer: "test",
	}
}

func TestIntegration_FullPipeline_EventPersistedInClickHouse(t *testing.T) {
	recorder := newIntegrationRecorder()
	like := freshBehaviorEvent(99001, 42, 999, "like")
	like.Scene = "home"
	require.NoError(t, recorder.Process(context.Background(), like, MessageMeta{}))
	assertEventPersistedOnce(t, like.EventID)
}

func TestIntegration_DuplicateEvent_PersistedOnce(t *testing.T) {
	recorder := newIntegrationRecorder()
	favorite := freshBehaviorEvent(99002, 42, 888, "favorite")
	for range 2 {
		require.NoError(t, recorder.Process(context.Background(), favorite, MessageMeta{}))
		assertEventPersistedOnce(t, favorite.EventID)
	}
}

func assertEventPersistedOnce(t *testing.T, id int64) {
	t.Helper()
	var count uint64
	err := chEnv.DB.QueryRowContext(context.Background(),
		"SELECT count() FROM xbh_analytics.behavior_events WHERE event_id = ?", id).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, uint64(1), count)
}

func TestIntegration_MultipleActions_AllPersisted(t *testing.T) {
	recorder := newIntegrationRecorder()
	for _, e := range []event.BehaviorEvent{
		freshBehaviorEvent(99010, 50, 100, "like"),
		freshBehaviorEvent(99011, 50, 101, "favorite"),
		freshBehaviorEvent(99012, 50, 102, "comment"),
		freshBehaviorEvent(99013, 50, 200, "follow"),
	} {
		require.NoError(t, recorder.Process(context.Background(), e, MessageMeta{}))
	}

	var count uint64
	err := chEnv.DB.QueryRowContext(context.Background(),
		"SELECT count() FROM xbh_analytics.behavior_events WHERE user_id = 50 AND event_id >= 99010 AND event_id <= 99013").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, uint64(4), count)
}
