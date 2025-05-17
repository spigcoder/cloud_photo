package data

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/data/dal/query"
	"time"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-redis/redis/v8"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewDB,
	NewData,
	NewRedisClient,
	NewCaptchaRepo,
	NewCaptchaServiceClient,
	NewSysUserRepo,
	NewTransaction,
	NewCasbinRuleRepo,
	NewSysRoleRepo,
	NewPictureRepo,
	NewApisRepo,
	NewSpaceRepo,
	NewApiRepo,
	NewAnalyzeRepo,
	NewSpaceUserRepo,
)

// Data .
type Data struct {
	log *log.Helper
	db  *gorm.DB      // mysql gorm
	rdb *redis.Client //redis
	//kp    sarama.AsyncProducer // kafka
	query *query.Query // gorm search
}

type contextTxKey struct{}

func buildLikeValue(key string) string {
	return "%" + key + "%" // 比 fmt.Sprintf 快约 3-5 倍
}

// toGormLogLevel 根据配置文件返回gorm的日志级别
func toGormLogLevel(d conf.GormLogLevel) gormLogger.LogLevel {
	switch d {
	case conf.GormLogLevel_silent:
		return gormLogger.Silent
	case conf.GormLogLevel_error:
		return gormLogger.Error
	case conf.GormLogLevel_warn:
		return gormLogger.Warn
	case conf.GormLogLevel_info:
		return gormLogger.Info
	default:
		return gormLogger.Warn
	}
}

// NewDB 初始化数据库
func NewDB(conf *conf.Data, logger log.Logger) *gorm.DB {
	logs := log.NewHelper(log.With(logger, "module", "receive-service/data/gorm"))
	db, err := gorm.Open(mysql.Open(conf.Database.Source), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   gormLogger.Default.LogMode(toGormLogLevel(conf.Database.LogLevel)),
	})
	if err != nil {
		logs.Fatalf("failed opening connection to mysql: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logs.Fatalf("failed get sql.DB : %v", err)
	}
	sqlDB.SetMaxIdleConns(int(conf.Database.MaxIdleConns))
	sqlDB.SetMaxOpenConns(int(conf.Database.MaxOpenConns))

	return db
}

// NewRedisClient 初始化redis
func NewRedisClient(conf *conf.Data, logger log.Logger) *redis.Client {
	logs := log.NewHelper(log.With(logger, "module", "user-service/data/ent"))
	client := redis.NewClient(&redis.Options{
		Addr:         conf.Redis.Addr,
		Password:     conf.Redis.Password,
		DB:           int(conf.Redis.Db),
		PoolSize:     int(conf.Redis.PoolSize),
		DialTimeout:  conf.Redis.Timeout.AsDuration(),
		WriteTimeout: conf.Redis.WriteTimeout.AsDuration(),
		ReadTimeout:  conf.Redis.ReadTimeout.AsDuration(),
	})
	timeout, cancelFunc := context.WithTimeout(context.Background(), time.Second*2)
	defer cancelFunc()
	err := client.Ping(timeout).Err()
	if err != nil {
		logs.Fatalf("redis connect error: %v", err)
	}
	return client
}

// NewKafkaProducer 初始化kafka
func NewKafkaProducer(conf *conf.Data) sarama.AsyncProducer {
	c := sarama.NewConfig()
	p, err := sarama.NewAsyncProducer(conf.Kafka.Addrs, c)
	if err != nil {
		panic(err)
	}
	return p
}

// NewData . 完成数据库的初始化
func NewData(db *gorm.DB, rdb *redis.Client, logger log.Logger) (*Data, func(), error) {
	logs := log.NewHelper(log.With(logger, "module", "user-service/data"))
	d := &Data{
		log: logs,
		db:  db,
		rdb: rdb,
		//kp:  kdb,
		query: query.Use(db),
	}
	return d, func() {
		s, err := db.DB()
		if err != nil {
			d.log.Errorf("close db error%s", err)
			return
		}
		err = s.Close()
		if err != nil {
			d.log.Errorf("close db error%s", err)
		}
		d.log.Errorf("close Db Success")
	}, nil
}

// Query . 可以从ctx中获取事务对象*query.Query
func (d *Data) Query(ctx context.Context) *query.Query {
	tx, ok := ctx.Value(contextTxKey{}).(*query.Query)
	if ok {
		return tx
	}
	return d.query
}

// NewTransaction go隐式声明
func NewTransaction(d *Data) biz.Transaction {
	return d
}

func (d *Data) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return d.query.Transaction(func(tx *query.Query) error {
		ctx = context.WithValue(ctx, contextTxKey{}, tx)
		return fn(ctx)
	})
}

// NewCaptchaServiceClient 注册grpc客户端给gin使用 在data层创建的原因是在该层可以实现链路追踪顺序追踪 当然在其他层,例如biz层写未尝不可
func NewCaptchaServiceClient(conf *conf.Server) v1.CaptchaServiceClient {
	conn, err := grpc.DialInsecure(
		context.Background(),
		// 要连接的客户端
		grpc.WithEndpoint(conf.Grpc.Addr),
		//grpc.WithDiscovery(r), // 服务发现
		grpc.WithMiddleware( // 添加中间件
			//tracing.Client(tracing.WithTracerProvider(tp)), // 链路追踪 也不需要
			recovery.Recovery(), // 恢复panic
		),
	)
	if err != nil {
		panic(err)
	}
	return v1.NewCaptchaServiceClient(conn)
}
