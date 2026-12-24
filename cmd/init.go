package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	initOutputPath string
	initPairMode   bool
)

var initCommand = cobra.Command{
	Use:   "init",
	Short: "Trình hướng dẫn tạo nhanh tệp cấu hình config.json (hỗ trợ tạo cặp VMess + Trojan 443)",
	Run: func(_ *cobra.Command, _ []string) {
		runInitWizard(initOutputPath, initPairMode)
	},
	Args: cobra.NoArgs,
}

func init() {
	initCommand.Flags().StringVarP(&initOutputPath, "output", "o", "/etc/V2bX/config.json", "Đường dẫn lưu tệp cấu hình")
	initCommand.Flags().BoolVarP(&initPairMode, "pair", "p", false, "Chế độ tạo nhanh cặp đôi 2 nút VMess + Trojan (443) trên cùng 1 VPS")
	command.AddCommand(&initCommand)
}

func promptString(reader *bufio.Reader, label string, defaultVal string) string {
	if defaultVal != "" {
		fmt.Printf("%s [%s]: ", label, defaultVal)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultVal
	}
	return line
}

func promptInt(reader *bufio.Reader, label string, defaultVal int) int {
	for {
		raw := promptString(reader, label, strconv.Itoa(defaultVal))
		val, err := strconv.Atoi(raw)
		if err == nil && val >= 0 {
			return val
		}
		fmt.Println(Warn("Vui lòng nhập một số nguyên hợp lệ!"))
	}
}

func promptBool(reader *bufio.Reader, label string, defaultVal bool) bool {
	defHint := "y/N"
	if defaultVal {
		defHint = "Y/n"
	}
	fmt.Printf("%s (%s): ", label, defHint)
	line, _ := reader.ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return defaultVal
	}
	return line == "y" || line == "yes" || line == "1"
}

func buildCoreMap(coreType string) map[string]any {
	switch coreType {
	case "xray":
		return map[string]any{
			"Type": "xray",
			"Log": map[string]any{
				"Level":      "warning",
				"AccessPath": "",
				"ErrorPath":  "",
			},
			"AssetPath":          "/etc/V2bX/",
			"DnsConfigPath":      "",
			"RouteConfigPath":    "",
			"InboundConfigPath":  "",
			"OutboundConfigPath": "",
		}
	case "hysteria2":
		return map[string]any{
			"Type": "hysteria2",
			"Log": map[string]any{
				"Level": "error",
			},
		}
	default:
		return map[string]any{
			"Type": "sing",
			"Log": map[string]any{
				"Level":     "error",
				"Timestamp": true,
			},
			"NTP": map[string]any{
				"Enable":     false,
				"Server":     "time.apple.com",
				"ServerPort": 0,
			},
			"OriginalPath": "/etc/V2bX/sing_origin.json",
		}
	}
}

func buildNodeMap(coreType, apiHost, apiKey string, nodeID int, nodeType string, certCfg map[string]any) map[string]any {
	nodeCfg := map[string]any{
		"Core":                   coreType,
		"ApiHost":                apiHost,
		"ApiKey":                 apiKey,
		"NodeID":                 nodeID,
		"NodeType":               nodeType,
		"Timeout":                30,
		"ListenIP":               "0.0.0.0",
		"SendIP":                 "0.0.0.0",
		"DeviceOnlineMinTraffic": 200,
		"ReportMinTraffic":       0,
		"EnableProxyProtocol":    false,
		"EnableFallback":         false,
		"CertConfig":             certCfg,
	}
	if coreType == "sing" {
		nodeCfg["EnableTFO"] = false
		nodeCfg["EnableSniff"] = true
		nodeCfg["SniffOverrideDestination"] = true
	}
	return nodeCfg
}

func defaultNoneCertConfig(nodeID int) map[string]any {
	return map[string]any{
		"CertMode":         "none",
		"RejectUnknownSni": false,
		"CertDomain":       "example.com",
		"CertFile":         fmt.Sprintf("/etc/V2bX/cert_%d.pem", nodeID),
		"KeyFile":          fmt.Sprintf("/etc/V2bX/cert_%d.key", nodeID),
		"Provider":         "cloudflare",
		"Email":            "admin@example.com",
		"DNSEnv":           map[string]string{},
	}
}

func pickSavedOrImportCert(reader *bufio.Reader, certCfg map[string]any) {
	var chosenCert *SavedCert
	savedCerts := listSavedCerts(defaultCertDir)
	if len(savedCerts) == 0 {
		if vaultPath := findDefaultVaultFile(); vaultPath != "" {
			fmt.Println(Info("\nPhát hiện kho chứng chỉ mã hóa: " + vaultPath))
			if promptBool(reader, "Bạn có muốn nhập mật khẩu để mở khóa chứng chỉ SSL ngay bây giờ không?", true) {
				runCertUnlockFlow(reader, defaultCertDir, vaultPath, "", "")
				savedCerts = listSavedCerts(defaultCertDir)
			}
		}
	}
	if len(savedCerts) > 0 {
		fmt.Println(Info("\nCác chứng chỉ SSL đã nhập sẵn trong kho (" + defaultCertDir + "):"))
		for i, sc := range savedCerts {
			if sc.Valid {
				fmt.Printf("  %d. %s (Tên miền: %s | Hạn đến: %s)\n",
					i+1, sc.Name, strings.Join(sc.Domains, ", "), sc.NotAfter.Local().Format("2006-01-02"))
			} else {
				fmt.Printf("  %d. %s (%s)\n", i+1, sc.Name, Err("Lỗi: "+sc.ErrMsg))
			}
		}
		fmt.Println("  n. Nhập / dán chứng chỉ SSL & Key mới ngay bây giờ")
		fmt.Println("  m. Tự nhập đường dẫn CertFile & KeyFile thủ công")
		pick := strings.ToLower(promptString(reader, "Chọn chứng chỉ (số thứ tự / n / m)", "1"))
		if pick == "n" {
			imported, impErr := importCertInteractive(reader, defaultCertDir)
			if impErr != nil {
				fmt.Println(Err("Nhập chứng chỉ thất bại: ", impErr))
			} else {
				chosenCert = imported
			}
		} else if pick != "m" {
			if idx, convErr := strconv.Atoi(pick); convErr == nil && idx >= 1 && idx <= len(savedCerts) && savedCerts[idx-1].Valid {
				c := savedCerts[idx-1]
				chosenCert = &c
			}
		}
	} else {
		fmt.Println(Info("\nKho chứng chỉ (" + defaultCertDir + ") hiện đang trống."))
		if promptBool(reader, "Bạn có muốn nhập/dán trực tiếp chứng chỉ SSL & Key có sẵn ngay bây giờ không?", true) {
			imported, impErr := importCertInteractive(reader, defaultCertDir)
			if impErr != nil {
				fmt.Println(Err("Nhập chứng chỉ thất bại: ", impErr))
			} else {
				chosenCert = imported
			}
		}
	}

	if chosenCert != nil {
		defaultDomain := suggestCertDomain(chosenCert)
		certCfg["CertDomain"] = promptString(reader, "Tên miền sử dụng cho nút (CertDomain)", defaultDomain)
		certCfg["CertFile"] = chosenCert.CertPath
		certCfg["KeyFile"] = chosenCert.KeyPath
		fmt.Println(Ok("Đã chọn chứng chỉ: ", chosenCert.CertPath, " & ", chosenCert.KeyPath))
	} else {
		certCfg["CertDomain"] = promptString(reader, "Tên miền chứng chỉ (CertDomain)", "node.example.com")
		certCfg["CertFile"] = promptString(reader, "Đường dẫn tệp chứng chỉ (CertFile)", fmt.Sprintf("/etc/V2bX/%s.crt", certCfg["CertDomain"]))
		certCfg["KeyFile"] = promptString(reader, "Đường dẫn tệp khóa riêng (KeyFile)", fmt.Sprintf("/etc/V2bX/%s.key", certCfg["CertDomain"]))
	}
}

func configureCertConfig(reader *bufio.Reader, nodeType string, nodeID int) map[string]any {
	fmt.Println("Chế độ chứng chỉ SSL (CertMode):")
	fmt.Println("  file - Dùng chứng chỉ SSL & Key có sẵn (chọn từ kho đã nhập hoặc dán mới ngay)")
	fmt.Println("  none - Không dùng TLS hoặc dùng Reality")
	fmt.Println("  self - Tự tạo chứng chỉ ký tự động (phù hợp test / Hysteria2)")
	fmt.Println("  http - Tự động xin chứng chỉ Let's Encrypt qua cổng 80")
	fmt.Println("  dns  - Tự động xin chứng chỉ qua DNS API (ví dụ Cloudflare)")

	defaultCertMode := "none"
	if nodeType == "trojan" || nodeType == "hysteria2" || nodeType == "hysteria" || nodeType == "tuic" || nodeType == "anytls" {
		defaultCertMode = "file"
		fmt.Println(Info("  Gợi ý: Giao thức " + nodeType + " cần chứng chỉ SSL (ví dụ Trojan cổng 443), mặc định chọn 'file'."))
	}
	certMode := strings.ToLower(promptString(reader, "Chọn CertMode", defaultCertMode))

	certCfg := defaultNoneCertConfig(nodeID)
	certCfg["CertMode"] = certMode

	if certMode == "file" {
		pickSavedOrImportCert(reader, certCfg)
	} else if certMode != "none" && certMode != "" {
		certCfg["CertDomain"] = promptString(reader, "Tên miền chứng chỉ (CertDomain)", "node.example.com")
		certCfg["CertFile"] = promptString(reader, "Đường dẫn tệp chứng chỉ (CertFile)", fmt.Sprintf("/etc/V2bX/%s.cer", certCfg["CertDomain"]))
		certCfg["KeyFile"] = promptString(reader, "Đường dẫn tệp khóa riêng (KeyFile)", fmt.Sprintf("/etc/V2bX/%s.key", certCfg["CertDomain"]))
		if certMode == "http" || certMode == "dns" {
			certCfg["Email"] = promptString(reader, "Email đăng ký Let's Encrypt", "admin@example.com")
		}
		if certMode == "dns" {
			provider := promptString(reader, "Nhà cung cấp DNS (cloudflare / alidns / ...)", "cloudflare")
			certCfg["Provider"] = provider
			if strings.ToLower(provider) == "cloudflare" {
				cfEmail := promptString(reader, "CLOUDFLARE_EMAIL (để trống nếu dùng API Token)", "")
				cfKey := promptString(reader, "CLOUDFLARE_API_KEY hoặc CLOUDFLARE_DNS_API_TOKEN", "")
				envMap := map[string]string{}
				if cfEmail != "" {
					envMap["CLOUDFLARE_EMAIL"] = cfEmail
					envMap["CLOUDFLARE_API_KEY"] = cfKey
				} else if cfKey != "" {
					envMap["CLOUDFLARE_DNS_API_TOKEN"] = cfKey
				}
				certCfg["DNSEnv"] = envMap
			}
		}
	}
	return certCfg
}

func runInitWizard(outPath string, pairMode bool) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(Info("========== TẠO NHANH CẤU HÌNH V2bX =========="))
	fmt.Printf("Tệp đầu ra: %s\n\n", outPath)

	if !pairMode {
		fmt.Println("Chọn chế độ tạo cấu hình:")
		fmt.Println("  1. Tạo nhanh cặp đôi 2 nút: VMess + Trojan (443) trên cùng 1 VPS (Khuyên dùng)")
		fmt.Println("  2. Tạo cấu hình tùy chỉnh từng nút (thêm bao nhiêu nút tùy ý)")
		modeChoice := promptString(reader, "Nhập lựa chọn (1-2)", "1")
		if modeChoice == "1" {
			pairMode = true
		}
	}

	logLevel := promptString(reader, "Mức độ ghi nhật ký (debug / info / warn / error)", "info")

	var cores []map[string]any
	var nodes []map[string]any

	if pairMode {
		cores, nodes = runPairNodesWizard(reader)
	} else {
		cores, nodes = runCustomNodesWizard(reader)
	}

	finalConfig := map[string]any{
		"Log": map[string]any{
			"Level":  logLevel,
			"Output": "",
		},
		"Cores": cores,
		"Nodes": nodes,
	}

	data, err := json.MarshalIndent(finalConfig, "", "  ")
	if err != nil {
		fmt.Println(Err("Lỗi tạo dữ liệu JSON: ", err))
		return
	}

	// Sao lưu tệp cũ nếu đã tồn tại
	if _, statErr := os.Stat(outPath); statErr == nil {
		backupPath := fmt.Sprintf("%s.bak.%s", outPath, time.Now().Format("20060102-150405"))
		oldData, readErr := os.ReadFile(outPath)
		if readErr == nil {
			if writeErr := os.WriteFile(backupPath, oldData, 0644); writeErr == nil {
				fmt.Println(Warn("Đã sao lưu tệp cấu hình cũ tại: ", backupPath))
			}
		}
	}

	dir := filepath.Dir(outPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Println(Err("Không thể tạo thư mục chứa tệp cấu hình: ", err))
			return
		}
	}

	if err := os.WriteFile(outPath, append(data, '\n'), 0644); err != nil {
		fmt.Println(Err("Không thể ghi tệp cấu hình: ", err))
		return
	}

	fmt.Println(Ok("\nĐã tạo tệp cấu hình thành công tại: ", outPath))

	if promptBool(reader, "Bạn có muốn kiểm tra ngay SSL và kết nối tới Panel bằng cấu hình vừa tạo không?", true) {
		fmt.Println("")
		runConfigCheck(outPath, true)
	}
}

func runPairNodesWizard(reader *bufio.Reader) ([]map[string]any, []map[string]any) {
	fmt.Println(Info("\n--- CHẾ ĐỘ TẠO NHANH CẶP ĐÔI: VMess + Trojan (443) ---"))

	fmt.Println("Chọn nhân (Core) dùng chung cho cả 2 nút:")
	fmt.Println("  1. xray (Khuyên dùng - ổn định nhất cho VMess + Trojan)")
	fmt.Println("  2. sing (Nhân sing-box)")
	coreChoice := promptString(reader, "Nhập lựa chọn (1-2)", "1")
	coreType := "xray"
	if coreChoice == "2" || strings.EqualFold(coreChoice, "sing") {
		coreType = "sing"
	}

	apiHost := promptString(reader, "Địa chỉ Panel dùng chung (ApiHost, ví dụ: https://panel.domain.com)", "https://panel.example.com")
	apiHost = strings.TrimRight(apiHost, "/")
	apiKey := promptString(reader, "Mã khóa giao tiếp dùng chung (ApiKey)", "")

	// Nút 1: VMess
	fmt.Println(Info("\n[1/2] Cấu hình nút VMess:"))
	vmessID := promptInt(reader, "  Nhập NodeID của nút VMess trên Panel", 1)
	vmessCert := defaultNoneCertConfig(vmessID)
	if promptBool(reader, "  Nút VMess này có bật TLS cần dùng chứng chỉ SSL không?", false) {
		vmessCert = configureCertConfig(reader, "vmess", vmessID)
	}
	vmessNode := buildNodeMap(coreType, apiHost, apiKey, vmessID, "vmess", vmessCert)

	// Nút 2: Trojan (443)
	fmt.Println(Info("\n[2/2] Cấu hình nút Trojan (cổng 443 dùng chứng chỉ SSL):"))
	trojanID := promptInt(reader, "  Nhập NodeID của nút Trojan trên Panel", vmessID+1)
	trojanCert := defaultNoneCertConfig(trojanID)
	trojanCert["CertMode"] = "file"
	if promptBool(reader, "  Dùng chứng chỉ SSL có sẵn (CertMode: file) cho nút Trojan này?", true) {
		pickSavedOrImportCert(reader, trojanCert)
	} else {
		trojanCert = configureCertConfig(reader, "trojan", trojanID)
	}
	trojanNode := buildNodeMap(coreType, apiHost, apiKey, trojanID, "trojan", trojanCert)

	cores := []map[string]any{buildCoreMap(coreType)}
	nodes := []map[string]any{vmessNode, trojanNode}

	fmt.Println(Ok(fmt.Sprintf("\n=> Đã chuẩn bị xong cặp đôi: VMess (ID:%d) + Trojan (ID:%d) trên nhân %s!", vmessID, trojanID, coreType)))
	return cores, nodes
}

func runCustomNodesWizard(reader *bufio.Reader) ([]map[string]any, []map[string]any) {
	coreSet := make(map[string]bool)
	var cores []map[string]any
	var nodes []map[string]any

	nodeIndex := 1
	for {
		fmt.Printf("\n%s\n", Info(fmt.Sprintf("--- Cấu hình Nút (Node) #%d ---", nodeIndex)))

		fmt.Println("Chọn nhân (Core) cho nút này:")
		fmt.Println("  1. xray      (Hỗ trợ VMess, VLESS, Trojan, Shadowsocks - khuyên dùng cho XTLS/Reality)")
		fmt.Println("  2. sing      (Hỗ trợ VMess, VLESS, Trojan, Shadowsocks, Hysteria1/2, TUIC, AnyTLS)")
		fmt.Println("  3. hysteria2 (Nhân chuyên dụng cho Hysteria2)")
		coreChoice := promptString(reader, "Nhập lựa chọn (1-3)", "1")
		coreType := "xray"
		switch coreChoice {
		case "2", "sing":
			coreType = "sing"
		case "3", "hysteria2", "hy2":
			coreType = "hysteria2"
		default:
			coreType = "xray"
		}
		if !coreSet[coreType] {
			coreSet[coreType] = true
			cores = append(cores, buildCoreMap(coreType))
		}

		apiHost := promptString(reader, "Địa chỉ Panel (ApiHost, ví dụ: https://panel.domain.com)", "https://panel.example.com")
		apiHost = strings.TrimRight(apiHost, "/")
		apiKey := promptString(reader, "Mã khóa giao tiếp (ApiKey)", "")
		nodeID := promptInt(reader, "ID của nút trên Panel (NodeID)", nodeIndex)

		defaultProto := "vless"
		if coreType == "hysteria2" {
			defaultProto = "hysteria2"
		}
		nodeType := strings.ToLower(promptString(reader, "Loại nút (vmess / vless / trojan / shadowsocks / hysteria2 / tuic / anytls)", defaultProto))

		certCfg := configureCertConfig(reader, nodeType, nodeID)
		nodes = append(nodes, buildNodeMap(coreType, apiHost, apiKey, nodeID, nodeType, certCfg))
		nodeIndex++

		if !promptBool(reader, "\nBạn có muốn thêm nút (Node) khác không?", false) {
			break
		}
	}
	return cores, nodes
}
