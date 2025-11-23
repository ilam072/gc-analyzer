package service

import "github.com/ilam072/gc-analyzer/internal/metrics/types"

type StatsGetter interface {
	GetMetrics() types.Metrics
}

type Metrics struct {
	stats StatsGetter
}

func NewMetrics(statsGetter StatsGetter) *Metrics {
	return &Metrics{stats: statsGetter}
}

func (m *Metrics) GetMetrics() types.Metrics {
	return m.stats.GetMetrics()
}
