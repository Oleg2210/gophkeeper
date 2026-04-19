package client

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/Oleg2210/gophkeeper/proto"
)

type Client struct {
	grpc  pb.GophKeeperClient
	token string
}

func New(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &Client{grpc: pb.NewGophKeeperClient(conn)}, nil
}

func (c *Client) GRPC() pb.GophKeeperClient {
	return c.grpc
}

func (c *Client) SetToken(token string) {
	c.token = token
}

func (c *Client) Token() string {
	return c.token
}
