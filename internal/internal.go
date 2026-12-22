package internal

import(
	mnet "github.com/Ornelio-Chauque/nectl/internal/network"
)

 func CreateNetwork(){
	println("Hello world")
	mNetwork := mnet.New("lab1", "192.168.10.0/24");
	mNetwork.setup()
	listNetwork()
 }