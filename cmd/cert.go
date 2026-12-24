package cmd

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/InazumaV/V2bX/common/json5"
	"github.com/spf13/cobra"
)

const defaultCertDir = "/etc/V2bX/certs"

type SavedCert struct {
	Name      string
	CertPath  string
	KeyPath   string
	Domain    string
	Domains   []string
	Issuer    string
	NotBefore time.Time
	NotAfter  time.Time
	Valid     bool
	ErrMsg    string
}

var (
	certDirFlag    string
	certNameFlag   string
	certFileFlag   string
	keyFileFlag    string
	certConfigFlag string
)

var certCommand = cobra.Command{
	Use:   "cert",
	Short: "Quản lý và nhập chứng chỉ SSL có sẵn (dùng cho Trojan 443, TLS...)",
	Run: func(_ *cobra.Command, _ []string) {
		runCertMenu(certDirFlag, certConfigFlag)
	},
}

var certImportCommand = cobra.Command{
	Use:   "import",
	Short: "Nhập chứng chỉ SSL và khóa riêng (dán trực tiếp PEM hoặc từ tệp có sẵn)",
	Run:   certImportHandle,
	Args:  cobra.NoArgs,
}

var certListCommand = cobra.Command{
	Use:   "list",
	Short: "Xem danh sách các chứng chỉ SSL đã nhập",
	Run: func(_ *cobra.Command, _ []string) {
		printSavedCerts(certDirFlag)
	},
	Args: cobra.NoArgs,
}

var certBindCommand = cobra.Command{
	Use:   "bind",
	Short: "Gắn chứng chỉ SSL đã nhập vào nút (Node) trong config.json",
	Run: func(_ *cobra.Command, _ []string) {
		reader := bufio.NewReader(os.Stdin)
		bindSavedCertFlow(reader, certDirFlag, certConfigFlag)
	},
	Args: cobra.NoArgs,
}

var certDeleteCommand = cobra.Command{
	Use:   "delete",
	Short: "Xóa một chứng chỉ SSL đã lưu khỏi kho chứng chỉ",
	Run: func(_ *cobra.Command, _ []string) {
		reader := bufio.NewReader(os.Stdin)
		deleteSavedCertFlow(reader, certDirFlag)
	},
	Args: cobra.NoArgs,
}

func init() {
	certCommand.PersistentFlags().StringVar(&certDirFlag, "dir", defaultCertDir, "Thư mục lưu kho chứng chỉ SSL")
	certCommand.PersistentFlags().StringVarP(&certConfigFlag, "config", "c", "/etc/V2bX/config.json", "Đường dẫn tệp cấu hình V2bX")

	certImportCommand.Flags().StringVar(&certNameFlag, "name", "", "Tên lưu chứng chỉ (để trống sẽ tự lấy theo tên miền trong chứng chỉ)")
	certImportCommand.Flags().StringVar(&certFileFlag, "cert", "", "Đường dẫn tệp chứng chỉ (.crt / .pem)")
	certImportCommand.Flags().StringVar(&keyFileFlag, "key", "", "Đường dẫn tệp khóa riêng (.key)")

	certCommand.AddCommand(&certImportCommand)
	certCommand.AddCommand(&certListCommand)
	certCommand.AddCommand(&certBindCommand)
	certCommand.AddCommand(&certDeleteCommand)
	command.AddCommand(&certCommand)
}

func certImportHandle(_ *cobra.Command, _ []string) {
	reader := bufio.NewReader(os.Stdin)
	if certFileFlag != "" || keyFileFlag != "" {
		if certFileFlag == "" || keyFileFlag == "" {
			fmt.Println(Err("Vui lòng truyền đủ cả --cert và --key khi nhập nhanh bằng tham số dòng lệnh"))
			return
		}
		certPEM, err := os.ReadFile(certFileFlag)
		if err != nil {
			fmt.Println(Err("Không đọc được tệp chứng chỉ: ", err))
			return
		}
		keyPEM, err := os.ReadFile(keyFileFlag)
		if err != nil {
			fmt.Println(Err("Không đọc được tệp khóa riêng: ", err))
			return
		}
		saved, err := saveValidatedCert(certDirFlag, certNameFlag, certPEM, keyPEM)
		if err != nil {
			fmt.Println(Err("Nhập chứng chỉ thất bại: ", err))
			return
		}
		printCertDetail(saved)
		return
	}

	saved, err := importCertInteractive(reader, certDirFlag)
	if err != nil {
		fmt.Println(Err("Nhập chứng chỉ thất bại: ", err))
		return
	}
	if saved == nil {
		return
	}
	printCertDetail(saved)
	if promptBool(reader, "\nBạn có muốn gắn ngay chứng chỉ này vào một nút (Node) đang có trong "+certConfigFlag+" không?", false) {
		bindCertToConfigInteractive(reader, certConfigFlag, saved)
	}
}

func runCertMenu(certDir string, cfgPath string) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("")
		fmt.Println(Info("========== QUẢN LÝ CHỨNG CHỈ SSL (V2bX) =========="))
		fmt.Printf("  Kho chứng chỉ: %s\n", certDir)
		fmt.Println("--------------------------------------------------")
		fmt.Println("  1. Nhập chứng chỉ SSL & Key có sẵn (dán PEM hoặc chọn tệp)")
		fmt.Println("  2. Xem danh sách chứng chỉ đã nhập")
		fmt.Println("  3. Gắn chứng chỉ đã nhập vào nút (Node) trong config.json")
		fmt.Println("  4. Xóa chứng chỉ khỏi kho")
		fmt.Println("  5. Mở khóa kho chứng chỉ mã hóa (certs.vault)")
		fmt.Println("  6. Đóng gói & mã hóa kho chứng chỉ thành tệp .vault")
		fmt.Println("  0. Quay lại / Thoát")
		fmt.Println(Info("=================================================="))
		choice := promptString(reader, "Chọn thao tác [0-6]", "0")
		fmt.Println("")

		switch choice {
		case "0":
			return
		case "1":
			saved, err := importCertInteractive(reader, certDir)
			if err != nil {
				fmt.Println(Err("Nhập chứng chỉ thất bại: ", err))
			} else if saved != nil {
				printCertDetail(saved)
				if promptBool(reader, "\nBạn có muốn gắn ngay chứng chỉ này vào một nút trong "+cfgPath+" không?", false) {
					bindCertToConfigInteractive(reader, cfgPath, saved)
				}
			}
		case "2":
			printSavedCerts(certDir)
		case "3":
			bindSavedCertFlow(reader, certDir, cfgPath)
		case "4":
			deleteSavedCertFlow(reader, certDir)
		case "5":
			runCertUnlockFlow(reader, certDir, "", "", "")
		case "6":
			runCertPackFlow(reader, certDir, "", "")
		default:
			fmt.Println(Warn("Lựa chọn không hợp lệ, vui lòng chọn từ 0 đến 6."))
		}
	}
}

func sanitizeCertName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "*.")
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	res := strings.Trim(b.String(), "._-")
	if res == "" {
		res = fmt.Sprintf("cert_%s", time.Now().Format("20060102_150405"))
	}
	return res
}

func readMultilinePEM(reader *bufio.Reader, title string) ([]byte, error) {
	fmt.Println(Info(title))
	fmt.Println(Warn("  -> Dán toàn bộ nội dung PEM vào đây, sau đó xuống dòng gõ END (hoặc xong) rồi nhấn Enter:"))
	var lines []string
	for {
		line, err := reader.ReadString('\n')
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if lower == "end" || lower == "xong" || lower == "eof" {
			break
		}
		lines = append(lines, strings.TrimRight(line, "\r\n"))
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}
	content := strings.TrimSpace(strings.Join(lines, "\n"))
	if content == "" {
		return nil, fmt.Errorf("nội dung trống")
	}
	return []byte(content + "\n"), nil
}

func validateAndParseCert(certPEM, keyPEM []byte) (*SavedCert, error) {
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return nil, fmt.Errorf("nội dung chứng chỉ (Certificate) không đúng định dạng PEM (thiếu -----BEGIN CERTIFICATE-----)")
	}
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, fmt.Errorf("nội dung khóa riêng (Private Key) không đúng định dạng PEM (thiếu -----BEGIN ... PRIVATE KEY-----)")
	}

	tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("chứng chỉ SSL và khóa riêng không khớp nhau hoặc bị lỗi: %w", err)
	}
	if len(tlsCert.Certificate) == 0 {
		return nil, fmt.Errorf("không tìm thấy dữ liệu chứng chỉ X.509")
	}
	leaf, err := x509.ParseCertificate(tlsCert.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("không thể đọc thông tin chứng chỉ X.509: %w", err)
	}

	domains := append([]string{}, leaf.DNSNames...)
	primaryDomain := ""
	if len(domains) > 0 {
		primaryDomain = domains[0]
	} else if leaf.Subject.CommonName != "" {
		primaryDomain = leaf.Subject.CommonName
		domains = []string{primaryDomain}
	}
	if primaryDomain == "" {
		primaryDomain = "custom.domain"
	}

	issuer := leaf.Issuer.CommonName
	if issuer == "" && len(leaf.Issuer.Organization) > 0 {
		issuer = leaf.Issuer.Organization[0]
	}

	return &SavedCert{
		Domain:    primaryDomain,
		Domains:   domains,
		Issuer:    issuer,
		NotBefore: leaf.NotBefore,
		NotAfter:  leaf.NotAfter,
		Valid:     true,
	}, nil
}

func saveValidatedCert(certDir string, customName string, certPEM, keyPEM []byte) (*SavedCert, error) {
	info, err := validateAndParseCert(certPEM, keyPEM)
	if err != nil {
		return nil, err
	}

	name := customName
	if strings.TrimSpace(name) == "" {
		name = info.Domain
	}
	name = sanitizeCertName(name)

	if err := os.MkdirAll(certDir, 0755); err != nil {
		return nil, fmt.Errorf("không thể tạo thư mục %s: %w", certDir, err)
	}

	certPath := filepath.Join(certDir, name+".crt")
	keyPath := filepath.Join(certDir, name+".key")

	if err := os.WriteFile(certPath, certPEM, 0644); err != nil {
		return nil, fmt.Errorf("không thể lưu tệp chứng chỉ %s: %w", certPath, err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0600); err != nil {
		return nil, fmt.Errorf("không thể lưu tệp khóa riêng %s: %w", keyPath, err)
	}

	info.Name = name
	info.CertPath = certPath
	info.KeyPath = keyPath
	return info, nil
}

func importCertInteractive(reader *bufio.Reader, certDir string) (*SavedCert, error) {
	fmt.Println(Info("--- Nhập chứng chỉ SSL & khóa riêng (Key) ---"))
	fmt.Println("Chọn cách nhập:")
	fmt.Println("  1. Dán trực tiếp nội dung chứng chỉ (.crt/.pem) và khóa riêng (.key) vào đây")
	fmt.Println("  2. Nhập đường dẫn tệp chứng chỉ và khóa riêng đã tải sẵn trên VPS")
	mode := promptString(reader, "Nhập lựa chọn (1-2)", "1")

	var certPEM, keyPEM []byte
	var err error

	switch mode {
	case "2":
		srcCert := promptString(reader, "Đường dẫn tệp chứng chỉ (.crt / .pem / fullchain)", "")
		if srcCert == "" {
			return nil, fmt.Errorf("chưa nhập đường dẫn tệp chứng chỉ")
		}
		srcKey := promptString(reader, "Đường dẫn tệp khóa riêng (.key / privkey)", "")
		if srcKey == "" {
			return nil, fmt.Errorf("chưa nhập đường dẫn tệp khóa riêng")
		}
		certPEM, err = os.ReadFile(srcCert)
		if err != nil {
			return nil, fmt.Errorf("không đọc được tệp chứng chỉ %s: %w", srcCert, err)
		}
		keyPEM, err = os.ReadFile(srcKey)
		if err != nil {
			return nil, fmt.Errorf("không đọc được tệp khóa riêng %s: %w", srcKey, err)
		}
	default:
		certPEM, err = readMultilinePEM(reader, "\n[Bước 1/2] Nhập nội dung Chứng chỉ SSL (Certificate / Fullchain):")
		if err != nil {
			return nil, err
		}
		keyPEM, err = readMultilinePEM(reader, "\n[Bước 2/2] Nhập nội dung Khóa riêng (Private Key):")
		if err != nil {
			return nil, err
		}
	}

	fmt.Println(Info("\nĐang kiểm tra tính hợp lệ và độ khớp của cặp Chứng chỉ + Khóa riêng..."))
	preview, err := validateAndParseCert(certPEM, keyPEM)
	if err != nil {
		return nil, err
	}
	fmt.Println(Ok("=> Cặp chứng chỉ & khóa riêng hợp lệ và khớp nhau!"))
	fmt.Printf("   Tên miền phát hiện: %s\n", strings.Join(preview.Domains, ", "))
	fmt.Printf("   Hạn sử dụng đến   : %s\n", preview.NotAfter.Local().Format("2006-01-02 15:04:05"))
	if time.Now().After(preview.NotAfter) {
		fmt.Println(Warn("   [CẢNH BÁO] Chứng chỉ này đã hết hạn!"))
	}

	defaultName := sanitizeCertName(preview.Domain)
	saveName := promptString(reader, "Đặt tên lưu cho chứng chỉ này", defaultName)

	saved, err := saveValidatedCert(certDir, saveName, certPEM, keyPEM)
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func printCertDetail(c *SavedCert) {
	fmt.Println(Ok("\nĐã lưu chứng chỉ SSL thành công!"))
	fmt.Printf("  Tên lưu      : %s\n", c.Name)
	fmt.Printf("  Tên miền     : %s\n", strings.Join(c.Domains, ", "))
	if c.Issuer != "" {
		fmt.Printf("  Nhà phát hành: %s\n", c.Issuer)
	}
	daysLeft := int(time.Until(c.NotAfter).Hours() / 24)
	statusStr := Ok(fmt.Sprintf("Còn hạn (%d ngày)", daysLeft))
	if daysLeft < 0 {
		statusStr = Err(fmt.Sprintf("Đã hết hạn (%d ngày trước)", -daysLeft))
	} else if daysLeft <= 15 {
		statusStr = Warn(fmt.Sprintf("Sắp hết hạn (còn %d ngày)", daysLeft))
	}
	fmt.Printf("  Hiệu lực đến : %s (%s)\n", c.NotAfter.Local().Format("2006-01-02"), statusStr)
	fmt.Printf("  Tệp CertFile : %s\n", c.CertPath)
	fmt.Printf("  Tệp KeyFile  : %s\n", c.KeyPath)
}

func listSavedCerts(certDir string) []SavedCert {
	entries, err := os.ReadDir(certDir)
	if err != nil {
		return nil
	}
	var certs []SavedCert
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".crt") {
			continue
		}
		base := strings.TrimSuffix(name, ".crt")
		certPath := filepath.Join(certDir, name)
		keyPath := filepath.Join(certDir, base+".key")
		if _, err := os.Stat(keyPath); err != nil {
			continue
		}
		certPEM, err1 := os.ReadFile(certPath)
		keyPEM, err2 := os.ReadFile(keyPath)
		if err1 != nil || err2 != nil {
			certs = append(certs, SavedCert{
				Name:     base,
				CertPath: certPath,
				KeyPath:  keyPath,
				Valid:    false,
				ErrMsg:   "Không thể đọc tệp",
			})
			continue
		}
		parsed, err := validateAndParseCert(certPEM, keyPEM)
		if err != nil {
			certs = append(certs, SavedCert{
				Name:     base,
				CertPath: certPath,
				KeyPath:  keyPath,
				Valid:    false,
				ErrMsg:   err.Error(),
			})
			continue
		}
		parsed.Name = base
		parsed.CertPath = certPath
		parsed.KeyPath = keyPath
		certs = append(certs, *parsed)
	}
	sort.Slice(certs, func(i, j int) bool {
		return certs[i].Name < certs[j].Name
	})
	return certs
}

func printSavedCerts(certDir string) {
	certs := listSavedCerts(certDir)
	if len(certs) == 0 {
		fmt.Println(Warn("Chưa có chứng chỉ SSL nào trong kho ", certDir))
		fmt.Println(Info("Dùng lệnh 'v2bx cert import' để nhập chứng chỉ của bạn."))
		return
	}
	fmt.Printf("%s (%d chứng chỉ):\n", Info("Danh sách chứng chỉ SSL đã nhập"), len(certs))
	for i, c := range certs {
		if !c.Valid {
			fmt.Printf("  %d. %s - %s\n", i+1, c.Name, Err("Lỗi: "+c.ErrMsg))
			continue
		}
		daysLeft := int(time.Until(c.NotAfter).Hours() / 24)
		expiry := Ok(fmt.Sprintf("hạn đến %s, còn %d ngày", c.NotAfter.Local().Format("2006-01-02"), daysLeft))
		if daysLeft < 0 {
			expiry = Err(fmt.Sprintf("ĐÃ HẾT HẠN từ %s", c.NotAfter.Local().Format("2006-01-02")))
		} else if daysLeft <= 15 {
			expiry = Warn(fmt.Sprintf("sắp hết hạn: %s, còn %d ngày", c.NotAfter.Local().Format("2006-01-02"), daysLeft))
		}
		fmt.Printf("  %d. %s | Tên miền: %s | %s\n", i+1, Info(c.Name), strings.Join(c.Domains, ", "), expiry)
		fmt.Printf("     Cert: %s\n", c.CertPath)
		fmt.Printf("     Key : %s\n", c.KeyPath)
	}
}

func selectSavedCert(reader *bufio.Reader, certDir string) *SavedCert {
	certs := listSavedCerts(certDir)
	if len(certs) == 0 {
		fmt.Println(Warn("Chưa có chứng chỉ nào trong kho ", certDir))
		return nil
	}
	printSavedCerts(certDir)
	idx := promptInt(reader, "Nhập số thứ tự chứng chỉ muốn chọn (0 để hủy)", 1)
	if idx <= 0 || idx > len(certs) {
		return nil
	}
	selected := certs[idx-1]
	return &selected
}

func bindSavedCertFlow(reader *bufio.Reader, certDir string, cfgPath string) {
	selected := selectSavedCert(reader, certDir)
	if selected == nil {
		return
	}
	if !selected.Valid {
		fmt.Println(Err("Chứng chỉ này đang bị lỗi, không thể gắn: ", selected.ErrMsg))
		return
	}
	targetCfg := promptString(reader, "Đường dẫn tệp cấu hình V2bX", cfgPath)
	bindCertToConfigInteractive(reader, targetCfg, selected)
}

func deleteSavedCertFlow(reader *bufio.Reader, certDir string) {
	selected := selectSavedCert(reader, certDir)
	if selected == nil {
		return
	}
	if !promptBool(reader, fmt.Sprintf("Bạn có chắc muốn xóa chứng chỉ '%s' (%s và %s) không?", selected.Name, selected.CertPath, selected.KeyPath), false) {
		fmt.Println(Info("Đã hủy xóa chứng chỉ"))
		return
	}
	_ = os.Remove(selected.CertPath)
	_ = os.Remove(selected.KeyPath)
	fmt.Println(Ok("Đã xóa chứng chỉ ", selected.Name))
}

func bindCertToConfigInteractive(reader *bufio.Reader, cfgPath string, cert *SavedCert) {
	f, err := os.Open(cfgPath)
	if err != nil {
		fmt.Println(Err("Không mở được tệp cấu hình ", cfgPath, ": ", err))
		return
	}
	rawBytes, err := io.ReadAll(json5.NewTrimNodeReader(f))
	f.Close()
	if err != nil {
		fmt.Println(Err("Không đọc được tệp cấu hình: ", err))
		return
	}

	var root map[string]any
	if err := json.Unmarshal(rawBytes, &root); err != nil {
		fmt.Println(Err("Tệp cấu hình không đúng định dạng JSON: ", err))
		return
	}

	nodesAny, ok := root["Nodes"].([]any)
	if !ok || len(nodesAny) == 0 {
		fmt.Println(Warn("Tệp cấu hình chưa có nút (Node) nào trong mục 'Nodes'."))
		return
	}

	fmt.Println(Info("\nDanh sách các nút hiện có trong " + cfgPath + ":"))
	for i, item := range nodesAny {
		nm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		nodeType := extractNodeField(nm, "NodeType")
		nodeID := extractNodeField(nm, "NodeID")
		apiHost := extractNodeField(nm, "ApiHost")
		fmt.Printf("  %d. [%s | ID: %s] %s\n", i+1, nodeType, nodeID, apiHost)
	}

	idx := promptInt(reader, "Chọn số thứ tự nút muốn gắn chứng chỉ (0 để hủy)", 1)
	if idx <= 0 || idx > len(nodesAny) {
		fmt.Println(Info("Đã hủy gắn chứng chỉ"))
		return
	}

	targetNode, ok := nodesAny[idx-1].(map[string]any)
	if !ok {
		fmt.Println(Err("Cấu trúc nút không hợp lệ"))
		return
	}

	defaultDomain := suggestCertDomain(cert)
	certDomain := promptString(reader, "Tên miền sử dụng cho nút (CertDomain)", defaultDomain)

	newCertCfg := map[string]any{
		"CertMode":         "file",
		"RejectUnknownSni": false,
		"CertDomain":       certDomain,
		"CertFile":         cert.CertPath,
		"KeyFile":          cert.KeyPath,
	}

	if opts, hasOpts := targetNode["Options"].(map[string]any); hasOpts {
		opts["CertConfig"] = newCertCfg
	} else {
		targetNode["CertConfig"] = newCertCfg
	}

	// Sao lưu tệp cấu hình cũ
	backupPath := fmt.Sprintf("%s.bak.%s", cfgPath, time.Now().Format("20060102-150405"))
	if oldRaw, readErr := os.ReadFile(cfgPath); readErr == nil {
		if writeErr := os.WriteFile(backupPath, oldRaw, 0644); writeErr == nil {
			fmt.Println(Warn("Đã sao lưu cấu hình cũ tại: ", backupPath))
		}
	}

	outData, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		fmt.Println(Err("Lỗi tạo JSON cấu hình: ", err))
		return
	}
	if err := os.WriteFile(cfgPath, append(outData, '\n'), 0644); err != nil {
		fmt.Println(Err("Không thể ghi tệp cấu hình: ", err))
		return
	}

	fmt.Println(Ok("Đã gắn chứng chỉ '", cert.Name, "' vào nút #", idx, " thành công!"))
	fmt.Println(Info("Nếu V2bX đang chạy, hệ thống sẽ tự tải lại sau vài giây (hoặc bạn có thể chạy 'v2bx restart')."))
}

func suggestCertDomain(c *SavedCert) string {
	if c == nil {
		return "node.example.com"
	}
	d := strings.TrimPrefix(strings.TrimSpace(c.Domain), "*.")
	if strings.Contains(d, ".") {
		return d
	}
	if strings.Contains(c.Name, ".") {
		return c.Name
	}
	if d != "" {
		return d
	}
	return "node.example.com"
}

func extractNodeField(nm map[string]any, key string) string {
	if v, ok := nm[key]; ok {
		return fmt.Sprint(v)
	}
	if apiCfg, ok := nm["ApiConfig"].(map[string]any); ok {
		if v, ok := apiCfg[key]; ok {
			return fmt.Sprint(v)
		}
	}
	return "?"
}
