package logger

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"
)

var Log *Logger

type Logger struct {
	logger *log.Logger
}

type LogEntry struct {
	Level   string                 `json:"level"`
	Time    string                 `json:"time"`
	Message string                 `json:"message"`
	Fields  map[string]interface{} `json:"fields,omitempty"`
}

// Init инициализирует глобальный логгер
func Init() {
	Log = &Logger{
		logger: log.New(os.Stdout, "", 0),
	}
}

// Методы логирования

func (l *Logger) Info(ctx context.Context, msg string, fields map[string]interface{}) {
	l.log(ctx, "info", msg, fields)
}

func (l *Logger) Error(ctx context.Context, msg string, fields map[string]interface{}) {
	l.log(ctx, "error", msg, fields)
}

func (l *Logger) Warn(ctx context.Context, msg string, fields map[string]interface{}) {
	l.log(ctx, "warn", msg, fields)
}

func (l *Logger) Debug(ctx context.Context, msg string, fields map[string]interface{}) {
	l.log(ctx, "debug", msg, fields)
}

// --- Внутренние функции ---

func (l *Logger) log(ctx context.Context, level, msg string, fields map[string]interface{}) {
	entry := LogEntry{
		Level:   level,
		Time:    time.Now().Format(time.RFC3339Nano),
		Message: msg,
		Fields:  enrichWithContext(ctx, fields),
	}

	data, _ := json.Marshal(entry)
	l.logger.Println(string(data))
}

func enrichWithContext(ctx context.Context, fields map[string]interface{}) map[string]interface{} {
	if fields == nil {
		fields = make(map[string]interface{})
	}

	// Безопасно проверяем, что ctx не nil
	if ctx == nil {
		return fields
	}

	if reqID, ok := ctx.Value("request-id").(string); ok {
		fields["request_id"] = reqID
	}
	if method, ok := ctx.Value("method").(string); ok {
		fields["method"] = method
	}
	if url, ok := ctx.Value("url").(string); ok {
		fields["url"] = url
	}
	if start, ok := ctx.Value("start_time").(time.Time); ok {
		fields["latency_ms"] = time.Since(start).Milliseconds()
	}
	if sub, ok := ctx.Value("sub").(string); ok {
		fields["sub"] = sub
	}

	return fields
}
