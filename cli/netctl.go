package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/Ornelio-Chauque/nectl/internal"
	"github.com/Ornelio-Chauque/nectl/internal/storage"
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
	rootCmd.AddCommand(describeNetwork)
	rootCmd.AddCommand(listNetworks)
	rootCmd.AddCommand(initialization)
}


var initialization = &cobra.Command{
	Use:   "init",
	Short: "initialize default configuration",
	Long: "Used once after the installation",
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error{

		err := internal.BootStrapDirs();
		if err != nil{
			return err
		}
		_ , err = os.Stat(storage.NETWORK_DIR+"/"+storage.DEFAULT_NETWORK_FILE);
		
		if err == nil{
			fmt.Println("The system is already initilized")
			return  nil;
		}else if  errors.Is(err, os.ErrNotExist){
			//Default net does not exist create
			err=internal.CreateNetwork(storage.DEFAULT_NETWORK_NAME, storage.DEFAULT_SUBNET_CIDR);
			if err != nil{
				return err
			}
			return  nil; 
		}else {
			return err
		}
	},
}

var createNetwork = &cobra.Command{
	Use:   "create-network <name> <subnet>",
	Short: "Create an new network",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error{
		netName := args[0];
		netCIDRSubnet := args[1]
		err:= internal.CreateNetwork(netName, netCIDRSubnet);
		if err != nil{
			return err
		}
		return nil
	},
}

var deleteNetwork = &cobra.Command{
	Use:   "delete-network <name>",
	Short: "Delete an network",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error{
		netName := args[0];
		err := internal.DeleteNetwork(netName); 
		if err!= nil{
			return err
		}
		return nil;
	},
}

var describeNetwork = &cobra.Command{
	Use:   "describe-network <name>",
	Short: "describe an network",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error{
		netName := args[0];
		err := internal.DescribeNetwork(netName); 
		if err!= nil{
			return err
		}
		return nil;
	},
}

var listNetworks = &cobra.Command{
	Use:   "list-networks",
	Short: "list networks",
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error{
		err := internal.ListNeworks(); 
		if err!= nil{
			return err
		}
		return nil;
	},
}