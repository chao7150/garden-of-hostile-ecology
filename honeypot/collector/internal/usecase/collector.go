package usecase

import (
	"context"
	"io"
	"time"

	"github.com/chao/garden-of-hostile-ecology/honeypot/collector/internal/entity"
)

type EventRepository interface {
	Store(ctx context.Context, event *entity.ConnectionEvent) error
}

type CollectorUsecase struct {
}

func NewCollectorUsecase() *CollectorUsecase {
	return &CollectorUsecase{}
}

// HandleSSH はSSH接続のビジネスロジックを担当する
// 攻撃者に返すレスポンスの内容と、記録すべきイベント情報を返す
func (u *CollectorUsecase) HandleSSH(ctx context.Context, r io.Reader, sourceIP string, sourcePort int) ([]byte, *entity.ConnectionEvent, error) {
	// 1. 攻撃者に返すバナー (古いバージョンの OpenSSH や Debian を装う)
	response := []byte("SSH-2.0-OpenSSH_7.2p2 Ubuntu-4ubuntu2.10\r\n")

	// 2. データの読み取り (最初のパケット)
	buffer := make([]byte, 4096)
	n, err := r.Read(buffer)
	if err != nil && err != io.EOF {
		// 読み取りエラーでも、ここまでの事象を記録するために継続
	}

	// 3. イベント情報の構築
	event := &entity.ConnectionEvent{
		Timestamp:  time.Now(),
		SourceIP:   sourceIP,
		SourcePort: sourcePort,
		Protocol:   "SSH",
		Payload:    buffer[:n],
	}

	return response, event, nil
}

// HandleHTTP はHTTP接続のビジネスロジックを担当する
func (u *CollectorUsecase) HandleHTTP(ctx context.Context, r io.Reader, sourceIP string, sourcePort int) ([]byte, *entity.ConnectionEvent, error) {
	// 1. 攻撃者に返すレスポンス
	// いかにも脆弱性がありそうな古い Apache と PHP の組み合わせを装う
	response := []byte("HTTP/1.1 200 OK\r\n" +
		"Server: Apache/2.4.18 (Ubuntu)\r\n" +
		"X-Powered-By: PHP/5.6.40\r\n" +
		"Content-Type: text/html\r\n" +
		"Content-Length: 0\r\n" +
		"Connection: close\r\n\r\n")

	// 2. データの読み取り (最初のパケット/HTTPリクエストライン)
	buffer := make([]byte, 4096)
	n, err := r.Read(buffer)
	if err != nil && err != io.EOF {
		// 継続
	}

	// 3. イベント情報の構築
	event := &entity.ConnectionEvent{
		Timestamp:  time.Now(),
		SourceIP:   sourceIP,
		SourcePort: sourcePort,
		Protocol:   "HTTP",
		Payload:    buffer[:n],
	}

	return response, event, nil
}
