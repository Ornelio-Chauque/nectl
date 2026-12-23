package main
import internal "github.com/Ornelio-Chauque/nectl/internal"

func main(){
	for i:=0; i<5; i++ {
	internal.CreateNetwork();
	}
	internal.ListNeworks(); 
}