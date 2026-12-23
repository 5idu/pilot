// Package autoconf 在配置加载后按 pilot.trace.* 自动初始化链路追踪。
// 需要自动追踪时由应用 blank import 本包，日志等基础组件不会连带引入 exporter。
package autoconf

import (
	"log"

	"github.com/5idu/pilot/pkg/conf"
	"github.com/5idu/pilot/pkg/constant"
	"github.com/5idu/pilot/pkg/xtrace/jaeger"
	"github.com/5idu/pilot/pkg/xtrace/otelgrpc"
)

func init() {
	// 加载完配置，初始化 trace
	conf.OnLoaded(func(c *conf.Configuration) {
		log.Println("hook config, init trace config")

		key := constant.ConfigKey("trace.jaeger")
		if conf.Get(key) != nil {
			var config = jaeger.RawConfig(key)
			config.Build()
			return
		}

		key = constant.ConfigKey("trace.otelgrpc")
		if conf.Get(key) != nil {
			var config = otelgrpc.RawConfig(key)
			config.Build()
			return
		}
	})
}
