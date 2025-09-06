package logger

import (
	"log"
	"os"
)

type Logger struct {
	Logger *log.Logger
}

var Log *Logger = NewLogger()

func NewLogger() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

func Errorf(format string, args ...interface{}) {
	Log.Logger.Printf("[ERROR] "+format, args...)
}

func Info(format string, args ...interface{}) {
	Log.Logger.Printf("[INFO] "+format, args...)
}

func Error(args ...interface{}) {
	Log.Logger.Print(append([]interface{}{"[ERROR] "}, args...)...)
}
