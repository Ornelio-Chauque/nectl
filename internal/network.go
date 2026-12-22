package internal

import (
	"fmt"
	"log/slog"
)

// Temporary inmemory database
// Further persistency implementation wil be needed
var networkDB  = make([]network, 1); 

func new(name string, subnet string) network {

	// To be improved
	if name == "" || subnet == "" {
		slog.Error("name and subnet are required")
	}

	return network{
		name:       name,
		subnetCDIR: subnet,
	}

}

// only covered only happy path
func addNetToDB(n network){
	networkDB = append(networkDB, n);
	slog.Info("new network with name %s and subnet %s added", n.name, n.subnetCDIR);
}

func deleteNetFromDB(netName string) bool{
	newNetDB := make([]network, 0)
	for _,  net :=  range networkDB {
		if net.name == netName{
			continue
		}
		newNetDB = append(newNetDB,net)
	}
	networkDB = newNetDB; 
	return true
}

func listNetwork(){
	for i, net := range networkDB {
		fmt.Printf("%d, %s, %s \n", i, net.name, net.subnetCDIR);
	}
}



func (n *network) setup() network {
	mBridge := n.createBridge();
	n.bridge =mBridge
	networkDB = append(networkDB, *n)
	return *n;
}

func (n *network) createBridge() Bridge{
	// implement the logic of bridge criation

	return  Bridge{
		name: n.name,
		ip: n.firstIP(),
	}
}

func (n *network)firstIP() string{
	//implement the first ip logic
	return "192.168.10.1"
}




