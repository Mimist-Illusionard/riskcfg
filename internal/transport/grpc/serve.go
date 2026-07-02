package grpc

import (
	"log"
	"net"

	riskcfgv1 "github.com/Mimist-Illusionard/riskcfg/api/grpc/v1"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"google.golang.org/grpc"
)

func Serve(r *rules.Registry, port string) error {
	s := grpc.NewServer(
		grpc.UnaryInterceptor(logInterceptor))

	riskcfgv1.RegisterRuleCheckerServiceServer(s, NewRuleChecker(r))

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	log.Printf("gRPC server listening grpc on port :%s", port)
	return s.Serve(listener)
}
