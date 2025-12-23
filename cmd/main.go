package main

import (
	"github.com/asadlive84/hitrix-rnd/project/entity"
	"github.com/coretrix/hitrix"
	"github.com/coretrix/hitrix/pkg/middleware"
	"github.com/coretrix/hitrix/service/component/app"
	"github.com/coretrix/hitrix/service/component/password"
	"github.com/coretrix/hitrix/service/registry"
	"github.com/gin-gonic/gin"
)

func main() {
	s, deferFunc := hitrix.New(
		"app-name", "your secret",
	).RegisterDIGlobalService(
		registry.ServiceProviderErrorLogger(),                //register redis error logger
		registry.ServiceProviderConfigDirectory("../config"), //register config service. As param you should point to the folder of your config file

		// Issue is here >>>>
		// TODO: Here is issue,entity.Init expects *beeorm.Registry struct
		// exmaple shown in beeorm docs: just pass entity.Init without () but still it does not work and expects argument
		registry.ServiceProviderOrmRegistry(entity.Init), //register our ORM and pass function where we set some configurations
		registry.ServiceProviderOrmEngine(),              //register our ORM engine for background processes
		registry.ServiceProviderJWT(),                    //register JWT DI service

		registry.ServiceProviderPassword(password.NewSimpleManager), //register pasword DI service
	).RegisterDIRequestService(
		registry.ServiceProviderOrmEngineForContext(false, ""), //register our ORM engine per context used in foreground processes
	).RegisterRedisPools(&app.RedisPools{Persistent: "your pool here"}).
		Build()
	defer deferFunc()

	s.RunServer(9999, nil, func(ginEngine *gin.Engine) {
		middleware.Cors(ginEngine)
	}, nil)


	
}
