package mq

import (
	"github.com/Shopify/sarama"
	"github.com/Shopify/sarama/mocks"
	"strings"
	"testing"
	"time"
)

func TestKafkaNoArgsAndNilProducerSafe(t *testing.T) {
	dbMutex.Lock()
	kafkaProcuctClient = make(map[string]*KafkaProduct)
	dbMutex.Unlock()

	if _, err := NewKafkaProduct(); err == nil || !strings.Contains(err.Error(), "default") {
		t.Fatalf("expected error mentioning default, got: %v", err)
	}

	kp := &KafkaProduct{}
	if _, _, err := kp.AsyncSend("t", "msg"); err == nil {
		t.Fatal("expected error for uninitialized async producer")
	}
	if _, _, err := kp.SyncSend("t", "msg"); err == nil {
		t.Fatal("expected error for uninitialized sync producer")
	}
	if err := kp.SyncSendBatch("t", []string{"a", "b"}); err == nil {
		t.Fatal("expected error for uninitialized sync producer batch")
	}
	if err := kp.AsyncPush("t", "msg"); err == nil {
		t.Fatal("expected error when brokers not configured")
	}
}

func TestProducerConfigTuning(t *testing.T) {
	syncCfg := newProducerConfig("2.8.0", false)
	if syncCfg.Producer.Compression != sarama.CompressionLZ4 {
		t.Fatalf("expected LZ4 compression, got %v", syncCfg.Producer.Compression)
	}
	if syncCfg.Producer.Flush.Frequency != 0 {
		t.Fatalf("sync producer should not delay flush, got %v", syncCfg.Producer.Flush.Frequency)
	}
	if syncCfg.Version != sarama.V2_8_0_0 {
		t.Fatalf("expected V2_8_0_0, got %v", syncCfg.Version)
	}

	asyncCfg := newProducerConfig("2.8.0", true)
	if asyncCfg.Producer.Return.Successes {
		t.Fatal("batched async producer should disable Return.Successes")
	}
	if asyncCfg.Producer.Flush.Frequency != 10*time.Millisecond || asyncCfg.Producer.Flush.Messages != 500 {
		t.Fatalf("unexpected async flush config: freq=%v msgs=%d", asyncCfg.Producer.Flush.Frequency, asyncCfg.Producer.Flush.Messages)
	}
}

func TestSyncSendBatchAndAsyncPushWithMocks(t *testing.T) {
	syncMock := mocks.NewSyncProducer(t, nil)
	syncMock.ExpectSendMessageAndSucceed()
	syncMock.ExpectSendMessageAndSucceed()

	asyncMock := mocks.NewAsyncProducer(t, nil)
	asyncMock.ExpectInputAndSucceed()
	asyncMock.ExpectInputAndSucceed()
	asyncMock.ExpectInputAndSucceed()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range asyncMock.Errors() {
		}
	}()

	kp := &KafkaProduct{
		syncProcuder: syncMock,
		pushProducer: asyncMock,
		pushDone:     done,
	}

	if err := kp.SyncSendBatch("topic-a", []string{"m1", "m2"}); err != nil {
		t.Fatalf("SyncSendBatch failed: %v", err)
	}
	if err := kp.AsyncPush("topic-b", "p1"); err != nil {
		t.Fatalf("AsyncPush failed: %v", err)
	}
	if err := kp.AsyncPushBatch("topic-b", []string{"p2", "p3"}); err != nil {
		t.Fatalf("AsyncPushBatch failed: %v", err)
	}
	if err := kp.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestRabbitMQUninitializedChannelSafe(t *testing.T) {
	r := &RabbitMQ{}
	if err := r.RabbitmqTopicProducer("ex", "rk", "", "", "body"); err == nil {
		t.Fatal("expected error for uninitialized rabbitmq channel")
	}
	if err := r.RabbitmqTopicConsumer("ex", "q", "rk", nil); err == nil {
		t.Fatal("expected error for uninitialized rabbitmq channel")
	}
}
