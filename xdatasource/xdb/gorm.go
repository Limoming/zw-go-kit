package xdb

import (
	"context"
	"time"

	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"
	"gorm.io/plugin/prometheus"
)

type BaseRepository struct {
	// 指定读写
	op dbresolver.Operation

	db *gorm.DB

	dbMap map[string]*gorm.DB
}

func NewBaseRepository(c *xconfig.Bootstrap) *BaseRepository {
	gormDB := NewGormDB(c.Data.Database)
	dbMap := make(map[string]*gorm.DB, 0)
	for k, v := range c.DbMap {
		dbMap[k] = NewGormDB(v.Database)
	}
	return &BaseRepository{
		op:    "",
		db:    gormDB,
		dbMap: dbMap,
	}
}

func (d *BaseRepository) DbMap(dbName string) *gorm.DB {
	return d.dbMap[dbName]
}

func (d *BaseRepository) DbMapBaseRepository(dbName string) *BaseRepository {
	return &BaseRepository{
		db: d.DbMap(dbName),
		op: "",
	}
}

func NewGormDB(config *xconfig.Database) (db *gorm.DB) {
	if config.DSN == "" {
		panic("dsn is empty")
	}

	logLevel := logger.Warn
	if config.ShowSql {
		logLevel = logger.Info
	}

	// default slow threshold
	if config.SlowThreshold == 0 {
		config.SlowThreshold = 200
	}

	ignoreRecordNotFoundError := false
	if xenv.Production() {
		ignoreRecordNotFoundError = true
	}
	if config.IgnoreRecordNotFoundError != nil {
		ignoreRecordNotFoundError = *config.IgnoreRecordNotFoundError
	}

	gormLogger := NewZwLogger(xenv.Production(), logger.Config{
		SlowThreshold:             time.Duration(config.SlowThreshold) * time.Millisecond,
		LogLevel:                  logLevel,
		Colorful:                  config.Colorful,
		IgnoreRecordNotFoundError: ignoreRecordNotFoundError,
	})

	db, err := gorm.Open(mysql.Open(config.DSN), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxOpenConns(config.MaxOpenConnOrDefault())
	sqlDB.SetMaxIdleConns(config.MaxIdleConnOrDefault())
	sqlDB.SetConnMaxIdleTime(time.Duration(config.ConnMaxIdleTimeOrDefault()) * time.Minute)
	sqlDB.SetConnMaxLifetime(time.Duration(config.ConnMaxLifeTimeOrDefault()) * time.Minute)
	// 未开启读写分离配置
	if len(config.MainsDSN) <= 0 {
		return db
	}

	// 读写分离
	var sources []gorm.Dialector
	var replicas []gorm.Dialector
	if len(config.MainsDSN) > 0 {
		for _, uri := range config.MainsDSN {
			sources = append(sources, mysql.Open(uri))
		}
	}
	if len(config.SlavesDSN) > 0 {
		for _, uri := range config.SlavesDSN {
			replicas = append(replicas, mysql.Open(uri))
		}
	}
	err = db.Use(dbresolver.Register(dbresolver.Config{
		Sources:  sources,
		Replicas: replicas,
		Policy:   dbresolver.RandomPolicy{},
	}).SetMaxOpenConns(config.MaxOpenConnOrDefault()).
		SetMaxIdleConns(config.MaxIdleConnOrDefault()).
		SetConnMaxIdleTime(time.Duration(config.ConnMaxIdleTimeOrDefault()) * time.Minute).
		SetConnMaxLifetime(time.Duration(config.ConnMaxLifeTimeOrDefault()) * time.Minute))
	if err != nil {
		panic(err)
	}

	// prometheus
	err = db.Use(prometheus.New(prometheus.Config{
		DBName:          "mysql", // 使用 `DBName` 作为指标 label
		RefreshInterval: 15,      // 指标刷新频率（默认为 15 秒）
		// MetricsCollector: []prometheus.MetricsCollector{
		// 	&prometheus.MySQL{
		// 		VariableNames: []string{"Threads_running", "Threads_connected"},
		// 	},
		// }, // 用户自定义指标
	}))
	if err != nil {
		panic(err)
	}

	return db
}

func (d *BaseRepository) Use(forceWriteDb bool) *BaseRepository {
	var op dbresolver.Operation
	if forceWriteDb {
		op = dbresolver.Write
	} else {
		op = dbresolver.Read
	}
	return &BaseRepository{
		db: d.db,
		op: op,
	}
}

func (d *BaseRepository) InnerDB() *gorm.DB {
	// 读写分离
	if d.op != "" {
		return d.db.Clauses(d.op)
	}
	return d.db
}

func (d *BaseRepository) Save(ctx context.Context, value interface{}) *gorm.DB {
	return d.InnerDB().WithContext(ctx).Save(value)
}

func (d *BaseRepository) GetOneById(ctx context.Context, out interface{}, id interface{}) (err error) {
	result := d.InnerDB().WithContext(ctx).First(out, id)
	return GetError(result)
}

func (d *BaseRepository) GetOneBy(ctx context.Context, out interface{}, query interface{}) (err error) {
	result := d.InnerDB().WithContext(ctx).First(out, query)
	return GetError(result)
}

func (d *BaseRepository) GetAll(ctx context.Context, out interface{}) (err error) {
	db := d.InnerDB().WithContext(ctx)
	result := db.Find(out)
	return GetError(result)
}

func (d *BaseRepository) GetAllBy(ctx context.Context, out interface{}, query interface{}) (err error) {
	db := d.InnerDB().WithContext(ctx)
	result := db.Where(query).Find(out)
	return GetError(result)
}
