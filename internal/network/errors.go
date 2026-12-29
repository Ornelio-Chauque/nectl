package network

const (
	INVALID_NETWORK_PARAMETER_ERROR = iota
	ERROR_WHILE_CREATING_BRIDGE
	NOT_A_BRIDGE
	UNKNOWN_ERROR
	INVALID_NETWORK_CIDR
)


func ErrorFactory(merror int) error{
	switch(merror){
	case INVALID_NETWORK_PARAMETER_ERROR: 
		return InvalidNetworkParams{};

	case ERROR_WHILE_CREATING_BRIDGE:
		return BridgeCreationError{};
	case NOT_A_BRIDGE:
		return NotABridge{};
	case INVALID_NETWORK_CIDR:
		return InvalidNetworkCIDR{}
	default:
		return UnknownError{};

	}
}


type UnknownError struct{	
}

func (i UnknownError) Error() string{
	return "Unknown error"
}

type InvalidNetworkParams struct{	
}

func (i InvalidNetworkParams) Error() string{
	return "Invalidate Network Params"
}

type BridgeCreationError struct{	
}

func (i BridgeCreationError) Error() string{
	return "Error while craeting Bridge interface"
}

type NotABridge struct{	
}
func (i NotABridge) Error() string{
	return "The specified network is not a bridge"
}

type InvalidNetworkCIDR struct{	
}
func (i InvalidNetworkCIDR) Error() string{
	return "The specified network CIDR is invalid it must have ip and prefix (ex:172.20.10.0/16)"
}





