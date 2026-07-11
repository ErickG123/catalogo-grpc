package main

import (
	"context"
	"fmt"
	"time"

	"catalogo-grpc/proto/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Printf("Não foi possível conectar ao servidor gRPC: %v\n", err)
		return
	}
	defer conn.Close()

	client := pb.NewCatalogoServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	req := &pb.AnimeRequest{
		AnimeId: "shingeki",
	}

	res, err := client.ObterAnime(ctx, req)
	if err != nil {
		fmt.Printf("Erro ao chamar o método ObterAnime: %v\n", err)
		return
	}

	fmt.Println("--- Resposta do Servidor gRPC ---")
	fmt.Printf("ID: %s\n", res.Id)
	fmt.Printf("Título: %s\n", res.Titulo)
	fmt.Printf("Sinopse: %s\n", res.Sinopse)
	fmt.Println("Episódios Disponíveis:")
	for _, ep := range res.Episodios {
		fmt.Printf("  - %s\n", ep)
	}
}
