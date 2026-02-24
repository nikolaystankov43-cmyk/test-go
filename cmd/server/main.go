package main

import (
	"context"
	"flag"
	"log"
	"net"
	"product-catalog-service/internal/services"
	productv1 "product-catalog-service/proto/product/v1"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	db := flag.String("db", "projects/test/instances/default/databases/product", "Spanner database path (e.g. projects/p/instances/i/databases/d)")
	addr := flag.String("addr", ":50051", "gRPC listen address")
	flag.Parse()

	ctx := context.Background()
	client, err := spanner.NewClient(ctx, *db)
	if err != nil {
		log.Fatalf("spanner.NewClient: %v", err)
	}
	defer client.Close()

	opts := services.Options{SpannerClient: client}
	handler := services.ProductHandler(opts)

	srv := grpc.NewServer()
	productv1.RegisterProductServiceServer(srv, handler)
	reflection.Register(srv)

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("listening on %s", *addr)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
