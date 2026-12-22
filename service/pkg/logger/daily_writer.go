package logger

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

// dailyWriter 按日期命名日志文件：baseDir/2006-01-02.log。
// 服务跨天运行时会自动切换到新文件，无需重启。
type dailyWriter struct {
	mu      sync.Mutex
	baseDir string
	ext     string
	date    string
	current *lumberjack.Logger
}

// NewDailyWriter 创建一个按日期命名日志文件的写入器。
// baseDir 对应 App.LogSavePath，ext 对应 App.LogFileExt。
func NewDailyWriter(baseDir, ext string) io.Writer {
	return &dailyWriter{baseDir: baseDir, ext: ext}
}

func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	date := time.Now().Format("2006-01-02")
	if w.current == nil || w.date != date {
		if w.current != nil {
			w.current.Close()
		}
		if err := os.MkdirAll(w.baseDir, 0755); err != nil {
			return 0, err
		}
		w.current = &lumberjack.Logger{
			Filename:  filepath.Join(w.baseDir, date+w.ext),
			MaxSize:   500,
			MaxAge:    10,
			LocalTime: true,
		}
		w.date = date
	}
	return w.current.Write(p)
}
