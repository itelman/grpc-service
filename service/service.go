package service

import (
	"context"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// myService holds everything the microservice needs: the ACL rules it was
// started with, and the admin hub that fans logging/statistics out to
// whoever is connected. Keeping it all in one struct (rather than package
// level variables) is what lets StartMyMicroservice be called repeatedly,
// each time with its own independent state, as the tests do.
type myService struct {
	acl aclRules
	hub *adminHub
}

func newMyService(acl aclRules) *myService {
	return &myService{
		acl: acl,
		hub: newAdminHub(),
	}
}

// ---------------------------------------------------------------------
// Biz: the business logic. It doesn't do anything - it only has to exist
// and be reachable through the ACL/logging/statistics machinery below.
// ---------------------------------------------------------------------

func (s *myService) Check(_ context.Context, _ *Nothing) (*Nothing, error) {
	return &Nothing{}, nil
}

func (s *myService) Add(_ context.Context, _ *Nothing) (*Nothing, error) {
	return &Nothing{}, nil
}

func (s *myService) Test(_ context.Context, _ *Nothing) (*Nothing, error) {
	return &Nothing{}, nil
}

// ---------------------------------------------------------------------
// Admin: logging and statistics, both plain streaming fan-out readers on
// top of the shared hub.
// ---------------------------------------------------------------------

func (s *myService) Logging(_ *Nothing, stream Admin_LoggingServer) error {
	id, ch := s.hub.addLogListener()
	defer s.hub.removeLogListener(id)

	ctx := stream.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case evt := <-ch:
			if err := stream.Send(evt); err != nil {
				return err
			}
		}
	}
}

func (s *myService) Statistics(in *StatInterval, stream Admin_StatisticsServer) error {
	interval := time.Duration(in.GetIntervalSeconds()) * time.Second
	if interval <= 0 {
		interval = time.Second
	}

	id, counter := s.hub.addStatListener()
	defer s.hub.removeStatListener(id)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	ctx := stream.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := stream.Send(counter.snapshotAndReset()); err != nil {
				return err
			}
		}
	}
}

// ---------------------------------------------------------------------
// ACL + logging/statistics interceptors - these wrap every single RPC,
// streaming or unary, on both services.
// ---------------------------------------------------------------------

// clientHost pulls the caller's address out of the context (NOT the
// server's own listen address - see hw7.md).
func clientHost(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok || p.Addr == nil {
		return ""
	}
	return p.Addr.String()
}

// authorizeAndRecord is shared by the unary and stream interceptors: reject
// the call if the consumer isn't allowed to use fullMethod, otherwise report
// it to the admin hub before letting it through.
func (s *myService) authorizeAndRecord(ctx context.Context, fullMethod string) error {
	consumer, ok := consumerFromContext(ctx)
	if !ok || !s.acl.allowed(consumer, fullMethod) {
		return status.Error(codes.Unauthenticated, "access denied for method "+fullMethod)
	}
	s.hub.record(&Event{
		Timestamp: time.Now().Unix(),
		Consumer:  consumer,
		Method:    fullMethod,
		Host:      clientHost(ctx),
	})
	return nil
}

func (s *myService) unaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	if err := s.authorizeAndRecord(ctx, info.FullMethod); err != nil {
		return nil, err
	}
	return handler(ctx, req)
}

func (s *myService) streamInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	if err := s.authorizeAndRecord(ss.Context(), info.FullMethod); err != nil {
		return err
	}
	return handler(srv, ss)
}

// ---------------------------------------------------------------------
// Startup / shutdown
// ---------------------------------------------------------------------

// StartMyMicroservice parses the ACL, binds addr and starts serving in the
// background, returning as soon as the socket is bound. Cancelling ctx stops
// the gRPC server and frees the port; every goroutine it starts exits once
// that happens.
func StartMyMicroservice(ctx context.Context, addr string, aclData string) error {
	acl, err := parseACL(aclData)
	if err != nil {
		return err
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	svc := newMyService(acl)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(svc.unaryInterceptor),
		grpc.StreamInterceptor(svc.streamInterceptor),
	)

	RegisterBizServer(grpcServer, svc)
	RegisterAdminServer(grpcServer, svc)

	go func() {
		_ = grpcServer.Serve(lis)
	}()

	go func() {
		<-ctx.Done()
		grpcServer.Stop()
	}()

	return nil
}
