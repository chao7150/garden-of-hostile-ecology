package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chao/garden-of-hostile-ecology/honeypot/processor/internal/entity"
	qdb "github.com/questdb/go-questdb-client/v4"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	batchSize     = 100
	batchInterval = 5 * time.Second
)

func main() {
	amqpURL := os.Getenv("AMQP_URL")
	if amqpURL == "" {
		amqpURL = "amqp://user:password@localhost:5672/"
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// バッチ処理用のチャネル
	eventChan := make(chan *entity.ConnectionEvent, batchSize*2)

	// Processor: 内部チャネルから読み取ってバッチ処理する (RabbitMQの接続とは独立して動かす)
	go func() {
		var buffer []*entity.ConnectionEvent
		ticker := time.NewTicker(batchInterval)
		defer ticker.Stop()

		flush := func() {
			if len(buffer) == 0 {
				return
			}
			log.Printf(" [BATCH] Flushing %d events", len(buffer))
			saveToDatabaseBatch(buffer)
			notifyAdminBatch(len(buffer))
			buffer = nil
		}

		for {
			select {
			case event := <-eventChan:
				buffer = append(buffer, event)
				if len(buffer) >= batchSize {
					flush()
				}
			case <-ticker.C:
				flush()
			}
		}
	}()

	log.Printf(" [*] Starting processor. Waiting for messages. To exit press CTRL+C")

	// RabbitMQ 接続 & コンシューマ ループ
	go func() {
		backoff := time.Second * 2
		for {
			log.Printf(" [AMQP] Attempting to connect to RabbitMQ...")
			err := connectAndConsume(amqpURL, eventChan)
			if err != nil {
				log.Printf(" [AMQP] Connection failed or lost: %v. Retrying in %v...", err, backoff)
			}

			select {
			case <-sigChan:
				return
			case <-time.After(backoff):
				// 指数バックオフ (最大30秒)
				backoff *= 2
				if backoff > 30*time.Second {
					backoff = 30 * time.Second
				}
			}
		}
	}()

	<-sigChan
	log.Printf("Shutting down processor...")
}

// connectAndConsume は接続を確立し、切断されるまでメッセージを処理し続ける
func connectAndConsume(url string, eventChan chan<- *entity.ConnectionEvent) error {
	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("honeypot_events", true, false, false, false, nil)
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		return err
	}

	// 切断を検知するためのチャネル
	notifyConnClose := conn.NotifyClose(make(chan *amqp.Error))
	notifyChanClose := ch.NotifyClose(make(chan *amqp.Error))

	log.Printf(" [AMQP] Connected and registered consumer.")

	for {
		select {
		case err := <-notifyConnClose:
			return fmt.Errorf("connection closed: %w", err)
		case err := <-notifyChanClose:
			return fmt.Errorf("channel closed: %w", err)
		case d, ok := <-msgs:
			if !ok {
				return fmt.Errorf("message channel closed")
			}
			var event entity.ConnectionEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			// イベントの詳細ログを出力
			payloadPrefix := ""
			if len(event.Payload) > 0 {
				maxLen := 50
				if len(event.Payload) < maxLen {
					maxLen = len(event.Payload)
				}
				payloadPrefix = fmt.Sprintf(" | Payload: %q", sanitizePayload(event.Payload[:maxLen]))
			}

			log.Printf(" [x] Received Event: Prot:%-4s | From: %15s:%-5d | Len: %-4d%s",
				event.Protocol, event.SourceIP, event.SourcePort, len(event.Payload), payloadPrefix)

			eventChan <- &event
		}
	}
}

func saveToDatabaseBatch(events []*entity.ConnectionEvent) {
	// QuestDBへの保存
	saveToQuestDB(events)
}

func saveToQuestDB(events []*entity.ConnectionEvent) {
	ctx := context.Background()
	questAddr := os.Getenv("QUESTDB_URL")
	if questAddr == "" {
		questAddr = "http::addr=questdb:9000;"
	}

	sender, err := qdb.LineSenderFromConf(ctx, questAddr)
	if err != nil {
		log.Printf(" [QDB]  ERROR: Failed to connect to QuestDB: %v", err)
		return
	}
	defer sender.Close(ctx)

	for _, event := range events {
		err = sender.Table("connection_events").
			Symbol("source_ip", event.SourceIP).
			Symbol("protocol", event.Protocol).
			Int64Column("source_port", int64(event.SourcePort)).
			StringColumn("payload", sanitizePayload(event.Payload)).
			At(ctx, event.Timestamp)

		if err != nil {
			log.Printf(" [QDB]  ERROR: Failed to buffer event: %v", err)
			continue
		}
	}

	if err := sender.Flush(ctx); err != nil {
		log.Printf(" [QDB]  ERROR: Failed to flush to QuestDB: %v", err)
	} else {
		log.Printf(" [QDB]  Successfully saved %d events", len(events))
	}
}

func sanitizePayload(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	res := make([]byte, len(b))
	for i, c := range b {
		// ASCIIの印字可能範囲 (Space(32) から ~(126)) および一般的な制御文字を許可
		if (c >= 32 && c <= 126) || c == '\n' || c == '\r' || c == '\t' {
			res[i] = c
		} else {
			res[i] = '.' // それ以外（バイナリ等）はドットに置換
		}
	}
	return string(res)
}

func notifyAdminBatch(count int) {
	// 通知のシミュレーション
	fmt.Printf(" [NOTIFY] Requesting UI refresh for admin app. New events: %d\n", count)
}
