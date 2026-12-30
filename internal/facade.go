package internal

import (
	"errors"
	"fmt"
	"os"

	"github.com/Ornelio-Chauque/nectl/internal/ipam"
	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
	"github.com/Ornelio-Chauque/nectl/internal/storage"
	mstorage "github.com/Ornelio-Chauque/nectl/internal/storage"
	"github.com/vishvananda/netlink"
)

//Create network object persist it file, create IPAM related file and then realize the actual network device in host machine
func CreateNetwork(networkName, netSubnetCIDR string) error{
	mNetwork,err := mnet.New(networkName, netSubnetCIDR);
	if err != nil{
		return  err;
	}
	err = mstorage.Add(mNetwork)
	if err != nil{
		fmt.Println("store realization fail")
		return err
	}
	fmt.Println("Stored at storage")
	netIpBitmap := ipam.NewBitmap(mNetwork)
	err = netIpBitmap.Create(mNetwork.Name)
	if err != nil{
		fmt.Println("pam realization error")
		return err
	}
	fmt.Println("Stored at ipam")
	err = mNetwork.Create()
	if err != nil{
		fmt.Println("net realization failing")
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

 func BootStrapDirs() error{
	// Data  are stored at /var/lib/netctl/
	//var/lib/netctl/network - network data
	//var/lib/netctl/ipam - ip addr mapping store
	// Each create network will have a file in network with network-mane.json and network-name.db
	//config at /etc/netctl

	err:=os.MkdirAll(storage.NETWORK_DIR, 0744)
	if err !=nil{
		return err
	}

	err=os.MkdirAll(ipam.IPAM_DIR, 0744)
	if err !=nil{
		return  err
	}
	return nil;
}