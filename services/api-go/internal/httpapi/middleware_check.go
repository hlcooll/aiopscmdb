package httpapi

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"aiops-cmdb/services/api-go/internal/config"
	"aiops-cmdb/services/api-go/internal/domain"
)

func testMiddleware(ctx context.Context, cfg config.Config) domain.MiddlewareTestResult {
	return domain.MiddlewareTestResult{
		Items: []domain.MiddlewareCheck{
			testPostgres(ctx, cfg.Database),
			testRedis(ctx, cfg.Redis),
		},
	}
}

func testPostgres(ctx context.Context, cfg config.DatabaseConfig) domain.MiddlewareCheck {
	target := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	start := time.Now()
	conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "tcp", target)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return domain.MiddlewareCheck{Name: "PostgreSQL", Target: target, Online: false, LatencyMS: latency, Message: err.Error()}
	}
	_ = conn.Close()
	return domain.MiddlewareCheck{Name: "PostgreSQL", Target: target, Online: true, LatencyMS: latency, Message: "tcp connected"}
}

func testRedis(ctx context.Context, cfg config.RedisConfig) domain.MiddlewareCheck {
	start := time.Now()
	conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "tcp", cfg.Addr)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: err.Error()}
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	reader := bufio.NewReader(conn)
	if cfg.Password != "" {
		if err := writeRedisCommand(conn, "AUTH", cfg.Password); err != nil {
			return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: err.Error()}
		}
		line, err := reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "+OK") {
			return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: strings.TrimSpace(line)}
		}
	}
	if cfg.DB > 0 {
		if err := writeRedisCommand(conn, "SELECT", fmt.Sprintf("%d", cfg.DB)); err != nil {
			return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: err.Error()}
		}
		line, err := reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "+OK") {
			return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: strings.TrimSpace(line)}
		}
	}
	if err := writeRedisCommand(conn, "PING"); err != nil {
		return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: err.Error()}
	}
	line, err := reader.ReadString('\n')
	latency = time.Since(start).Milliseconds()
	if err != nil || !strings.HasPrefix(line, "+PONG") {
		return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: false, LatencyMS: latency, Message: strings.TrimSpace(line)}
	}
	return domain.MiddlewareCheck{Name: "Redis", Target: cfg.Addr, Online: true, LatencyMS: latency, Message: "pong"}
}

func writeRedisCommand(conn net.Conn, parts ...string) error {
	if _, err := fmt.Fprintf(conn, "*%d\r\n", len(parts)); err != nil {
		return err
	}
	for _, part := range parts {
		if _, err := fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(part), part); err != nil {
			return err
		}
	}
	return nil
}
