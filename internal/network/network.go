package network

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"

	"github.com/vishvananda/netlink"
)

//This constructor create an new Network object with the specified name and subnetCIDR
func New(name string, subnet string) (Network, error) {

	// To be improved
	if name == "" || subnet == "" {
		return Network{}, ErrorFactory(INVALID_NETWORK_PARAMETER_ERROR)
	}

	i := strings.Index(subnet, "/")
	if i < 0 {
		return Network{}, ErrorFactory(INVALID_NETWORK_CIDR)
	}

	
	msubnet, err := netip.ParsePrefix(subnet);
	if err != nil{
		fmt.Println(err)
		return Network{}, err
	}
	
	mnet := Network{
		Name:       name,
		SubnetCIDR: msubnet,
	}

	br:= Bridge{Name: mnet.Name, 
		Ip: mnet.firstIP(), 
		Prefix: "/"+strconv.Itoa(mnet.SubnetCIDR.Bits())}

	mnet.Bridge = br
	
	return mnet, nil;
}

func NewFromName(netName string) (Network, error){
	if netName == "" {
		return  Network{},ErrorFactory(INVALID_NETWORK_PARAMETER_ERROR);
	}
	return Network{Name: netName}, nil;
}

func (n *Network) Create() (error) {
	err := n.createBridge()
	if err != nil {
		return err
	}
	
	return nil
}

// This create a new bridge with the specified CIDR and then set the bridge up. 
func (n *Network) createBridge() (error) {
	br:=  n.Bridge;
	//fmt.Printf("bridge ip with prefix %s%s \n", br.Ip.String(), br.Prefix)
	
	mbridge := &netlink.Bridge{
		LinkAttrs: netlink.LinkAttrs{
			Name: n.Name,
		},
	}

	err:= netlink.LinkAdd(mbridge);
	if err != nil{

		return  err
	}
  
	bridgeCIDR := fmt.Sprintf("%s%s",br.Ip.String(), br.Prefix); 
	ip,ipNet, err := net.ParseCIDR(bridgeCIDR)

	if err != nil{
		return err;
	}
	ipNet.IP = ip
	addr:=&netlink.Addr{
		IPNet: ipNet,
	}

	err = netlink.LinkSetUp(mbridge)

	if err != nil{
		return err
	}

	err = netlink.AddrAdd(mbridge, addr)
	if err != nil{
		return err
	}
	return nil
}

func (n *Network) firstIP() netip.Addr {
	return n.SubnetCIDR.Addr().Next();
	
}

// Here we locate the networkd bridge device link, set it down and remove from the host device list
func (n *Network) Delete() error {

	bridge, err := netlink.LinkByName(n.Name);
	
	if err !=nil{
		return err;
	}

	if bridge.Type() != "bridge"{
		return ErrorFactory(NOT_A_BRIDGE)
	}

	err = netlink.LinkSetDown(bridge)
	if err != nil {
		return  err;
	}

	err = netlink.LinkDel(bridge)
	if err != nil{
		return err
	}

	return  nil
}
