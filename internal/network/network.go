package network

import (
	mstorage "github.com/Ornelio-Chauque/nectl/internal/storage"
)


func New(name string, subnet string) (Network,error) {

	// To be improved
	if name == "" || subnet == "" {
		return Network{}, ErrorFactory(INVALID_NETWORK_PARAMETER_ERROR)
	}

	return Network{
		Name:       name,
		SubnetCIDR: subnet,
	}, nil;

}



func (n *Network) Setup() (Network, error) {
	mBridge, err := n.createBridge();
	
	if err != nil{
		return Network{}, err 
	}
	n.Bridge =mBridge
	mstorage.AddNetwork(n)
	return *n, nil;
}

func (n *Network) createBridge() (Bridge,error){
	// implement the logic of bridge criation
	return  Bridge{
		Name: n.Name,
		Ip: n.firstIP(),
	}, nil 
}

func (n *Network)firstIP() string{
	//implement the first ip logic
	return "192.168.10.1"
}




