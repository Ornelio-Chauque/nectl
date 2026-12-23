package storage

import (
	"fmt"
	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
)
var networkDB []mnet.Network;

func Init(){
	networkDB  = make([]mnet.Network, 0)
}


// only covered only happy path
func Add(n mnet.Network) error{
	networkDB = append(networkDB, n);
	fmt.Printf("new network with name %s and subnet %s added \n", n.Name, n.SubnetCIDR);
	return  nil;
}

func Delete(netName string) bool{
	newNetDB := make([]mnet.Network, 0)
	for _,  net :=  range networkDB {
		if net.Name == netName{
			continue
		}
		newNetDB = append(newNetDB,net)
	}
	networkDB = newNetDB; 
	return true
}

func List() ([]mnet.Network, error){
	//Error in case the read from others sources that memory
	return networkDB, nil;
}