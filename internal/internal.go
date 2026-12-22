 package internal

 func CreateNetwork(){
	println("Hello world")
	mNetwork := new("lab1", "192.168.10.0/24");
	mNetwork.setup()
	listNetwork()
 }