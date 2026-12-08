package mq

import (
	"errors"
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

func TestProducerAndConsumerTimeoutsAndRetry(t *testing.T) {
	cfg := newProducerConfig("2.8.0", false)
	if cfg.Net.DialTimeout != 5*time.Second || cfg.Net.ReadTimeout != 10*time.Second || cfg.Net.WriteTimeout != 10*time.Second {
		t.Fatalf("unexpected net timeouts: dial=%v read=%v write=%v", cfg.Net.DialTimeout, cfg.Net.ReadTimeout, cfg.Net.WriteTimeout)
	}
	if cfg.Producer.RequiredAcks != sarama.WaitForLocal || cfg.Producer.Retry.Max != 3 {
		t.Fatalf("unexpected producer reliability settings: acks=%v retry=%d", cfg.Producer.RequiredAcks, cfg.Producer.Retry.Max)
	}

	cCfg := newConsumerConfig(sarama.V2_8_0_0)
	if !cCfg.Consumer.Return.Errors || cCfg.Net.DialTimeout != 5*time.Second || len(cCfg.Consumer.Group.Rebalance.GroupStrategies) != 1 {
		t.Fatalf("unexpected consumer config: returnErr=%v dial=%v strategies=%v", cCfg.Consumer.Return.Errors, cCfg.Net.DialTimeout, cCfg.Consumer.Group.Rebalance.GroupStrategies)
	}
}

func TestEnqueuePushTimeoutAndCloseUnblock(t *testing.T) {
	kp := &KafkaProduct{
		pushTimeout: 30 * time.Millisecond,
	}
	fullCh := make(chan *sarama.ProducerMessage) // unbuffered, no receiver -> always blocked
	closeCh := make(chan struct{})

	start := time.Now()
	err := kp.enqueuePush(fullCh, closeCh, &sarama.ProducerMessage{Topic: "t"})
	if !errors.Is(err, ErrKafkaPushTimeout) {
		t.Fatalf("expected ErrKafkaPushTimeout, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("enqueuePush took too long to timeout: %v", elapsed)
	}

	// Closing closeCh should unblock immediately
	kp.pushTimeout = 5 * time.Second
	close(closeCh)
	start = time.Now()
	err = kp.enqueuePush(fullCh, closeCh, &sarama.ProducerMessage{Topic: "t"})
	if err == nil {
		t.Fatal("expected error when closeCh is closed")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("enqueuePush did not unblock quickly on close: %v", elapsed)
	}
}

func TestCloseAllKafka(t *testing.T) {
	syncMock := mocks.NewSyncProducer(t, nil)
	dbMutex.Lock()
	kafkaProcuctClient["default"] = &KafkaProduct{
		syncProcuder: syncMock,
		closeCh:      make(chan struct{}),
	}
	dbMutex.Unlock()

	if err := CloseAllKafka(); err != nil {
		t.Fatalf("CloseAllKafka failed: %v", err)
	}
	if _, err := NewKafkaProduct(); err == nil {
		t.Fatal("expected error after CloseAllKafka")
	}
}
