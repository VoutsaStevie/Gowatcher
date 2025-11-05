package cmd

import (
	"github.com/spf13/cobra"
	"fmt"
	"os"
)

var rootCmd = &cobra.Command{
	Use: "gowatcher",
	Short: "outils pour verifier l'accebilité des URLs",
	Long: "gowatcher est un outil en ligne de commande pour vérifier l'accessibilité des URLs fournies.",
}

func Execute(){
	if err:= rootCmd.Execute(); err!=nil {
		fmt.Fprintf(os.Stderr, "%v\n",err)
		os.Exit(1)
	}
}