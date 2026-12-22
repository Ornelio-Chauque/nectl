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
func AddNetwork(n mnet.Network){
	networkDB = append(networkDB, n);
	fmt.Println("new network with name %s and subnet %s added", n.Name, n.SubnetCIDR);
}

func DeleteNetwork(netName string) bool{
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