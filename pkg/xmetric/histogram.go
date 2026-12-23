package xmetric

import (
	"context"
	"time"

	"github.com/5idu/pilot/pkg/constant"

	"github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// HistogramVecOpts ...
type HistogramVecOpts struct {
	Name string
	Desc string
}

// Build ...
func (opts HistogramVecOpts) Build() *histogramVec {
	histogram, err := otel.Meter(constant.AppName()).Int64Histogram(
		opts.Name,
		metric.WithUnit("microseconds"),
		metric.WithDescription(opts.Desc),
	)
	if err != nil {
		panic(errors.WithMessage(err, "build histogram"))
	}

	return &histogramVec{histogram: histogram}
}

// NewHistogramVec ...
func NewHistogramVec(name string, desc string) *histogramVec {
	return HistogramVecOpts{
		Name: name,
		Desc: desc,
	}.Build()
}

type histogramVec struct {
	histogram metric.Int64Histogram
}

// Observe ...
func (v *histogramVec) Record(ctx context.Context, dur time.Duration, attrs ...attribute.KeyValue) {
	v.histogram.Record(ctx, dur.Microseconds(), metric.WithAttributes(attrs...))
}
