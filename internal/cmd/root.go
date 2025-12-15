/*
Copyright © 2025 Jesse Galley (github.com/jessegalley)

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
	"os"

	"github.com/jessegalley/myip"
	"github.com/spf13/cobra"
)

var (
	flagVerbose   int
	flagNoNewline bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "./myip",
	Short: "Get my WAN IP.",
	Long: `Reliably gets the WAN IP of this machine. Tries several well known IP echoing services. 
  e.g. Cloudflare CDN Trace, icanhazip, ipecho, etc...`,
	Args: cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		GetAndPrintIP()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().CountVarP(&flagVerbose, "verbose", "v", "Be v[vv]erbose.")
	rootCmd.Flags().BoolVarP(&flagNoNewline, "no-newline", "n", false, "Do not print trailing newline.")
}

func GetAndPrintIP() {
	var trailing string
	if !flagNoNewline {
		trailing = "\n"
	} else {
		trailing = ""
	}

	if flagVerbose > 0 {
		fmt.Println("verbose!!")
	}

	MyIP := myip.NewMyIP()
	ip, err := MyIP.Get()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(2)
	}

	fmt.Printf("%s%s", ip.String(), trailing)
}
