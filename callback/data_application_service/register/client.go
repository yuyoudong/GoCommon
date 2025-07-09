package register

import grpc "google.golang.org/grpc"

type Client struct {
	conn grpc.ClientConnInterface
}

func New(conn grpc.ClientConnInterface) *Client { return &Client{conn: conn} }

// DataApplicationService implements Interface.
func (c *Client) DataApplicationService() DataApplicationServiceCallbackServiceClient {
	return NewDataApplicationServiceCallbackServiceClient(c.conn)
}

var _ Interface = &Client{}
