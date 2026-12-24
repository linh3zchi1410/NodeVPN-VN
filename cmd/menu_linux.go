package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

var menuCommand = cobra.Command{
	Use:   "menu",
	Short: "Mở bảng điều khiển (menu) quản lý V2bX tương tác bằng tiếng Việt",
	Run: func(_ *cobra.Command, _ []string) {
		runInteractiveMenu()
	},
	Args: cobra.NoArgs,
}

func init() {
	command.AddCommand(&menuCommand)
}

func runInteractiveMenu() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("")
		fmt.Println(Info("================================================"))
		fmt.Println(Info("        BẢNG ĐIỀU KHIỂN QUẢN LÝ V2bX (VN)       "))
		fmt.Println(Info("================================================"))

		running, err := checkRunning()
		if err != nil {
			fmt.Println("  Trạng thái dịch vụ: " + Warn("Không xác định"))
		} else if running {
			fmt.Println("  Trạng thái dịch vụ: " + Ok("Đang chạy"))
		} else {
			fmt.Println("  Trạng thái dịch vụ: " + Err("Đã dừng"))
		}

		fmt.Println("------------------------------------------------")
		fmt.Println("  1. Khởi động V2bX")
		fmt.Println("  2. Dừng V2bX")
		fmt.Println("  3. Khởi động lại V2bX")
		fmt.Println("  4. Xem trạng thái chi tiết")
		fmt.Println("  5. Xem nhật ký hoạt động (Log trực tiếp)")
		fmt.Println("------------------------------------------------")
		fmt.Println("  6. Kiểm tra cấu hình, SSL & kết nối Panel (check)")
		fmt.Println("  7. Tạo nhanh cặp đôi VMess + Trojan 443 (init --pair)")
		fmt.Println("  8. Tạo cấu hình tùy chỉnh từng nút (init)")
		fmt.Println("  9. Quản lý & nhập chứng chỉ SSL có sẵn (cert)")
		fmt.Println(" 10. Tạo cặp khóa Reality X25519")
		fmt.Println(" 11. Đồng bộ thời gian hệ thống (NTP)")
		fmt.Println("------------------------------------------------")
		fmt.Println(" 12. Bật tự khởi động cùng hệ thống")
		fmt.Println(" 13. Tắt tự khởi động cùng hệ thống")
		fmt.Println(" 14. Xem phiên bản & các nhân hỗ trợ")
		fmt.Println(" 15. Cập nhật V2bX")
		fmt.Println(" 16. Gỡ cài đặt V2bX")
		fmt.Println("------------------------------------------------")
		fmt.Println("  0. Thoát")
		fmt.Println(Info("================================================"))
		fmt.Print("Nhập số tương ứng với tính năng bạn muốn chọn [0-16]: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)
		fmt.Println("")

		switch choice {
		case "0":
			fmt.Println(Ok("Tạm biệt!"))
			return
		case "1":
			startHandle(nil, nil)
		case "2":
			stopHandle(nil, nil)
		case "3":
			restartHandle(nil, nil)
		case "4":
			statusHandle(nil, nil)
		case "5":
			fmt.Println(Info("Nhấn Ctrl + C để thoát khỏi chế độ xem nhật ký và quay lại menu..."))
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT)
			logLines = 50
			logNoFollow = false
			logHandle(nil, nil)
			signal.Stop(sigCh)
		case "6":
			cfgPath := promptString(reader, "Đường dẫn tệp cấu hình", "/etc/V2bX/config.json")
			runConfigCheck(cfgPath, true)
		case "7":
			outPath := promptString(reader, "Đường dẫn lưu tệp cấu hình", "/etc/V2bX/config.json")
			runInitWizard(outPath, true)
		case "8":
			outPath := promptString(reader, "Đường dẫn lưu tệp cấu hình", "/etc/V2bX/config.json")
			runInitWizard(outPath, false)
		case "9":
			runCertMenu(defaultCertDir, "/etc/V2bX/config.json")
		case "10":
			x25519Random = false
			executeX25519()
		case "11":
			ntpServer = ""
			synctimeHandle(nil, nil)
		case "12":
			enableHandle(nil, nil)
		case "13":
			disableHandle(nil, nil)
		case "14":
			showVersion()
		case "15":
			targetVersion = ""
			updateHandle(nil, nil)
		case "16":
			uninstallHandle(nil, nil)
		default:
			fmt.Println(Warn("Lựa chọn không hợp lệ, vui lòng nhập số từ 0 đến 16."))
		}

		fmt.Print("\nNhấn Enter để quay lại bảng điều khiển...")
		_, _ = reader.ReadString('\n')
	}
}
