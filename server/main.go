package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"catalogo-grpc/proto/pb"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCatalogoServiceServer
}

func (s *server) ObterAnime(ctx context.Context, req *pb.AnimeRequest) (*pb.AnimeResponse, error) {
	if req.AnimeId == "" {
		return nil, errors.New("o ID do anime não pode ser vazio")
	}

	if req.AnimeId == "shingeki" {
		return &pb.AnimeResponse{
			Id:      "shingeki",
			Titulo:  "Attack on Titan",
			Sinopse: "A humanidade luta contra gigantes monstruosos.",
			Episodios: []string{
				"Episódio 1: Para Você, 2000 Anos No Futuro",
				"Episódio 2: Aquele Dia",
				"Episódio 3: Uma Alvorada Obscura",
			},
		}, nil
	}

	return nil, errors.New("anime não encontrado no catálogo")
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		fmt.Printf("Falha ao abrir porta TCP: %v\n", err)
		return
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCatalogoServiceServer(grpcServer, &server{})

	fmt.Println("Servidor gRPC do Catálogo rodando na porta :50051...")

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			fmt.Printf("Falha ao rodar o servidor gRPC: %v\n", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch

	fmt.Println("Desligando o servidor gRPC graciosamente...")
	grpcServer.GracefulStop()
	lis.Close()
}
