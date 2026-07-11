
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "api-gateway",
	Short: "API Gateway CLI - Test and manage microservice APIs",
	Long:  `A command-line interface for discovering, exploring, and testing microservice APIs.`,
}

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication commands",
}

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to the system",
	Run:   handleLogin,
}

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "API commands",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available APIs",
	Run:   handleList,
}

var callCmd = &cobra.Command{
	Use:   "call",
	Short: "Call an API",
	Run:   handleCall,
}

var interactiveCmd = &cobra.Command{
	Use:   "interactive",
	Short: "Start interactive mode",
	Run:   handleInteractive,
}

func handleLogin(cmd *cobra.Command, args []string) {
	username, _ := cmd.Flags().GetString("username")
	password, _ := cmd.Flags().GetString("password")

	fmt.Printf("Logging in as %s...\n", username)
	_ = password // Login transport is not implemented yet.
	// TODO: Implement login logic
}

func handleList(cmd *cobra.Command, args []string) {
	fmt.Println("Available APIs:")
	fmt.Println("  - user-management: User, Role, Security management")
	fmt.Println("  - logger-manager: Logging and log configuration")
	// TODO: Fetch from gateway
}

func handleCall(cmd *cobra.Command, args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: api-gateway api call <service> <method> <path>")
		return
	}
	fmt.Printf("Calling %s %s %s\n", args[1], args[0], args[2])
	// TODO: Implement API call
}

func handleInteractive(cmd *cobra.Command, args []string) {
	fmt.Println("Starting interactive mode...")
	fmt.Println("Type 'help' for available commands")
	fmt.Println("Type 'exit' to quit")
	// TODO: Implement interactive mode
}

func init() {
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(apiCmd)
	rootCmd.AddCommand(interactiveCmd)

	authCmd.AddCommand(loginCmd)
	loginCmd.Flags().StringP("username", "u", "", "Username")
	loginCmd.Flags().StringP("password", "p", "", "Password")

	apiCmd.AddCommand(listCmd)
	apiCmd.AddCommand(callCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
