package metrics

import (
	"context"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type MetricsServer struct{ srv *http.Server }

func MustStartMetrics(lg *zap.Logger, addr string) *MetricsServer {
	srv := &http.Server{Addr: addr, Handler: promhttp.Handler()}
	go func() {
		lg.Info("metrics listen", zap.Any("addr", addr))
		_ = srv.ListenAndServe()
	}()

	return &MetricsServer{srv}
}

func (m *MetricsServer) Shutdown(ctx context.Context) error { return m.srv.Shutdown(ctx) }
