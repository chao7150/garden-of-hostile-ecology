package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"github.com/chao/garden-of-hostile-ecology/honeypot/collector/internal/entity"
	_ "github.com/chao/garden-of-hostile-ecology/honeypot/collector/internal/infrastructure/console"
	"github.com/chao/garden-of-hostile-ecology/honeypot/collector/internal/infrastructure/rabbitmq"
	"github.com/chao/garden-of-hostile-ecology/honeypot/collector/internal/usecase"
)

type ConnectionHandler func(ctx context.Context, r io.Reader, ip string, port int) ([]byte, *entity.ConnectionEvent, error)

func main() {
	// Dependency Injection
	amqpURL := os.Getenv("AMQP_URL")
	if amqpURL == "" {
		log.Fatal("AMQP_URL environment variable is required")
	}

	publisher, err := rabbitmq.NewEventPublisher(amqpURL)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ publisher: %v", err)
	}
	defer publisher.Close()
	repo := publisher
	fmt.Println("Repository: RabbitMQ Publisher")

	// consoleRepo := console.NewConsoleRepository() // For future testing

	uc := usecase.NewCollectorUsecase()

	// Start SSH Listener on port 22
	go startListener(22, "SSH", uc.HandleSSH, repo)

	// Start HTTP Listener on port 80
	go startListener(80, "HTTP", uc.HandleHTTP, repo)

	fmt.Println("HoneyPot Collector starting on :22 and :80...")
	select {} // Keep running
}

func startListener(port int, protocol string, handler ConnectionHandler, repo usecase.EventRepository) {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to listen on :%d: %v", port, err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Failed to accept connection on :%d: %v", port, err)
			continue
		}

		go handleConnection(conn, protocol, handler, repo)
	}
}

func handleConnection(conn net.Conn, protocol string, handler ConnectionHandler, repo usecase.EventRepository) {
	defer conn.Close()
	remoteAddr := conn.RemoteAddr().(*net.TCPAddr)

	fmt.Printf("[%s] Connection received from %s\n", protocol, remoteAddr.String())

	conn.SetDeadline(time.Now().Add(10 * time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 高階関数（handler）を呼び出す。具体的なプロトコル処理はこの中で完結する
	response, event, err := handler(ctx, conn, remoteAddr.IP.String(), remoteAddr.Port)

	if err != nil {
		log.Printf("Error during Handle%s for %s: %v", protocol, remoteAddr.String(), err)
		return
	}

	if len(response) > 0 {
		if _, err := conn.Write(response); err != nil {
			log.Printf("Failed to send response to %s: %v", remoteAddr.String(), err)
		}
	}

	if event != nil {
		if err := repo.Store(ctx, event); err != nil {
			log.Printf("Failed to store event from %s: %v", remoteAddr.String(), err)
		}
	}
}
