package main

import (
	"errors"
	"os"
	netctl "github.com/Ornelio-Chauque/nectl/cli"
	"github.com/Ornelio-Chauque/nectl/internal"
	"github.com/Ornelio-Chauque/nectl/internal/storage"
)



func init(){
	err := bootStrap();
	if err !=nil {
		panic(err)
	}

}

// check netctl system prerequisites and try to setup all necessary files and folder in case they dont exist
func bootStrap() error{
	// Data  are stored at /var/lib/netctl/
	//var/lib/netctl/network - network data
	//var/lib/netctl/ipam - ip addr mapping store
	// Each create network will have a file in network with network-mane.json and network-name.db
	//config at /etc/netctl

	err:=os.MkdirAll(storage.NETWORK_DIR, 0744)
	if err !=nil{
		return err
	}

	err=os.MkdirAll(storage.IPAM_DIR, 0744)
	if err !=nil{
		return  err
	}
	return nil;
}

func main(){
	netctl.Execute(); 
}