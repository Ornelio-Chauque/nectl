package internal

import (
	"fmt"
	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
	mstorage "github.com/Ornelio-Chauque/nectl/internal/storage"
)

 func CreateNetwork(networkName, netSubnetCIDR string) error{
	mNetwork,err := mnet.New(networkName, netSubnetCIDR);
	if err != nil{
		return  err;
	}
	network, err := mNetwork.Create()
	if err != nil{
		return err
	}
	err = mstorage.Add(network)
	if err != nil{
		return err
	}
	return nil;
 }

 func ListNeworks (){
	nets, err := mstorage.List();

	if err != nil{
		fmt.Println(err)
	}

	for i, mnetd :=  range nets{
		fmt.Printf("%d, %s, %s \n", i, mnetd.Name, mnetd.SubnetCIDR)
	}
 }

 func DeleteNetwork(netName string) error{
	mNetwork, err := mnet.NewFromName(netName);
	if err != nil{
		return err
	}
	err = mNetwork.Delete()
	if err != nil{
		return err
	}
	err = mstorage.Delete(netName)
	if err!= nil {
		return err
	}
	return  nil
 }