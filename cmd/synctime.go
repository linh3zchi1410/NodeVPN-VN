package cmd

import (
	"fmt"
	"time"

	"github.com/InazumaV/V2bX/common/systime"
	"github.com/beevik/ntp"
	"github.com/spf13/cobra"
)

var ntpServer string

var defaultNTPServers = []string{
	"time.apple.com",
	"time.cloudflare.com",
	"time.google.com",
	"vn.pool.ntp.org",
	"pool.ntp.org",
}

var commandSyncTime = &cobra.Command{
	Use:   "synctime",
	Short: "Đồng bộ thời gian hệ thống từ máy chủ NTP",
	Args:  cobra.NoArgs,
	Run:   synctimeHandle,
}

func init() {
	commandSyncTime.Flags().StringVar(&ntpServer, "server", "", "Địa chỉ máy chủ NTP (để trống sẽ tự động thử các máy chủ mặc định)")
	command.AddCommand(commandSyncTime)
}

func synctimeHandle(_ *cobra.Command, _ []string) {
	servers := defaultNTPServers
	if ntpServer != "" {
		servers = []string{ntpServer}
	}

	var t time.Time
	var usedServer string
	var lastErr error
	for _, s := range servers {
		fmt.Println(Info("Đang lấy thời gian từ máy chủ NTP: ", s))
		t, lastErr = ntp.Time(s)
		if lastErr == nil {
			usedServer = s
			break
		}
		fmt.Println(Warn("Không thể kết nối tới ", s, ": ", lastErr))
	}

	if usedServer == "" {
		fmt.Println(Err("Lỗi lấy thời gian từ tất cả máy chủ NTP: ", lastErr))
		fmt.Println(Err("Đồng bộ thời gian thất bại"))
		return
	}

	before := time.Now()
	err := systime.SetSystemTime(t)
	if err != nil {
		fmt.Println(Err("Lỗi cập nhật thời gian hệ thống (hãy chạy với quyền root/Admin): ", err))
		fmt.Println(Err("Đồng bộ thời gian thất bại"))
		return
	}
	fmt.Println(Ok("Đồng bộ thời gian thành công từ ", usedServer))
	fmt.Printf("  Thời gian trước : %s\n", before.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("  Thời gian mới   : %s\n", t.Local().Format("2006-01-02 15:04:05 MST"))
}
