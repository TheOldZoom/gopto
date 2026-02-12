/*
Copyright © 2026 Zoom theoldzoom@proton.me

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"fmt"
	"strings"

	"gopto/config"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Edit the config file",

	Run: func(cmd *cobra.Command, args []string) {
		cfgPath := config.GetConfigPath()

		if len(args) == 0 {
			cfg, err := config.ReadConfig(cfgPath)
			if err != nil {
				fmt.Printf("failed to read config: %v\n", err)
				return
			}
			out, err := yaml.Marshal(cfg)
			if err != nil {
				fmt.Printf("failed to format config: %v\n", err)
				return
			}
			fmt.Print(string(out))
			return
		}

		if len(args) == 1 {
			key := args[0]
			if !config.CheckKeyInConfig(cfgPath, key) {
				fmt.Printf("key %q not found in config\n", key)
				return
			}
			val := config.GetConfigValue(cfgPath, key)
			out, err := yaml.Marshal(val)
			if err != nil {
				fmt.Printf("%s: %v\n", key, val)
				return
			}
			fmt.Print(strings.TrimSuffix(string(out), "\n") + "\n")
			return
		}

		key := args[0]
		value := args[1]
		if !config.CheckKeyInConfig(cfgPath, key) {
			fmt.Printf("key %q not found in config\n", key)
			return
		}
		if err := config.EditValueInConfig(cfgPath, key, value); err != nil {
			fmt.Printf("failed to update config: %v\n", err)
			return
		}
		fmt.Printf("updated %s\n", key)
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// configCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// configCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
