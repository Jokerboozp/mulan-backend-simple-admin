package svc

import (
	"database/sql"

	"github.com/casbin/casbin/v3"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"

	"github.com/suyuan32/simple-admin-core/mulan/api/internal/asset"
	"github.com/suyuan32/simple-admin-core/mulan/api/internal/config"
	"github.com/suyuan32/simple-admin-core/mulan/api/internal/middleware"
	"github.com/suyuan32/simple-admin-core/rpc/coreclient"
)

// ServiceContext 木兰业务微服务依赖上下文 / Dependency container for mulan-api.
type ServiceContext struct {
	Config    config.Config
	Authority rest.Middleware
	CoreRpc   coreclient.Core
	DB        *sql.DB
	Redis     redis.UniversalClient
	Casbin    *casbin.Enforcer
	AssetSvc  *asset.Service
}

// NewServiceContext 初始化数据库连接池、Redis、Casbin 鉴权中间件及业务服务 / Initialize mulan-api dependencies.
func NewServiceContext(c config.Config) *ServiceContext {
	rds := c.RedisConf.MustNewUniversalRedis()

	cbn := c.CasbinConf.MustNewCasbinWithOriginalRedisWatcher(
		c.DatabaseConf.Type,
		c.DatabaseConf.GetDSN(),
		c.RedisConf,
	)

	db, err := sql.Open("postgres", c.DatabaseConf.GetDSN())
	logx.Must(err)
	if c.DatabaseConf.MaxOpenConn > 0 {
		db.SetMaxOpenConns(c.DatabaseConf.MaxOpenConn)
	}

	assetRepo := asset.NewPGRepo(db)

	return &ServiceContext{
		Config:    c,
		Authority: middleware.NewAuthorityMiddleware(cbn, rds).Handle,
		CoreRpc:   coreclient.NewCore(zrpc.NewClientIfEnable(c.CoreRpc)),
		DB:        db,
		Redis:     rds,
		Casbin:    cbn,
		AssetSvc:  asset.NewService(assetRepo),
	}
}
