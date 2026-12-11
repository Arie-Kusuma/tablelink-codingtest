package sgrpc

import (
	"context"
	"fmt"
	"net"
	"runtime/debug"
	"time"

	"tablelink/config"
	"tablelink/internal/domain/shared/identity"

	"github.com/runsystemid/golog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type traceIDContextKey struct{}

// Grpc manages the gRPC server lifecycle inside gontainer.
type Grpc struct {
	*grpc.Server
	Conf *config.Config `inject:"config"`
}

// Startup initializes the gRPC server with timeouts, keepalive, interceptors, and reflection.
func (g *Grpc) Startup() error {
	opts := []grpc.ServerOption{
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    30 * time.Second,
			Timeout: 10 * time.Second,
		}),
		grpc.ChainUnaryInterceptor(
			recoverUnaryInterceptor(),
			traceUnaryInterceptor(),
			logUnaryInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			recoverStreamInterceptor(),
		),
	}

	if g.Conf != nil && g.Conf.Http.ReadTimeout > 0 {
		opts = append(opts, grpc.ConnectionTimeout(time.Duration(g.Conf.Http.ReadTimeout)*time.Second))
	}

	g.Server = grpc.NewServer(opts...)
	reflection.Register(g.Server)

	return nil
}

// Listen binds a TCP listener on addr and serves incoming gRPC requests.
func (g *Grpc) Listen(addr string) error {
	if g.Server == nil {
		return fmt.Errorf("sgrpc: server is not initialized; call Startup first")
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	return g.Server.Serve(lis)
}

// Shutdown gracefully stops the gRPC server.
func (g *Grpc) Shutdown() error {
	if g.Server == nil {
		return nil
	}

	g.Server.GracefulStop()
	return nil
}

// TraceIDFromContext returns the request trace ID attached by the trace interceptor.
func TraceIDFromContext(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDContextKey{}).(string); ok {
		return traceID
	}
	return ""
}

func recoverUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = recoverToError(ctx, info.FullMethod, r)
			}
		}()

		return handler(ctx, req)
	}
}

func recoverStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = recoverToError(ss.Context(), info.FullMethod, r)
			}
		}()

		return handler(srv, ss)
	}
}

func recoverToError(ctx context.Context, method string, r any) error {
	err, ok := r.(error)
	if !ok {
		err = fmt.Errorf("%v", r)
	}

	golog.Error(ctx, fmt.Sprintf("grpc panic recovered on %s: %s", method, debug.Stack()), err)
	return status.Error(codes.Internal, "internal server error")
}

func traceUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		traceID := extractTraceID(ctx)
		ctx = context.WithValue(ctx, traceIDContextKey{}, traceID)
		// Best-effort response header; ignore error when called without a transport stream (e.g., unit tests).
		_ = grpc.SetHeader(ctx, metadata.Pairs("x-trace-id", traceID))

		return handler(ctx, req)
	}
}

func extractTraceID(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		for _, key := range []string{"x-correlation-id", "x-request-id", "x-trace-id"} {
			if vals := md.Get(key); len(vals) > 0 && vals[0] != "" {
				return vals[0]
			}
		}
	}

	return identity.NewID().String()
}

func logUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		startTime := time.Now()
		resp, err := handler(ctx, req)

		var md metadata.MD
		if incoming, ok := metadata.FromIncomingContext(ctx); ok {
			md = incoming
		}

		var srcIP string
		if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
			srcIP = p.Addr.String()
		}

		grpcCode := status.Code(err)
		golog.TDR(ctx, golog.LogModel{
			TraceID:      TraceIDFromContext(ctx),
			SrcIP:        srcIP,
			Path:         info.FullMethod,
			Method:       "GRPC",
			Header:       md,
			Request:      req,
			StatusCode:   grpcCode.String(),
			Response:     resp,
			ResponseTime: time.Since(startTime),
			Error:        err,
		})

		return resp, err
	}
}
