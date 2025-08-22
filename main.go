package main

import (
	"flag"
	"fmt"

	"github.com/rafidoth/csi-driver/pkg/driver"
)



func main(){
	var(
		endpoint = flag.String("endpoint","defaultValue", "Endpoint of gRPC server")
		token = flag.String("token", "defaultValue", "Token of the storage provider")
		region = flag.String("region", "ams3", "region where the volumes are going to be provisioned")
	)
	flag.Parse()

	fmt.Println(*endpoint, *token, *region)

	drvr := driver.NewDriver(driver.InputParams{
		Name : driver.DefaultName,
		// unix :///var/lib/csi/sockets/csi.sock
		Endpoint: *endpoint,
		Token: *token,
		Region: *region,
	})

	if err := drvr.Start(); err != nil {
		fmt.Printf("Failed to start driver: %v\n", err)
		return
	}


}
