package xdb

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/pkg/errors"
	gormLogger "gorm.io/gorm/logger"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func init() {

}

// NewZwLogger logger
func NewZwLogger(production bool, config gormLogger.Config) gormLogger.Interface {
	var (
		infoStr      = "%s\n[info] "
		warnStr      = "%s\n[warn] "
		errStr       = "%s\n[error] "
		traceStr     = "%s\n[%.3fms] [rows:%v] %s"
		traceWarnStr = "%s %s\n[%.3fms] [rows:%v] %s"
		traceErrStr  = "%s %s\n[%.3fms] [rows:%v] %s"
	)

	if config.Colorful {
		infoStr = gormLogger.Green + "%s\n" + gormLogger.Reset + gormLogger.Green + "[info] " + gormLogger.Reset
		warnStr = gormLogger.BlueBold + "%s\n" + gormLogger.Reset + gormLogger.Magenta + "[warn] " + gormLogger.Reset
		errStr = gormLogger.Magenta + "%s\n" + gormLogger.Reset + gormLogger.Red + "[error] " + gormLogger.Reset
		traceStr = gormLogger.Green + "%s\n" + gormLogger.Reset + gormLogger.Yellow + "[%.3fms] " + gormLogger.BlueBold + "[rows:%v]" + gormLogger.Reset + " %s"
		traceWarnStr = gormLogger.Green + "%s " + gormLogger.Yellow + "%s\n" + gormLogger.Reset + gormLogger.RedBold + "[%.3fms] " + gormLogger.Yellow + "[rows:%v]" + gormLogger.Magenta + " %s" + gormLogger.Reset
		traceErrStr = gormLogger.RedBold + "%s " + gormLogger.MagentaBold + "%s\n" + gormLogger.Reset + gormLogger.Yellow + "[%.3fms] " + gormLogger.BlueBold + "[rows:%v]" + gormLogger.Reset + " %s"
	}

	return &zwLogger{
		production:   production,
		prodLogger:   xlog.NewHelperBiz("gorm", 5),
		devLogger:    log.New(os.Stdout, "\r\n", log.LstdFlags),
		Config:       config,
		infoStr:      infoStr,
		warnStr:      warnStr,
		errStr:       errStr,
		traceStr:     traceStr,
		traceWarnStr: traceWarnStr,
		traceErrStr:  traceErrStr,
	}
}

// FileWithLineNum return the file name and line number of the current file
func FileWithLineNum() string {
	// the second caller usually from gorm internal, so set i start from 2
	for i := 3; i < 15; i++ {
		if _, file, line, ok := runtime.Caller(i); ok {
			if !strings.Contains(file, "/gorm.io/") && !strings.HasSuffix(file, ".gen.go") {
				return file + ":" + strconv.FormatInt(int64(line), 10)
			}
		}
	}

	return ""
}

type zwLogger struct {
	production bool
	prodLogger xlog.HelperBiz
	devLogger  gormLogger.Writer
	gormLogger.Config
	infoStr, warnStr, errStr            string
	traceStr, traceErrStr, traceWarnStr string
}

// LogMode log mode
func (l *zwLogger) LogMode(level gormLogger.LogLevel) gormLogger.Interface {
	newlogger := *l
	newlogger.LogLevel = level
	return &newlogger
}

// Info print info
func (l zwLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormLogger.Info {
		if l.production {
			l.prodLogger.Infof(ctx, l.infoStr+msg, append([]interface{}{FileWithLineNum()}, data...)...)
		} else {
			l.devLogger.Printf(l.infoStr+msg, append([]interface{}{FileWithLineNum()}, data...)...)
		}
	}
}

// Warn print warn messages
func (l zwLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormLogger.Warn {
		if l.production {
			l.prodLogger.Warnf(ctx, l.warnStr+msg, append([]interface{}{FileWithLineNum()}, data...)...)
		} else {
			l.devLogger.Printf(l.warnStr+msg, append([]interface{}{FileWithLineNum()}, data...)...)
		}
	}
}

// Error print error messages
func (l zwLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= gormLogger.Error {
		if l.production {
			l.prodLogger.Errorf(ctx, l.errStr+msg, append([]interface{}{FileWithLineNum()}, data...)...)
		} else {
			l.devLogger.Printf(l.errStr+msg, append([]interface{}{FileWithLineNum()}, data...)...)
		}
	}
}

// Trace print sql message
func (l zwLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel <= gormLogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	switch {
	case err != nil && l.LogLevel >= gormLogger.Error && (!errors.Is(err, gormLogger.ErrRecordNotFound) || !l.IgnoreRecordNotFoundError):
		sql, rows := fc()
		if rows == -1 {
			if l.production {
				l.prodLogger.Errorf(ctx, l.traceErrStr, FileWithLineNum(), err, float64(elapsed.Nanoseconds())/1e6, "-", sql)
			} else {
				l.devLogger.Printf(l.traceErrStr, FileWithLineNum(), err, float64(elapsed.Nanoseconds())/1e6, "-", sql)
			}
		} else {
			if l.production {
				l.prodLogger.Errorf(ctx, l.traceErrStr, FileWithLineNum(), err, float64(elapsed.Nanoseconds())/1e6, rows, sql)
			} else {
				l.devLogger.Printf(l.traceErrStr, FileWithLineNum(), err, float64(elapsed.Nanoseconds())/1e6, rows, sql)
			}
		}
	case elapsed > l.SlowThreshold && l.SlowThreshold != 0 && l.LogLevel >= gormLogger.Warn:
		sql, rows := fc()
		slowLog := fmt.Sprintf("SLOW SQL >= %v", l.SlowThreshold)
		if rows == -1 {
			if l.production {
				l.prodLogger.Warnf(ctx, l.traceWarnStr, FileWithLineNum(), slowLog, float64(elapsed.Nanoseconds())/1e6, "-", sql)
			} else {
				l.devLogger.Printf(l.traceWarnStr, FileWithLineNum(), slowLog, float64(elapsed.Nanoseconds())/1e6, "-", sql)
			}
		} else {
			if l.production {
				l.prodLogger.Warnf(ctx, l.traceWarnStr, FileWithLineNum(), slowLog, float64(elapsed.Nanoseconds())/1e6, rows, sql)
			} else {
				l.devLogger.Printf(l.traceWarnStr, FileWithLineNum(), slowLog, float64(elapsed.Nanoseconds())/1e6, rows, sql)
			}
		}
	case l.LogLevel == gormLogger.Info:
		sql, rows := fc()
		if rows == -1 {
			if l.production {
				l.prodLogger.Infof(ctx, l.traceStr, FileWithLineNum(), float64(elapsed.Nanoseconds())/1e6, "-", sql)
			} else {
				l.devLogger.Printf(l.traceStr, FileWithLineNum(), float64(elapsed.Nanoseconds())/1e6, "-", sql)
			}
		} else {
			if l.production {
				l.prodLogger.Infof(ctx, l.traceStr, FileWithLineNum(), float64(elapsed.Nanoseconds())/1e6, rows, sql)
			} else {
				l.devLogger.Printf(l.traceStr, FileWithLineNum(), float64(elapsed.Nanoseconds())/1e6, rows, sql)
			}
		}
	}
}
