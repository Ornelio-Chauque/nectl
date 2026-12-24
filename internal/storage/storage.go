package storage

import (
	mnet "github.com/Ornelio-Chauque/nectl/internal/network";
)
var networkDB []mnet.Network;

func Init(){
	networkDB  = make([]mnet.Network, 0);
}


// only covered only happy path
func Add(n mnet.Network) error{
	networkDB = append(networkDB, n);
	return  nil;
}

func Delete(netName string) error{
	newNetDB := make([]mnet.Network, 0)
	for _,  net :=  range networkDB {
		if net.Name == netName{
			continue
		}
		newNetDB = append(newNetDB,net)
	}
	networkDB = newNetDB; 
	return nil
}

func List() ([]mnet.Network, error){
	//Error in case the read from others sources that memory
	return networkDB, nil;
}