package internal

import (
	"errors"
	"fmt"
	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
	"github.com/Ornelio-Chauque/nectl/internal/storage"
	mstorage "github.com/Ornelio-Chauque/nectl/internal/storage"
	"github.com/vishvananda/netlink"
)

 func CreateNetwork(networkName, netSubnetCIDR string) error{
	mNetwork,err := mnet.New(networkName, netSubnetCIDR);
	if err != nil{
		return  err;
	}
	err = mstorage.Add(mNetwork)
	if err != nil{
		return err
	}
	err = mNetwork.Create()
	if err != nil{
		return err
	}
	
	return nil;
 }

 func ListNeworks () error{
	nets, err := mstorage.List();

	if err != nil{
		return err
	}

	for i, mnetd :=  range nets{
		fmt.Printf("%d, %s, %s \n", i, mnetd.Name, mnetd.SubnetCIDR)
	}
	return  nil;
 }

 func DescribeNetwork(netName string) error{
	n, err := storage.Get(netName);
	if err != nil{
		return err;
	}
	fmt.Printf("%s, %s \n", n.Name, n.SubnetCIDR)
	return nil; 
 }

 func DeleteNetwork(netName string) error{

	mNetwork, err := storage.Get(netName);
	if err != nil{
		return err
	}
	
	err = mNetwork.Delete()
	//The actual device does not exist in kernel but exist at netctl db, so for data consistency and sync delete from netctl db
	var linkNotFound netlink.LinkNotFoundError;
	if errors.As(err, &linkNotFound) {
		err = mstorage.Delete(mNetwork)
		if err != nil{
			return err
		}
		return  nil
		
	}else if err != nil{
		return err
	}
	err = mstorage.Delete(mNetwork)
	if err!= nil {
		return err
	}
	return  nil
 }