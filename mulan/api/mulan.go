package main

import (
	"flag"
	"fmt"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"

	"github.com/suyuan32/simple-admin-core/mulan/api/internal/config"
	"github.com/suyuan32/simple-admin-core/mulan/api/internal/handler"
	"github.com/suyuan32/simple-admin-core/mulan/api/internal/svc"
)

var configFile = flag.String("f", "etc/mulan.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())

	server := rest.MustNewServer(c.RestConf, rest.WithCors(c.CROSConf.Address))
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	if ctx.DB != nil {
		defer ctx.DB.Close()
	}

	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting mulan-api server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
