package network

const (
	INVALID_NETWORK_PARAMETER_ERROR = iota
)


func ErrorFactory(merror int) error{
	switch(merror){
	case INVALID_NETWORK_PARAMETER_ERROR: 
		return InvalidNetworkParams{};

	default:
		return nil;

	}
}

type InvalidNetworkParams struct{	
}

func (i InvalidNetworkParams) Error() string{
	return "Invalidate Network Params"
}

