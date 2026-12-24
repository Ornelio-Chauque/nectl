package network

import (
	"fmt"
	"strconv"
	"net"
	"net/netip"
	"github.com/vishvananda/netlink"
)

func New(name string, subnet string) (Network, error) {

	// To be improved
	if name == "" || subnet == "" {
		return Network{}, ErrorFactory(INVALID_NETWORK_PARAMETER_ERROR)
	}

	
	msubnet, err := netip.ParsePrefix(subnet);
	if err != nil{
		fmt.Println(err)
		return Network{}, err
	}
	
	return Network{
		Name:       name,
		SubnetCIDR: msubnet,
	}, nil;

}

func NewFromName(netName string) (Network, error){
	if netName == "" {
		return  Network{},ErrorFactory(INVALID_NETWORK_PARAMETER_ERROR);
	}
	return Network{Name: netName}, nil;
}

func (n *Network) Create() (Network, error) {
	mBridge, err := n.createBridge()
	if err != nil {
		return Network{}, err
	}
	n.Bridge = mBridge
	return *n, nil
}

// This create a new bridge with the specified CIDR and then set the bridge up. 
func (n *Network) createBridge() (Bridge, error) {
	br:=  Bridge{Name: n.Name, 
		Ip: n.firstIP(), 
		Prefix: "/"+strconv.Itoa(n.SubnetCIDR.Bits())}
	//fmt.Printf("bridge ip with prefix %s%s \n", br.Ip.String(), br.Prefix)
	
	mbridge := &netlink.Bridge{
		LinkAttrs: netlink.LinkAttrs{
			Name: n.Name,
		},
	}

	err:= netlink.LinkAdd(mbridge);
	if err != nil{

		return Bridge{}, err
	}
  
	bridgeCIDR := fmt.Sprintf("%s%s",br.Ip.String(), br.Prefix); 
	ip,ipNet, err := net.ParseCIDR(bridgeCIDR)

	if err != nil{
		return  Bridge{}, err;
	}
	ipNet.IP = ip
	addr:=&netlink.Addr{
		IPNet: ipNet,
	}

	err = netlink.LinkSetUp(mbridge)

	if err != nil{
		return Bridge{}, err
	}

	err = netlink.AddrAdd(mbridge, addr)
	if err != nil{
		return Bridge{}, err
	}
	return br, nil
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
