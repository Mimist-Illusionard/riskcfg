package grpc

import (
	"context"
	"log"
	"math/rand"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	idLength        = 8
	requestIDHeader = "X-Request-ID"
	charset         = "abcdefghijklmnopqrstuvwxyz0123456789"
)

func logInterceptor(ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	start := time.Now()
	reqID := generateID()
	md, _ := metadata.FromIncomingContext(ctx)
	md.Append(requestIDHeader, reqID)

	reply, err := handler(ctx, req)

	log.Printf(
		"LOG [%s] req=%#v time: %v, err =%v\n",
		reqID, info.FullMethod, time.Since(start), err,
	)

	return reply, err
}

func generateID() string {
	b := make([]byte, idLength)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}

	return string(b)
}
