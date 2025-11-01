package main

import (
    "fmt"
    "log"
    "net/rpc"
    "os"
)

type Player struct {
    ID    int
    Name  string
    PosX  int
    PosY  int
}

type CreatePlayerRequest struct {
    Name  string
    PosX  int
    PosY  int
}

type GetPlayerRequest struct {
    ID int
}

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Uso: go run client.go <endereço:porta>")
        os.Exit(1)
    }

    serverAddr := os.Args[1] // Ex: "localhost:1234"

    client, err := rpc.Dial("tcp", serverAddr)
    if err != nil {
        log.Fatal("Erro ao conectar:", err)
    }

    // Criar jogador
    createReq := CreatePlayerRequest{PosX: 100, PosY: 100, Name: "Jogador1"}
    var newPlayer Player
    err = client.Call("PlayerService.CreatePlayer", &createReq, &newPlayer)
    if err != nil {
        log.Fatal("Erro ao criar jogador:", err)
    }
    fmt.Println("Jogador criado:", newPlayer)

    // Obter jogador pelo ID
    var fetched Player
    getReq := GetPlayerRequest{ID: newPlayer.ID}
    err = client.Call("PlayerService.GetPlayer", &getReq, &fetched)
    if err != nil {
        log.Fatal("Erro ao buscar jogador:", err)
    }
    fmt.Println("Jogador encontrado:", fetched)

    // Listar todos os jogadores
    var allPlayers []Player
    err = client.Call("PlayerService.ListPlayers", &struct{}{}, &allPlayers)
    if err != nil {
        log.Fatal("Erro ao listar jogadores:", err)
    }

    fmt.Println("Todos os jogadores:")
    for _, p := range allPlayers {
        fmt.Printf("ID: %d, Nome: %s, Posição: (%d, %d)\n", p.ID, p.Name, p.PosX, p.PosY)
    }
}
