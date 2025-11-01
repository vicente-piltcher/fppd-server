package main

import (
    "errors"
    "fmt"
    "log"
    "net"
    "net/rpc"
    "sync"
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

type PostPlayerPositionRequest struct {
	ID	 int
	PosX int
	PosY int
}

type PlayerService struct {
    mu    sync.Mutex
    players map[int]Player
    nextID int
}

func (s *PlayerService) CreatePlayer(req *CreatePlayerRequest, resp *Player) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    s.nextID++
    player := Player{ID: s.nextID, Name: req.Name, PosX: req.PosX, PosY: req.PosY}
    s.players[player.ID] = player
    *resp = player
    return nil
}

func (s *PlayerService) UpdatePlayerPosition(req *PostPlayerPositionRequest, _ *struct{}) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    player := s.players[req.ID]
    player.PosX = req.PosX
    player.PosY = req.PosY

    s.players[req.ID] = player
    fmt.Printf("Player ID: %d // Posicao X: %d // Posicao Y: %d\n", player.ID, player.PosX, player.PosY)
    return nil
}

func (s *PlayerService) GetPlayer(req *GetPlayerRequest, resp *Player) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    player, ok := s.players[req.ID]
    if !ok {
        return errors.New("jogador não encontrado")
    }
    *resp = player
    return nil
}

func (s *PlayerService) ListPlayers(_ *struct{}, resp *[]Player) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    var list []Player
    for _, player := range s.players {
        list = append(list, player)
    }
    *resp = list
    return nil
}


func main() {
    service := &PlayerService{
        players: make(map[int]Player),
        nextID: 0,
    }

    rpc.Register(service)
    listener, err := net.Listen("tcp", ":8932")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Servidor RPC iniciado em :8932")

    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Println("Erro ao aceitar conexão:", err)
            continue
        }
        go rpc.ServeConn(conn)
    }
}
