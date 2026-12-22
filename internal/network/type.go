 package network

 type Network struct{
	Name string // this will be the name of ns and the bridge for that ns
	SubnetCIDR string // the first ip od the subnet CDIR will the be ip of the bridge
	Bridge Bridge
 }

 type Bridge struct{
	Ip string
	Name string
 }


 type VethPair struct{
	vethHost Veth
	vethNsIp Veth
 }

 type Veth struct{
	name string
	ip string
 }


