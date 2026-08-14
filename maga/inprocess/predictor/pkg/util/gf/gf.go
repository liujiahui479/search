package gf

import (
	"fmt"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	countSize = 1024
	timeSize  = 128
	gaugeSize = 64
	ecSize    = 128
)

type GF struct {
	couValues  []int64
	couFormats []string
	couArgss   [][]interface{}
	couMutex   *sync.Mutex

	timValues  []time.Duration
	timFormats []string
	timArgss   [][]interface{}
	timMutex   *sync.Mutex

	gauValues  []float64
	gauFormats []string
	gauArgss   [][]interface{}
	gauMutex   *sync.Mutex

	ecValues  []int64
	ecFormats []string
	ecArgss   [][]interface{}
	ecMutex   *sync.Mutex
}

func NewGF() *GF {
	return NewGFWithSize(countSize, timeSize, gaugeSize, ecSize)
}

func NewGFWithSize(countSize, timeSize, gauSize, ecSize int) *GF {
	return &GF{
		couValues:  make([]int64, 0, countSize),
		couFormats: make([]string, 0, countSize),
		couArgss:   make([][]interface{}, 0, countSize),
		couMutex:   &sync.Mutex{},

		timValues:  make([]time.Duration, 0, timeSize),
		timFormats: make([]string, 0, timeSize),
		timArgss:   make([][]interface{}, 0, timeSize),
		timMutex:   &sync.Mutex{},

		gauValues:  make([]float64, 0, gauSize),
		gauFormats: make([]string, 0, gauSize),
		gauArgss:   make([][]interface{}, 0, gauSize),
		gauMutex:   &sync.Mutex{},

		ecValues:  make([]int64, 0, ecSize),
		ecFormats: make([]string, 0, ecSize),
		ecArgss:   make([][]interface{}, 0, ecSize),
		ecMutex:   &sync.Mutex{},
	}
}

func (gf *GF) Increament(format string, args ...interface{}) {
	gf.Count(1, format, args...)
}

func (gf *GF) Count(value int64, format string, args ...interface{}) {
	gf.couMutex.Lock()
	defer gf.couMutex.Unlock()

	gf.couValues = append(gf.couValues, value)
	gf.couFormats = append(gf.couFormats, format)
	gf.couArgss = append(gf.couArgss, args)
}

func (gf *GF) EachCount(value int64, format string, args ...interface{}) {
	gf.ecMutex.Lock()
	defer gf.ecMutex.Unlock()

	gf.ecValues = append(gf.ecValues, value)
	gf.ecFormats = append(gf.ecFormats, format)
	gf.ecArgss = append(gf.ecArgss, args)
}

func (gf *GF) Timing(value time.Duration, format string, args ...interface{}) {
	gf.timMutex.Lock()
	defer gf.timMutex.Unlock()

	gf.timValues = append(gf.timValues, value)
	gf.timFormats = append(gf.timFormats, format)
	gf.timArgss = append(gf.timArgss, args)
}

func (gf *GF) TimingSince(start time.Time, format string, args ...interface{}) {
	gf.Timing(time.Since(start), format, args...)
}

func (gf *GF) Gauge(value float64, format string, args ...interface{}) {
	gf.gauMutex.Lock()
	defer gf.gauMutex.Unlock()

	gf.gauValues = append(gf.gauValues, value)
	gf.gauFormats = append(gf.gauFormats, format)
	gf.gauArgss = append(gf.gauArgss, args)
}

func (gf *GF) Flush() {
	gf.flushCount()
	gf.flushTime()
	gf.flushGauge()
	gf.flushEachCount()
}

func (gf *GF) flushCount() {
	gf.couMutex.Lock()
	defer gf.couMutex.Unlock()

	for i := 0; i < len(gf.couValues); i++ {
		statsd.Count(gf.sprintf(gf.couFormats[i], gf.couArgss[i]), gf.couValues[i])
	}
}

func (gf *GF) flushTime() {
	gf.timMutex.Lock()
	defer gf.timMutex.Unlock()

	for i := 0; i < len(gf.timValues); i++ {
		statsd.Timing(gf.sprintf(gf.timFormats[i], gf.timArgss[i]), gf.timValues[i])
	}
}

func (gf *GF) flushGauge() {
	gf.gauMutex.Lock()
	defer gf.gauMutex.Unlock()

	for i := 0; i < len(gf.gauValues); i++ {
		statsd.Gauge(gf.sprintf(gf.gauFormats[i], gf.gauArgss[i]), gf.gauValues[i])
	}
}

func (gf *GF) flushEachCount() {
	gf.ecMutex.Lock()
	defer gf.ecMutex.Unlock()

	for i := 0; i < len(gf.ecValues); i++ {
		statsd.TimeInMilliseconds(gf.sprintf(gf.ecFormats[i], gf.ecArgss[i]), float64(gf.ecValues[i]))
	}
}

func (gf *GF) sprintf(format string, args []interface{}) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
