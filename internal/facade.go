package internal

import (
	"fmt"
	"os"

	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
	mstorage "github.com/Ornelio-Chauque/nectl/internal/storage"
)

 func CreateNetwork(){
	mNetwork,err := mnet.New("dema-br", "10.10.0.0/16");
	if err != nil{
		fmt.Println(err.Error())
		os.Exit(2)
	}
	network, err := mNetwork.Create()
	if err != nil{
		fmt.Println(err)
		os.Exit(2)
	}
	err = mstorage.Add(network)
	if err != nil{
		fmt.Println(err)
	}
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

 func DeleteNetwork(netName string){
	mNetwork, err := mnet.NewFromName(netName);
	if err != nil{
		fmt.Println(err)
	}
	err = mNetwork.Delete()
	if err != nil{
		fmt.Println(err)
	}
	mstorage.Delete(netName)
 }