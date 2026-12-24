package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/InazumaV/V2bX/common/exec"
	"github.com/spf13/cobra"
)

const defaultInstallScriptURL = "https://raw.githubusercontent.com/linh3zchi1410/NodeVPN-VN/main/scripts/install.sh"

var (
	targetVersion    string
	installScriptURL string
)

var (
	updateCommand = cobra.Command{
		Use:   "update",
		Short: "Cập nhật phiên bản V2bX",
		Run:   updateHandle,
		Args:  cobra.NoArgs,
	}
	uninstallCommand = cobra.Command{
		Use:   "uninstall",
		Short: "Gỡ cài đặt hoàn toàn V2bX khỏi hệ thống",
		Run:   uninstallHandle,
	}
)

func init() {
	updateCommand.PersistentFlags().StringVar(&targetVersion, "version", "", "Phiên bản muốn cập nhật (để trống để lấy bản mới nhất)")
	updateCommand.PersistentFlags().StringVar(&installScriptURL, "url", "", "Đường dẫn tùy chỉnh tới script cài đặt install.sh")
	command.AddCommand(&updateCommand)
	command.AddCommand(&uninstallCommand)
}

func updateHandle(_ *cobra.Command, _ []string) {
	scriptURL := installScriptURL
	if scriptURL == "" {
		scriptURL = os.Getenv("V2BX_INSTALL_SCRIPT")
	}
	if scriptURL == "" {
		scriptURL = defaultInstallScriptURL
	}
	fmt.Println(Info("Đang tải script cập nhật từ: ", scriptURL))
	cmdStr := fmt.Sprintf("bash <(curl -Ls %q) %q", scriptURL, targetVersion)
	exec.RunCommandStd("bash", "-c", cmdStr)
}

func uninstallHandle(_ *cobra.Command, _ []string) {
	var yes string
	fmt.Print(Warn("Bạn có chắc chắn muốn gỡ cài đặt V2bX không? Mọi tệp cấu hình trong /etc/V2bX/ sẽ bị xóa! (y/N): "))
	fmt.Scanln(&yes)
	if strings.ToLower(strings.TrimSpace(yes)) != "y" {
		fmt.Println(Info("Đã hủy gỡ cài đặt"))
		return
	}
	_, err := exec.RunCommandByShell("systemctl stop V2bX.service && systemctl disable V2bX.service")
	if err != nil {
		fmt.Println(Err("Lỗi dừng dịch vụ: ", err))
		fmt.Println(Err("Gỡ cài đặt thất bại"))
		return
	}
	_ = os.RemoveAll("/etc/systemd/system/V2bX.service")
	_ = os.RemoveAll("/etc/V2bX/")
	_ = os.RemoveAll("/usr/local/V2bX/")
	_ = os.RemoveAll("/bin/V2bX")
	_ = os.RemoveAll("/usr/bin/V2bX")
	_ = os.RemoveAll("/usr/bin/v2bx")
	_, err = exec.RunCommandByShell("systemctl daemon-reload && systemctl reset-failed")
	if err != nil {
		fmt.Println(Err("Lỗi nạp lại systemd: ", err))
		fmt.Println(Err("Gỡ cài đặt thất bại"))
		return
	}
	fmt.Println(Ok("Đã gỡ cài đặt V2bX thành công"))
}
