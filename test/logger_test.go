package logx

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/itmisx/logx"
)

func TestTrace(*testing.T) {
	conf := logx.Config{
		Output:              "console",
		LokiServer:          "",
		LokiUsername:        "",
		LokiPassword:        "",
		EnableTrace:         true,
		TraceSampleRatio:    1,
		OTLPEndpoint:        "otlp-gateway-prod-ap-southeast-1.grafana.net",
		OTLPEndpointURLPath: "/otlp/v1/traces",
		OTLPToken:           "",
	}

	logx.Init(conf, "local-test", logx.Int64("ID", 1))
	// service.name 由 Init 写入 resource，无需在 span 上重复设置
	ctx1, end1 := logx.Start(context.Background(), "test1")
	logx.Warn(ctx1, "test info", logx.String("name1", "test"))
	logx.Error(ctx1, "test info", logx.Bool("sex1", true))
	logx.Error(ctx1, "test info", logx.Int("age1", 30))

	ctx2, end2 := logx.Start(ctx1, "test2", logx.Int("spanNum", 2))
	fmt.Println(logx.TraceID(ctx2))
	logx.Error(ctx2, "test2 info", logx.String("name2", "test"))
	logx.Info(ctx2, "test2 info", logx.Bool("sex2", true))
	logx.Debug(ctx2, "test2 info", logx.Any("conf", conf))
	end2()
	end1()
	time.Sleep(time.Second * 7)
}

func TestMaxspan(*testing.T) {
	conf := logx.Config{
		EnableTrace:        true,
		TracerProviderType: "file",
	}

	logx.Init(conf, "local-test", logx.Int64("ID", 1))
	ctx1, end1 := logx.Start(context.Background(), "test1")
	defer end1()
	logx.Warn(ctx1, "test info", logx.String("name1", "test"))
	logx.Error(ctx1, "test info", logx.Bool("sex1", true))
	logx.Error(ctx1, "test info", logx.Int("age1", 30))
	for i := 0; i < 300; i++ {
		ctx2, end2 := logx.Start(ctx1, "test2", logx.Int("spanNum", 2))
		fmt.Println(logx.TraceID(ctx2))
		logx.Error(ctx2, "test2 info", logx.String("name2", "test"))
		logx.Info(ctx2, "test2 info", logx.Bool("sex2", true))
		logx.Info(ctx2, "test2 info", logx.Int("age2", 30))
		end2()
	}
}
