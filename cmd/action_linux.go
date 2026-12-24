package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/InazumaV/V2bX/common/exec"
	"github.com/InazumaV/V2bX/conf"
	"github.com/spf13/cobra"
)

var (
	logLines    int
	logNoFollow bool
)

var (
	startCommand = cobra.Command{
		Use:   "start",
		Short: "Khởi động dịch vụ V2bX",
		Run:   startHandle,
	}
	stopCommand = cobra.Command{
		Use:   "stop",
		Short: "Dừng dịch vụ V2bX",
		Run:   stopHandle,
	}
	restartCommand = cobra.Command{
		Use:   "restart",
		Short: "Khởi động lại dịch vụ V2bX",
		Run:   restartHandle,
	}
	statusCommand = cobra.Command{
		Use:   "status",
		Short: "Xem trạng thái dịch vụ và thông số hệ thống của V2bX",
		Run:   statusHandle,
	}
	enableCommand = cobra.Command{
		Use:   "enable",
		Short: "Bật tự khởi động V2bX cùng hệ thống",
		Run:   enableHandle,
	}
	disableCommand = cobra.Command{
		Use:   "disable",
		Short: "Tắt tự khởi động V2bX cùng hệ thống",
		Run:   disableHandle,
	}
	logCommand = cobra.Command{
		Use:   "log",
		Short: "Xem nhật ký hoạt động (log) của V2bX",
		Run:   logHandle,
	}
)

func init() {
	logCommand.Flags().IntVarP(&logLines, "lines", "n", 50, "Số dòng nhật ký gần nhất cần hiển thị")
	logCommand.Flags().BoolVar(&logNoFollow, "no-follow", false, "Chỉ in nhật ký hiện tại và thoát (không theo dõi trực tiếp)")
	command.AddCommand(&startCommand)
	command.AddCommand(&stopCommand)
	command.AddCommand(&restartCommand)
	command.AddCommand(&statusCommand)
	command.AddCommand(&enableCommand)
	command.AddCommand(&disableCommand)
	command.AddCommand(&logCommand)
}

func logHandle(_ *cobra.Command, _ []string) {
	args := []string{"-u", "V2bX.service", "-e", "--no-pager", "-n", strconv.Itoa(logLines)}
	if !logNoFollow {
		args = append(args, "-f")
	}
	exec.RunCommandStd("journalctl", args...)
}

func startHandle(_ *cobra.Command, _ []string) {
	r, err := checkRunning()
	if err != nil {
		fmt.Println(Err("Lỗi kiểm tra trạng thái: ", err))
		fmt.Println(Err("Khởi động V2bX thất bại"))
		return
	}
	if r {
		fmt.Println(Ok("V2bX đang chạy rồi, không cần khởi động lại. Nếu muốn khởi động lại hãy dùng lệnh: V2bX restart"))
		return
	}
	_, err = exec.RunCommandByShell("systemctl start V2bX.service")
	if err != nil {
		fmt.Println(Err("Lỗi thực thi lệnh khởi động: ", err))
		fmt.Println(Err("Khởi động V2bX thất bại"))
		return
	}
	time.Sleep(time.Second * 3)
	r, err = checkRunning()
	if err != nil {
		fmt.Println(Err("Lỗi kiểm tra trạng thái: ", err))
		fmt.Println(Err("Khởi động V2bX thất bại"))
		return
	}
	if !r {
		fmt.Println(Err("V2bX có thể đã khởi động thất bại, vui lòng dùng lệnh 'V2bX log' để kiểm tra chi tiết"))
		return
	}
	fmt.Println(Ok("Khởi động V2bX thành công! Dùng lệnh 'V2bX log' để xem nhật ký hoạt động"))
}

func stopHandle(_ *cobra.Command, _ []string) {
	_, err := exec.RunCommandByShell("systemctl stop V2bX.service")
	if err != nil {
		fmt.Println(Err("Lỗi thực thi lệnh dừng: ", err))
		fmt.Println(Err("Dừng V2bX thất bại"))
		return
	}
	time.Sleep(2 * time.Second)
	r, err := checkRunning()
	if err != nil {
		fmt.Println(Err("Lỗi kiểm tra trạng thái: ", err))
		fmt.Println(Err("Dừng V2bX thất bại"))
		return
	}
	if r {
		fmt.Println(Err("Dừng V2bX thất bại, có thể quá trình dừng mất hơn 2 giây, vui lòng kiểm tra lại bằng 'V2bX status' hoặc 'V2bX log'"))
		return
	}
	fmt.Println(Ok("Đã dừng V2bX thành công"))
}

func restartHandle(_ *cobra.Command, _ []string) {
	_, err := exec.RunCommandByShell("systemctl restart V2bX.service")
	if err != nil {
		fmt.Println(Err("Lỗi thực thi lệnh khởi động lại: ", err))
		fmt.Println(Err("Khởi động lại V2bX thất bại"))
		return
	}
	time.Sleep(2 * time.Second)
	r, err := checkRunning()
	if err != nil {
		fmt.Println(Err("Lỗi kiểm tra trạng thái: ", err))
		fmt.Println(Err("Khởi động lại V2bX thất bại"))
		return
	}
	if !r {
		fmt.Println(Err("V2bX có thể đã khởi động lại thất bại, vui lòng dùng lệnh 'V2bX log' để xem nhật ký"))
		return
	}
	fmt.Println(Ok("Khởi động lại V2bX thành công"))
}

func statusHandle(_ *cobra.Command, _ []string) {
	fmt.Println(Info("========== TRẠNG THÁI DỊCH VỤ V2bX =========="))
	running, err := checkRunning()
	if err != nil {
		fmt.Println("Trạng thái hoạt động : " + Err("Không thể kiểm tra (", err, ")"))
	} else if running {
		fmt.Println("Trạng thái hoạt động : " + Ok("Đang chạy (Active)"))
	} else {
		fmt.Println("Trạng thái hoạt động : " + Err("Đã dừng (Inactive)"))
	}

	enabledOut, _ := exec.RunCommandByShell("systemctl is-enabled V2bX.service")
	enabledState := strings.TrimSpace(enabledOut)
	if enabledState == "enabled" {
		fmt.Println("Tự khởi động cùng VPS: " + Ok("Đã bật (Enabled)"))
	} else if enabledState == "disabled" {
		fmt.Println("Tự khởi động cùng VPS: " + Warn("Đã tắt (Disabled)"))
	} else {
		fmt.Println("Tự khởi động cùng VPS: " + Warn("Chưa xác định (", enabledState, ")"))
	}

	if running {
		pidOut, _ := exec.RunCommandByShell("systemctl show -p MainPID --value V2bX.service")
		memOut, _ := exec.RunCommandByShell("systemctl show -p MemoryCurrent --value V2bX.service")
		sinceOut, _ := exec.RunCommandByShell("systemctl show -p ActiveEnterTimestamp --value V2bX.service")
		pid := strings.TrimSpace(pidOut)
		if pid != "" && pid != "0" {
			fmt.Printf("Tiến trình (PID)     : %s\n", pid)
		}
		if memBytes, convErr := strconv.ParseInt(strings.TrimSpace(memOut), 10, 64); convErr == nil && memBytes > 0 {
			fmt.Printf("Bộ nhớ đang dùng     : %.2f MB\n", float64(memBytes)/(1024*1024))
		}
		if since := strings.TrimSpace(sinceOut); since != "" {
			fmt.Printf("Chạy từ lúc          : %s\n", since)
		}
	}

	c := conf.New()
	if loadErr := c.LoadFromPath("/etc/V2bX/config.json"); loadErr == nil {
		fmt.Printf("Tệp cấu hình mặc định: %s (%d nhân, %d nút)\n",
			Ok("/etc/V2bX/config.json"), len(c.CoresConfig), len(c.NodeConfig))
	} else {
		fmt.Printf("Tệp cấu hình mặc định: %s\n", Warn("Chưa đọc được /etc/V2bX/config.json"))
	}
	fmt.Printf("Phiên bản V2bX       : %s\n", version)
	fmt.Println(Info("============================================="))
}

func enableHandle(_ *cobra.Command, _ []string) {
	_, err := exec.RunCommandByShell("systemctl enable V2bX.service")
	if err != nil {
		fmt.Println(Err("Bật tự khởi động V2bX thất bại: ", err))
		return
	}
	fmt.Println(Ok("Đã bật tự khởi động V2bX cùng hệ thống"))
}

func disableHandle(_ *cobra.Command, _ []string) {
	_, err := exec.RunCommandByShell("systemctl disable V2bX.service")
	if err != nil {
		fmt.Println(Err("Tắt tự khởi động V2bX thất bại: ", err))
		return
	}
	fmt.Println(Ok("Đã tắt tự khởi động V2bX cùng hệ thống"))
}
