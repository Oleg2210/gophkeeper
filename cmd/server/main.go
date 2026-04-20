package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/Oleg2210/gophkeeper/internal/server/config"
	"github.com/Oleg2210/gophkeeper/internal/server/handlers"
	grpchandler "github.com/Oleg2210/gophkeeper/internal/server/handlers"
	"github.com/Oleg2210/gophkeeper/internal/server/repository"
	"github.com/Oleg2210/gophkeeper/internal/server/service"
	pb "github.com/Oleg2210/gophkeeper/proto"
)

func main() {
	cfg := config.New()

	stor, err := repository.NewDBStorage(cfg.DatabaseDSN)
	if err != nil {
		log.Fatal("failed to connect to db:", err)
	}
	defer func() {
		err := stor.Close()
		if err != nil {
			log.Fatal("storage close error: %w", err)
		}
	}()

	jwtSvc := handlers.NewJWTService(cfg.JWTSecret, cfg.JWTTTL)
	svc := service.New(stor)
	handler := grpchandler.New(svc, jwtSvc)

	grpcServer := grpc.NewServer()
	pb.RegisterGophKeeperServer(grpcServer, handler)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatal("failed to listen:", err)
	}

	log.Printf("gRPC server started on %s", cfg.GRPCAddr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal("failed to serve:", err)
	}
}
