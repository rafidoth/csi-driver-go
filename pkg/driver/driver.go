package driver

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path"
	"path/filepath"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
)

const (
	DefaultName = "mycsi.rafidoth.dev"
)

type Driver struct {
   	csi.UnimplementedNodeServer
    csi.UnimplementedControllerServer
	csi.UnimplementedIdentityServer
	name     string
	region   string
	endpoint string
	server   *grpc.Server
}



type InputParams struct {
	Name     string
	Endpoint string
	Token    string
	Region   string
}

func NewDriver(params InputParams) *Driver {
	return &Driver{
		name:     params.Name,
		region:   params.Region,
		endpoint: params.Endpoint,
	}
}

func (d *Driver) Start() error {
	url, err := url.Parse(d.endpoint)
	if err != nil {
		return fmt.Errorf("failed to parse endpoint URL: %w", err)
	}

	if url.Scheme != "unix" {
		return fmt.Errorf("only unix domain sockets are supported, got: %s", url.Scheme)

	}

	grpcAddress := path.Join(url.Host, filepath.FromSlash(url.Path))
	if url.Host == "" {
		grpcAddress = filepath.FromSlash(url.Path)
	}

	if err :=  os.Remove(grpcAddress); err != nil && !os.IsExist(err) {
		return fmt.Errorf("failed to remove existing socket file %s: %w", grpcAddress, err)

	}

	listener, err := net.Listen(url.Scheme, grpcAddress)

	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", grpcAddress, err)
	}

	d.server = grpc.NewServer()
	csi.RegisterNodeServer(d.server, d)
	csi.RegisterControllerServer(d.server, d)
	csi.RegisterIdentityServer(d.server, d)

	return d.server.Serve(listener)

}
