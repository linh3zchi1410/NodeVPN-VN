package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/InazumaV/V2bX/api/panel"
	"github.com/InazumaV/V2bX/conf"
	vCore "github.com/InazumaV/V2bX/core"
	"github.com/spf13/cobra"
)

var (
	checkConfigPath string
	checkTestPanel  bool
)

var checkCommand = cobra.Command{
	Use:   "check",
	Short: "Kiểm tra tệp cấu hình và thử kết nối tới Panel (V2Board/Xboard)",
	Run: func(_ *cobra.Command, _ []string) {
		runConfigCheck(checkConfigPath, checkTestPanel)
	},
	Args: cobra.NoArgs,
}

func init() {
	checkCommand.Flags().StringVarP(&checkConfigPath, "config", "c", "/etc/V2bX/config.json", "Đường dẫn tệp cấu hình cần kiểm tra")
	checkCommand.Flags().BoolVar(&checkTestPanel, "panel", true, "Kiểm tra kết nối API trực tiếp tới Panel")
	command.AddCommand(&checkCommand)
}

func runConfigCheck(cfgPath string, testPanel bool) {
	fmt.Println(Info("========== KIỂM TRA CẤU HÌNH V2bX =========="))
	fmt.Printf("Tệp cấu hình: %s\n", cfgPath)

	c := conf.New()
	if err := c.LoadFromPath(cfgPath); err != nil {
		fmt.Println(Err("[LỖI] Không thể đọc hoặc phân tích tệp cấu hình: ", err))
		return
	}
	fmt.Println(Ok("[OK] Cú pháp tệp cấu hình hợp lệ"))

	issues := 0

	// 1. Kiểm tra danh sách Core
	registered := make(map[string]bool)
	for _, name := range vCore.RegisteredCore() {
		registered[strings.ToLower(name)] = true
	}

	if len(c.CoresConfig) == 0 {
		fmt.Println(Err("[LỖI] Chưa khai báo nhân (Core) nào trong mục 'Cores'"))
		issues++
	} else {
		fmt.Printf("\n%s (%d nhân):\n", Info("1. Kiểm tra nhân (Cores)"), len(c.CoresConfig))
		for i, coreCfg := range c.CoresConfig {
			coreType := strings.ToLower(coreCfg.Type)
			if coreType == "" {
				fmt.Printf("  - Nhân #%d: %s\n", i+1, Err("Thiếu trường 'Type'"))
				issues++
				continue
			}
			if !registered[coreType] {
				fmt.Printf("  - Nhân #%d (%s): %s\n", i+1, coreCfg.Type, Err("Nhân này không có trong bản biên dịch hiện tại"))
				issues++
			} else {
				label := coreCfg.Type
				if coreCfg.Name != "" {
					label = fmt.Sprintf("%s (tên: %s)", coreCfg.Type, coreCfg.Name)
				}
				fmt.Printf("  - Nhân #%d: %s\n", i+1, Ok(label+" - hợp lệ"))
			}
		}
	}

	// 2. Kiểm tra danh sách Node
	if len(c.NodeConfig) == 0 {
		fmt.Println(Err("\n[LỖI] Chưa khai báo nút (Node) nào trong mục 'Nodes'"))
		issues++
	} else {
		fmt.Printf("\n%s (%d nút):\n", Info("2. Kiểm tra các nút (Nodes)"), len(c.NodeConfig))
		for i := range c.NodeConfig {
			nc := &c.NodeConfig[i]
			nodeLabel := fmt.Sprintf("Nút #%d [%s | ID:%d]", i+1, nc.ApiConfig.NodeType, nc.ApiConfig.NodeID)
			if nc.Options.Name != "" {
				nodeLabel = fmt.Sprintf("Nút #%d (%s) [%s | ID:%d]", i+1, nc.Options.Name, nc.ApiConfig.NodeType, nc.ApiConfig.NodeID)
			}
			fmt.Println("  " + Info(nodeLabel))

			nodeHasErr := false
			if nc.ApiConfig.APIHost == "" {
				fmt.Println("    " + Err("- Thiếu ApiHost"))
				nodeHasErr = true
			}
			if nc.ApiConfig.Key == "" {
				fmt.Println("    " + Err("- Thiếu ApiKey"))
				nodeHasErr = true
			}
			if nc.ApiConfig.NodeID <= 0 {
				fmt.Println("    " + Err("- NodeID phải lớn hơn 0"))
				nodeHasErr = true
			}

			// Kiểm tra chứng chỉ khi dùng chế độ file
			if nc.Options.CertConfig != nil && nc.Options.CertConfig.CertMode == "file" {
				certBytes, certErr := os.ReadFile(nc.Options.CertConfig.CertFile)
				keyBytes, keyErr := os.ReadFile(nc.Options.CertConfig.KeyFile)
				if certErr != nil {
					fmt.Println("    " + Err("- Không tìm thấy hoặc không đọc được CertFile: ", nc.Options.CertConfig.CertFile))
					nodeHasErr = true
				}
				if keyErr != nil {
					fmt.Println("    " + Err("- Không tìm thấy hoặc không đọc được KeyFile: ", nc.Options.CertConfig.KeyFile))
					nodeHasErr = true
				}
				if certErr == nil && keyErr == nil {
					parsed, parseErr := validateAndParseCert(certBytes, keyBytes)
					if parseErr != nil {
						fmt.Println("    " + Err("- Chứng chỉ SSL không hợp lệ: ", parseErr))
						nodeHasErr = true
					} else {
						daysLeft := int(time.Until(parsed.NotAfter).Hours() / 24)
						if daysLeft < 0 {
							fmt.Println("    " + Err(fmt.Sprintf("- Chứng chỉ SSL đã HẾT HẠN từ %s!", parsed.NotAfter.Local().Format("2006-01-02"))))
							nodeHasErr = true
						} else {
							fmt.Printf("    %s (Tên miền: %s | Hạn đến: %s, còn %d ngày)\n",
								Ok("- Chứng chỉ SSL hợp lệ & khớp khóa riêng"),
								strings.Join(parsed.Domains, ", "),
								parsed.NotAfter.Local().Format("2006-01-02"),
								daysLeft)
						}
					}
				}
			}

			if nodeHasErr {
				issues++
				continue
			}

			if testPanel {
				start := time.Now()
				client, err := panel.New(&nc.ApiConfig)
				if err != nil {
					fmt.Println("    " + Err("- Khởi tạo kết nối Panel thất bại: ", err))
					issues++
					continue
				}
				info, err := client.GetNodeInfo()
				elapsed := time.Since(start).Milliseconds()
				if err != nil {
					fmt.Printf("    %s (%d ms)\n", Err("- Kết nối Panel lấy thông tin nút thất bại: ", err), elapsed)
					issues++
					continue
				}
				if info == nil {
					fmt.Println("    " + Warn("- Panel trả về dữ liệu rỗng (304/nil)"))
					continue
				}

				secName := "Không mã hóa (None)"
				switch info.Security {
				case panel.Tls:
					secName = "TLS"
				case panel.Reality:
					secName = "Reality"
				}
				port := 0
				if info.Common != nil {
					port = info.Common.ServerPort
				}
				fmt.Printf("    %s (độ trễ: %d ms)\n", Ok("- Kết nối Panel thành công!"), elapsed)
				fmt.Printf("      Giao thức: %s | Cổng: %d | Bảo mật: %s | Pull: %s | Push: %s\n",
					info.Type, port, secName, info.PullInterval, info.PushInterval)

				users, err := client.GetUserList()
				if err != nil {
					fmt.Println("    " + Warn("- Lấy danh sách người dùng thất bại: ", err))
					issues++
				} else {
					fmt.Printf("      Số người dùng đồng bộ được: %s\n", Ok(fmt.Sprintf("%d người dùng", len(users))))
				}
			}
		}
	}

	fmt.Println("")
	if issues == 0 {
		fmt.Println(Ok("=> KẾT QUẢ: Cấu hình hoàn hảo, không phát hiện lỗi!"))
	} else {
		fmt.Println(Err(fmt.Sprintf("=> KẾT QUẢ: Phát hiện %d vấn đề cần kiểm tra lại.", issues)))
	}
	fmt.Println(Info("============================================"))
}
