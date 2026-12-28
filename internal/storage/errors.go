package storage

const (
	NETCTL_DIR_NOT_EXISTS = iota
	NETWORK_NOT_FOUND
	UNKNOWN_ERROR

)


func ErrorFactory(merror int) error{
	switch(merror){
	case NETCTL_DIR_NOT_EXISTS: 
		return NetctlDirNotExists{};
	case NETWORK_NOT_FOUND:
		return NetworkNotFound{}

	default:
		return UnknownError{};

	}
}



type NetworkNotFound struct{	
}

func (n NetworkNotFound) Error() string{
	return "Network not found"
}

type NetctlDirNotExists struct{	
}

func (n NetctlDirNotExists) Error() string{
	return "Netctl network config folder not exist"
}

type UnknownError struct{	
}
func (i UnknownError) Error() string{
	return "Unknown error"
}

