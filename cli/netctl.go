package cli

import (
	"fmt"
	"os"
	"github.com/Ornelio-Chauque/nectl/internal"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "nectl",
	Short: "Simple cli to create process isolation with linux namespace",
}


func Execute(){
	if err := rootCmd.Execute(); err != nil {
	  fmt.Println(err)
	  os.Exit(1)
	}
}

func init (){
	rootCmd.AddCommand(createNetwork)
	rootCmd.AddCommand(deleteNetwork)
}


var createNetwork = &cobra.Command{
	Use:   "create-network",
	Short: "Create an new network",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		netName := args[0];
		netCIDRSubnet := args[1]
		err:= internal.CreateNetwork(netName, netCIDRSubnet);
		if err != nil{
			fmt.Println(err);
		}
	},
}

var deleteNetwork = &cobra.Command{
	Use:   "delete-network",
	Short: "Delete an network",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		netName := args[0];
		err := internal.DeleteNetwork(netName); 
		if err!= nil{
			fmt.Println(err)
		}
	},
}