package xmetric

import (
	"github.com/5idu/pilot/pkg/constant"

	"github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

// Int64CounterObserverVecOpts ...
type Int64CounterObserverVecOpts struct {
	Name string
	Desc string
}

// Build ...
func (opts Int64CounterObserverVecOpts) Build() *int64CounterObserverVec {
	counter, err := otel.Meter(constant.AppName()).Int64ObservableCounter(opts.Name,
		metric.WithDescription(opts.Desc),
	)
	if err != nil {
		panic(errors.WithMessage(err, "build int64 observe counter"))
	}
	return &int64CounterObserverVec{counter}
}

// NewInt64CounterObserverVecOpts ...
func NewInt64CounterObserverVecOpts(name string, desc string) *int64CounterObserverVec {
	return Int64CounterObserverVecOpts{
		Name: name,
		Desc: desc,
	}.Build()
}

type int64CounterObserverVec struct {
	metric.Int64ObservableCounter
}

// Add ...
func (counter *int64CounterObserverVec) Observe(f metric.Callback) (metric.Registration, error) {
	return otel.Meter(constant.AppName()).RegisterCallback(f, counter.Int64ObservableCounter)
}
