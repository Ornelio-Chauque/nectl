package storage

import (
	"encoding/gob"
	"os"
	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
)

const(
	NETWORK_DIR string = "/var/lib/netctl/network";
	IPAM_DIR string = "/var/lib/netctl/ipam";
	CONFIG_DIR string = "/var/etc/netctl";
	DEFAULT_NETWORK_FILE= "netctl"
	DEFAULT_IPAM_FILE = "netctl.db"
	DEFAULT_SUBNET_CIDR = "19.5.1.0/24"
	DEFAULT_NETWORK_NAME = "netctl"
)

var networkDB []mnet.Network;

func Init(){
	networkDB  = make([]mnet.Network, 0);
}


// only covered only happy path
func Add(n mnet.Network) error{
	//Still in memory
	networkDB = append(networkDB, n);

	netFile, err := os.OpenFile(NETWORK_DIR+"/"+n.Name, os.O_CREATE | os.O_RDWR, 0744);
	if err != nil{
		return  err; 
	}
	
	defer netFile.Close()

	/*
	IPamFile, err := os.OpenFile(IPAM_DIR+"/"+n.Name, os.O_CREATE | os.O_RDWR, 0744);
	if err != nil{
		fmt.Println(err)
		os.Exit(2)
	}
	err = defaultIPam.Close()
	if err !=nil{
		fmt.Println(err)
		os.Exit(2)
	}*/

	serializeNet := gob.NewEncoder(netFile)
	err = serializeNet.Encode(n)
	if err != nil{
		return  err
	}
	return  nil;
}

// Try to get the network from the storage and return the network and nil if found
//in case the network is not found return the error
func Get(netName string) (mnet.Network, error){

	fileInfo, err:=os.Stat(NETWORK_DIR);

	if err != nil{
		return mnet.Network{}, err
	}

	if !fileInfo.IsDir(){
		return mnet.Network{}, ErrorFactory(NETCTL_DIR_NOT_EXISTS)
	}
	nets, err := os.ReadDir(NETWORK_DIR)
	if err != nil{
		return mnet.Network{}, err
	}

	for _, nt := range nets{
		if !nt.IsDir() && nt.Name() == netName{
			f, err := os.OpenFile(NETWORK_DIR+"/"+nt.Name(), os.O_RDONLY,0744); 
			if err != nil{
				return  mnet.Network{}, err
			}
			n := &mnet.Network{};
			defer f.Close(); 
			gob.NewDecoder(f).Decode(n);
			return *n, nil; 
		}
		
		continue
	}

	// In case the is not found 
	return  mnet.Network{}, ErrorFactory(NETWORK_NOT_FOUND); 
}

func Delete(n mnet.Network) error{


	err := os.Remove(NETWORK_DIR+"/"+n.Name)
	if err != nil{
		return err
	}

	//In Ephermal in memory store implementation
	/* newNetDB := make([]mnet.Network, 0)
	for _,  net :=  range networkDB {
		if net.Name == netName{
			continue
		}
		newNetDB = append(newNetDB,net)
	}
	networkDB = newNetDB;  */
	return nil
}

func List() ([]mnet.Network, error){
	//Error in case the read from others sources that memory
    networkDB := []mnet.Network{}; 

	fileInfo, err:=os.Stat(NETWORK_DIR);
	if err != nil{
		return []mnet.Network{}, err
	}

	if !fileInfo.IsDir(){
		return []mnet.Network{}, ErrorFactory(NETCTL_DIR_NOT_EXISTS)
	}
	nets, err := os.ReadDir(NETWORK_DIR)
	if err != nil{
		return []mnet.Network{}, err
	}

	for _, nt := range nets{
		if nt.IsDir(){
			continue
		}
		f, err := os.OpenFile(NETWORK_DIR+"/"+nt.Name(),os.O_RDONLY, 0744); 
		if err != nil{
			return  []mnet.Network{}, err
		}
		n := &mnet.Network{};
		defer f.Close(); 
		gob.NewDecoder(f).Decode(n);
		networkDB = append(networkDB, *n)
	}
	return networkDB, nil;
}