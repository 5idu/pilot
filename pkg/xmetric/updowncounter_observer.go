package xmetric

import (
	"github.com/5idu/pilot/pkg/constant"

	"github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

// UpDownCounterObserverVecOpts ...
type UpDownCounterObserverVecOpts struct {
	Name string
	Desc string
}

// Build ...
func (opts UpDownCounterObserverVecOpts) Build() *upDownCounterObserverVec {
	counter, err := otel.Meter(constant.AppName()).Int64ObservableUpDownCounter(opts.Name,
		metric.WithDescription(opts.Desc),
	)
	if err != nil {
		panic(errors.WithMessage(err, "build int64 observe updown counter"))
	}
	return &upDownCounterObserverVec{counter}
}

// NewUpDownCounterObserverVecOpts ...
func NewUpDownCounterObserverVecOpts(name string, desc string) *upDownCounterObserverVec {
	return UpDownCounterObserverVecOpts{
		Name: name,
		Desc: desc,
	}.Build()
}

type upDownCounterObserverVec struct {
	metric.Int64ObservableUpDownCounter
}

// Add ...
func (counter *upDownCounterObserverVec) Observe(f metric.Callback) (metric.Registration, error) {
	return otel.Meter(constant.AppName()).RegisterCallback(f, counter.Int64ObservableUpDownCounter)
}
