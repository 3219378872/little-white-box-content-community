//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"esx/pkg/lifecycle"
	"esx/pkg/mqx"
	"esx/pkg/outboxx"
	"esx/pkg/sqlstore"
	"esx/pkg/testutil"

	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/stretchr/testify/require"
)

// A service can commit records while MQ is disabled. On restart the same SQL
// outbox must deliver the original topic, routing metadata and payload.
func TestOutboxDeliversCommittedBacklogToRocketMQ(t *testing.T) {
	ctx := t.Context()
	env := testutil.SetupTestEnv(t, "xbh_content", testutil.SchemaPath("xbh_content.sql"))
	t.Cleanup(env.Close)
	conn := sqlstore.NewSqlConnFromDB(env.DB)
	store := outboxx.NewSQLStore(conn)
	cfg := outboxx.Config{}.RelayConfig("outbox-integration")
	disabled, err := mqx.NewOutboxRelay(mqx.ProducerConfig{}, store, cfg)
	require.NoError(t, err)
	require.Nil(t, disabled)

	record := outboxx.Event{ID: 42, Topic: mqx.TopicPostUpdate, Tag: "edited", Key: "post-7", Payload: []byte(`{"id":7}`)}
	require.NoError(t, conn.TransactCtx(ctx, func(ctx context.Context, tx sqlstore.Session) error {
		return store.Enqueue(ctx, tx, record)
	}))

	broker := testutil.SetupRocketMQEnv(t, record.Topic)
	t.Cleanup(broker.Close)
	const group = "outbox-verify"
	reader, err := mqx.NewConsumer(mqx.ConsumerConfig{NameServer: broker.NameServer, GroupName: group, Topic: record.Topic, Tag: record.Tag})
	require.NoError(t, err)
	received := make(chan *primitive.MessageExt, 1)
	require.NoError(t, reader.Subscribe(func(_ context.Context, messages ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		for _, msg := range messages {
			select {
			case received <- msg:
			default:
			}
		}
		return consumer.ConsumeSuccess, nil
	}))
	require.NoError(t, reader.Start())
	t.Cleanup(func() { require.NoError(t, reader.Shutdown()) })
	require.NoError(t, broker.WaitConsumerReady(ctx, group, record.Topic, time.Minute))
	t.Cleanup(lifecycle.CloseResources)
	relay, err := mqx.NewOutboxRelay(mqx.ProducerConfig{NameServer: broker.NameServer, GroupName: "outbox-writer"}, store, cfg)
	require.NoError(t, err)
	count, err := relay.ProcessBatch(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
	select {
	case msg := <-received:
		require.Equal(t, record.Topic, msg.Topic)
		require.Equal(t, record.Tag, msg.GetTags())
		require.Equal(t, record.Key, msg.GetKeys())
		require.Equal(t, record.Payload, msg.Body)
	case <-time.After(30 * time.Second):
		t.Fatal("committed event was not received")
	}
	count, err = relay.ProcessBatch(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
}
