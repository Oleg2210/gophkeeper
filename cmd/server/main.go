package main

import (
	"log"
	"net"

	"github.com/Oleg2210/gophkeeper/internal/server/handlers"
	"github.com/Oleg2210/gophkeeper/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	lis, err := net.Listen("tcp", ":3200")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	proto.RegisterGophKeeperServer(grpcServer, &handlers.GophKeeperServer{})

	log.Println("Server started on :3200")
	// удалим позже
	reflection.Register(grpcServer)
	grpcServer.Serve(lis)
}
