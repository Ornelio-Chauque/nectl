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
	_ , err = os.Stat(storage.NETWORK_DIR+"/"+storage.DEFAULT_NETWORK_FILE);
	
	if err == nil{
		//Default net exist do nothing
		return  nil;
	}else if  errors.Is(err, os.ErrNotExist){
		//Default net does not exist create
		internal.CreateNetwork(storage.DEFAULT_NETWORK_NAME, storage.DEFAULT_SUBNET_CIDR);
		return  nil; 
	}else {
		return err
	}
}

func main(){
	netctl.Execute(); 
}