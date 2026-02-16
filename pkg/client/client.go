package client

import (
	"fmt"
	"net"
	"time"
)

type Client struct {
	address string
	conn    net.Conn
	timeout time.Duration
}

type ClientConfig struct {
	Address  string
	Timeout  time.Duration
	Database string
}

func NewClient(config ClientConfig) (*Client, error) {
	return &Client{
		address: config.Address,
		timeout: config.Timeout,
	}, nil
}

func (c *Client) Connect() error {
	conn, err := net.DialTimeout("tcp", c.address, c.timeout)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}

	c.conn = conn
	return nil
}

func (c *Client) Disconnect() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) Execute(query string) (string, error) {
	if c.conn == nil {
		if err := c.Connect(); err != nil {
			return "", err
		}
	}

	return "result", nil
}

func (c *Client) Query(query string) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *Client) UseDatabase(dbName string) error {
	return nil
}

func (c *Client) Ping() error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	return nil
}
