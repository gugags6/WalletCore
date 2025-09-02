package gateway

import "github.com.br/devfullcycle/fc-ms-wallet/internal/entity"

type ClientGateway interface {
	Save(client *entity.Client) error
	Get(id string) (*entity.Client, error)
}