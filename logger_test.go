package logx

import (
	"bytes"
	"log"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestRandStringCharset(t *testing.T) {
	s := randString(10000)
	assert.Len(t, s, 10000)
	for _, c := range "0123456789abcdef" {
		assert.True(t, strings.ContainsRune(s, c), "missing %q", c)
	}
	assert.Empty(t, strings.Trim(s, "0123456789abcdef"))
}

// 并发生成的ID不能重复
func TestGenIDConcurrentUnique(t *testing.T) {
	const workers, perWorker = 16, 5000
	var wg sync.WaitGroup
	ids := make([][]string, workers)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				ids[i] = append(ids[i], GenSpanID(), GenTraceID())
			}
		}()
	}
	wg.Wait()
	seen := map[string]struct{}{}
	for _, list := range ids {
		for _, id := range list {
			seen[id] = struct{}{}
		}
	}
	assert.Equal(t, workers*perWorker*2, len(seen))
}

func TestParseLevel(t *testing.T) {
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)

	assert.Equal(t, zapcore.ErrorLevel, parseLevel(""))
	assert.Equal(t, zapcore.WarnLevel, parseLevel(" WARNING "))
	assert.Empty(t, buf.String())

	assert.Equal(t, zapcore.InfoLevel, parseLevel("bogus"))
	assert.Contains(t, buf.String(), "bogus")
}
