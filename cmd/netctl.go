package main
import internal "github.com/Ornelio-Chauque/nectl/internal"
import netctl "github.com/Ornelio-Chauque/nectl/cli"

func main(){
	internal.DeleteNetwork("dema-br");
	netctl.Execute(); 
}