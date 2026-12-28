//go:build manual

// 手动演示用例，会一直运行直到手动终止，因此默认不参与go test
//
// 运行方式：
// go test -tags manual -timeout 0 -run TestLog ./test/
package logx

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/itmisx/logx"
	"github.com/itmisx/logx/propagation/extract"
)

func TestCustomizeTraceID(*testing.T) {
	conf := logx.Config{
		EnableTrace:        true,
		Output:             "file",
		File:               "./run.log",
		Rotate:             "0 * * * * *",
		TracerProviderType: "file",
	}
	logx.Init(conf, "local-test", logx.Int64("ID", 1))
	traceID := logx.GenTraceID()
	spanID := logx.GenSpanID()
	ctx, err := logx.NewRootContext(traceID, spanID)
	if err != nil {
		fmt.Println(err)
	}
	ctx, end := logx.Start(ctx, "test1")
	logx.Warn(ctx, "test info", logx.String("name1", "test"), logx.Any("conf", conf))
	logx.Error(ctx, "test info", logx.Bool("sex1", true))
	logx.Error(ctx, "test info", logx.Int("age1", 30))
	end()

	<-make(chan bool)
}

func TestLog(*testing.T) {
	conf := logx.Config{
		Output: "file",
		Rotate: "0 * * * * *",
	}
	ctx := context.Background()
	logx.Init(conf, "local-test")
	for {
		logx.Info(ctx, "log info")
		logx.Warn(ctx, "log warn")
		logx.Error(ctx, "log error")
		time.Sleep(time.Second * 5)
	}
}

func TestPropagationWithGlobalPropagators(t *testing.T) {
	// logx init
	{
		conf := logx.Config{
			EnableTrace:        true,
			TracerProviderType: "file",
			TraceSampleRatio:   1,
		}
		logx.Init(conf, "local-test", logx.Int64("ID", 1))
	}

	// new gin server
	{
		router := gin.Default()
		router.Static("/upload", "./upload") // 上传目录
		router.Use(extract.GinMiddleware(""))
		router.GET("/user/:id", func(c *gin.Context) {
			ctx, end := logx.Start(c.Request.Context(), "123")
			defer end()
			logx.Info(ctx, "456")
		})
		router.POST("/open-api/control/signal-test", func(c *gin.Context) {
			ctx, end := logx.Start(c.Request.Context(), "123")
			defer end()
			logx.Info(ctx, "789")
		})
		go func() {
			router.Run()
		}()
	}

	// wait gin startup
	{
		time.Sleep(time.Second * 1)
	}

	// test propagation
	{
		ctx, end := logx.Start(context.Background(), "123")
		logx.Info(ctx, "123")
		end()

		request, _ := http.NewRequest("GET", "http://localhost:8080/test", nil)
		logx.HttpInject(ctx, request)
		client := &http.Client{}
		client.Do(request)
	}

	// wait
	<-make(chan bool)
}
