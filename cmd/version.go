package cmd

import (
	"fmt"
	"sort"
	"strings"

	vCore "github.com/InazumaV/V2bX/core"
	"github.com/spf13/cobra"
)

var (
	version  = "TempVersion" // được gán qua ldflags khi biên dịch
	codename = "V2bX"
	intro    = "Máy chủ nút V2Board đa nhân (Bản Việt hoá)"
)

var versionCommand = cobra.Command{
	Use:   "version",
	Short: "Hiển thị thông tin phiên bản và các nhân được hỗ trợ",
	Run: func(_ *cobra.Command, _ []string) {
		showVersion()
	},
}

func init() {
	command.AddCommand(&versionCommand)
}

func showVersion() {
	fmt.Println(`
  _/      _/    _/_/    _/        _/      _/   
 _/      _/  _/    _/  _/_/_/      _/  _/      
_/      _/      _/    _/    _/      _/         
 _/  _/      _/      _/    _/    _/  _/        
  _/      _/_/_/_/  _/_/_/    _/      _/        
                                                `)
	fmt.Printf("%s %s (%s)\n", codename, version, intro)
	cores := vCore.RegisteredCore()
	if len(cores) > 0 {
		sort.Strings(cores)
		fmt.Printf("Các nhân (Core) hỗ trợ: %s\n", strings.Join(cores, ", "))
	}
}
