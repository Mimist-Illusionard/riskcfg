package grpc

import (
	"context"
	"log"
	"net"
	"os/signal"
	"syscall"

	riskcfgv1 "github.com/Mimist-Illusionard/riskcfg/api/grpc/v1"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"google.golang.org/grpc"
)

func Serve(r *rules.Registry, port string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := grpc.NewServer(
		grpc.UnaryInterceptor(logInterceptor))

	riskcfgv1.RegisterRuleCheckerServiceServer(s, NewRuleChecker(r))

	go func() {
		<-ctx.Done()
		s.GracefulStop()
	}()

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	log.Printf("gRPC server listening grpc on port :%s", port)
	return s.Serve(listener)
}
