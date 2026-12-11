package sgrpc

import (
	"context"
	"net"
	"os"
	"testing"

	"tablelink/config"

	"github.com/runsystemid/golog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestMain(m *testing.M) {
	tmpDir, err := os.MkdirTemp("", "sgrpc-golog-*")
	if err == nil {
		golog.Load(golog.Config{FileLocation: tmpDir})
	}
	code := m.Run()
	if tmpDir != "" {
		_ = os.RemoveAll(tmpDir)
	}
	os.Exit(code)
}

func TestGrpc_Startup(t *testing.T) {
	g := &Grpc{
		Conf: &config.Config{
			Http: config.HttpConfig{
				ReadTimeout:  10,
				WriteTimeout: 10,
			},
		},
	}

	err := g.Startup()
	assert.NoError(t, err)
	assert.NotNil(t, g.Server)
}

func TestGrpc_Shutdown(t *testing.T) {
	g := &Grpc{
		Conf: &config.Config{
			Http: config.HttpConfig{
				ReadTimeout: 10,
			},
		},
	}

	// Shutdown before Startup should be a safe no-op.
	assert.NoError(t, g.Shutdown())

	require.NoError(t, g.Startup())
	assert.NoError(t, g.Shutdown())
}

func TestGrpc_ListenWithoutStartup(t *testing.T) {
	g := &Grpc{}
	err := g.Listen(":0")
	assert.Error(t, err)
}

func TestGrpc_InterceptorsAndServe(t *testing.T) {
	g := &Grpc{
		Conf: &config.Config{
			Http: config.HttpConfig{ReadTimeout: 5},
		},
	}
	require.NoError(t, g.Startup())

	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(g.Server, healthSrv)

	lis := bufconn.Listen(1024 * 1024)
	go func() {
		_ = g.Serve(lis)
	}()
	t.Cleanup(func() {
		_ = g.Shutdown()
	})

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = conn.Close()
	})

	client := healthpb.NewHealthClient(conn)

	var respHeader metadata.MD
	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-correlation-id", "trace-123"))
	resp, err := client.Check(ctx, &healthpb.HealthCheckRequest{}, grpc.Header(&respHeader))
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
	assert.Equal(t, []string{"trace-123"}, respHeader.Get("x-trace-id"))
}

func TestGrpc_RecoverUnaryInterceptor(t *testing.T) {
	interceptor := recoverUnaryInterceptor()
	_, err := interceptor(
		context.Background(),
		nil,
		&grpc.UnaryServerInfo{FullMethod: "/test.Service/Panic"},
		func(context.Context, any) (any, error) {
			panic("boom")
		},
	)

	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
}
