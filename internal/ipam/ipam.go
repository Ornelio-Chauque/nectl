package ipam

import (
	"encoding/gob"
	"fmt"
	"math"
	"os"

	"github.com/Ornelio-Chauque/nectl/internal/network"
)

const(
	IPAM_DIR string = "/var/lib/netctl/ipam";
	DEFAULT_IPAM_FILE = "netctl.db"
)

//For IP addresss] management we will use Bitmap data structure

const(
	IPV4_BIT_ADDRESSES int = 32 // This store the total number of IPV4 bit address
	
)

func NewBitmap(netSubnet network.Network) Bitmap{
	return Bitmap{
		ipMap: make([]byte, calculateBitmapSize(netSubnet.SubnetCIDR.Bits())),
	}
}

//It receives the network subnet and calculates the bitmap size of the specified network
func calculateBitmapSize(subnetPrefix int) int{
	ipAddressableBits := (IPV4_BIT_ADDRESSES - subnetPrefix); 
	totalIPNumber := math.Pow(2,float64(ipAddressableBits));
	byteNeeded := totalIPNumber/8;

	return int(byteNeeded)
}


func (b *Bitmap) Create(netSubnet string)error{
	fmt.Println("Enter IPAM creation")
	f, err := os.OpenFile(IPAM_DIR+"/"+fmt.Sprintf("%s.db",netSubnet), os.O_CREATE|os.O_EXCL| os.O_RDWR, 0600);
	if err != nil{
		fmt.Println("IPAM open file errr")
		return err
	}
	defer f.Close();

	ipBitMap := b.defaultAllocation(); 

	err = gob.NewEncoder(f).Encode(&ipBitMap)
	fmt.Println("gob decoder create")
	if err!= nil{
		fmt.Println("Error on gob decoder"+err.Error())
		return err
	}

	return nil
}



func (b *Bitmap) GetIPMap(networkName string) ([]byte, error){
	mIpBitmap, err := deSerializeIpBitMap(networkName);
	if err != nil{
		return mIpBitmap, err
	}
	b.ipMap = mIpBitmap
	return b.ipMap, nil; 
}

func (b *Bitmap) ReserveIP() error{

	return nil
}

func (b *Bitmap) AllocateIP() error{
	return nil; 
}

func (b * Bitmap) ReleaseIP() error{
	return nil
}

//This function allocated the three reserved ip which are network (*.0), gateway(*.1) and broadcast(*.255)
func (b *Bitmap) defaultAllocation() []byte{
	
	mIpMap := b.ipMap;

	//set network bit
	arrIndex:=0/8; // return 0 so 
	bitIndex:=0%8; //
	mask := mIpMap[arrIndex]
	mask = (1<<bitIndex)
	mIpMap[arrIndex] |=mask // set the bit with bitwise or (|)

	//set gateway bit
	arrIndex = 1/8
	bitIndex = 1%8
	mask = mIpMap[arrIndex]
	mask = (1<<bitIndex)
	mIpMap[arrIndex] |=mask

	//Set broadcast gateway
	bitmapLastElement := (len(mIpMap)*8)-1
	arrIndex = bitmapLastElement/8
	bitIndex = bitmapLastElement%8 
	mask = mIpMap[arrIndex]
	mask = (1<<bitIndex)
	mIpMap[arrIndex] |=mask

	return b.ipMap
}

func serializeIpBitMap(netSubnet string, ipBitMap []int) error{
	f, err := os.OpenFile(IPAM_DIR+"/"+fmt.Sprintf("%s.db",netSubnet), os.O_RDWR, 0600);
	defer f.Close()
	if err != nil{
		return  err
	}
	err = gob.NewEncoder(f).Encode(&ipBitMap)

	if err != nil{
		return err
	}
	return nil
}

func deSerializeIpBitMap(netSubnet string) ([]byte, error){
	f, err := os.OpenFile(IPAM_DIR+"/"+fmt.Sprintf("%s.db",netSubnet), os.O_RDONLY, 0600);
	defer f.Close()
	ipBitMap := []byte{}
	if err!= nil{
		return ipBitMap, err
	}
	err = gob.NewDecoder(f).Decode(&ipBitMap)
	if err!= nil{
		return ipBitMap, err
	}

	return  ipBitMap, nil
}


