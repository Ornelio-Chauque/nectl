 package internal

 type network struct{
	name string // this will be the name of ns and the bridge for that ns
	subnetCDIR string // the first ip od the subnet CDIR will the be ip of the bridge
	bridge Bridge
	routes []routes
 }

 type Bridge struct{
	ip string
	name string
 }

 type routes struct{
	source string
	destination string
	isDefault bool
 }
 

 type VethPair struct{
	vethHost Veth
	vethNsIp Veth
 }

 type Veth struct{
	name string
	ip string
 }


type Inetwork interface{
	 setup() network;
}