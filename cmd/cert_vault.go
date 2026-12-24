package cmd

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/scrypt"
)

const (
	vaultFormatVersion = 1
	vaultScryptN       = 32768
	vaultScryptR       = 8
	vaultScryptP       = 1
	vaultKeyLen        = 32
	vaultSaltLen       = 16
	vaultNonceLen      = 12
)

type certVaultFile struct {
	Version    int    `json:"version"`
	KDF        string `json:"kdf"`
	N          int    `json:"n"`
	R          int    `json:"r"`
	P          int    `json:"p"`
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

type certVaultPayload struct {
	Certs []certVaultEntry `json:"certs"`
}

type certVaultEntry struct {
	Name    string `json:"name"`
	CertPEM string `json:"cert_pem"`
	KeyPEM  string `json:"key_pem"`
}

var (
	vaultFileFlag     string
	vaultURLFlag      string
	vaultOutFlag      string
	vaultPasswordFlag string
)

var certPackCommand = cobra.Command{
	Use:   "pack",
	Short: "Đóng gói & mã hóa (AES-256-GCM) toàn bộ chứng chỉ thành 1 tệp .vault an toàn để up GitHub Public",
	Run: func(_ *cobra.Command, _ []string) {
		reader := bufio.NewReader(os.Stdin)
		runCertPackFlow(reader, certDirFlag, vaultOutFlag, vaultPasswordFlag)
	},
	Args: cobra.NoArgs,
}

var certUnlockCommand = cobra.Command{
	Use:   "unlock",
	Short: "Giải mã tệp certs.vault bằng mật khẩu và bung chứng chỉ vào kho /etc/V2bX/certs/",
	Run: func(_ *cobra.Command, _ []string) {
		reader := bufio.NewReader(os.Stdin)
		runCertUnlockFlow(reader, certDirFlag, vaultFileFlag, vaultURLFlag, vaultPasswordFlag)
	},
	Args: cobra.NoArgs,
}

func init() {
	certPackCommand.Flags().StringVarP(&vaultOutFlag, "out", "o", "certs.vault", "Đường dẫn lưu tệp kho đã mã hóa (.vault)")
	certPackCommand.Flags().StringVarP(&vaultPasswordFlag, "password", "p", "", "Mật khẩu mã hóa (để trống sẽ hỏi tương tác)")

	certUnlockCommand.Flags().StringVarP(&vaultFileFlag, "file", "f", "", "Đường dẫn tệp .vault (để trống sẽ tự tìm ở /etc/V2bX/certs.vault)")
	certUnlockCommand.Flags().StringVarP(&vaultURLFlag, "url", "u", "", "Link tải trực tiếp tệp certs.vault (ví dụ raw GitHub URL)")
	certUnlockCommand.Flags().StringVarP(&vaultPasswordFlag, "password", "p", "", "Mật khẩu giải mã (để trống sẽ hỏi tương tác)")

	certCommand.AddCommand(&certPackCommand)
	certCommand.AddCommand(&certUnlockCommand)
}

func findDefaultVaultFile() string {
	candidates := []string{
		"/etc/V2bX/certs.vault",
		"/usr/local/V2bX/certs.vault",
		"certs.vault",
		filepath.Join("certs", "certs.vault"),
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

func encryptCertVault(payload *certVaultPayload, password string) ([]byte, error) {
	if len(password) < 4 {
		return nil, fmt.Errorf("mật khẩu quá ngắn (cần ít nhất 4 ký tự)")
	}
	plainBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("lỗi tạo dữ liệu kho: %w", err)
	}

	salt := make([]byte, vaultSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("lỗi tạo salt ngẫu nhiên: %w", err)
	}

	key, err := scrypt.Key([]byte(password), salt, vaultScryptN, vaultScryptR, vaultScryptP, vaultKeyLen)
	if err != nil {
		return nil, fmt.Errorf("lỗi dẫn xuất khóa scrypt: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("lỗi khởi tạo AES: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("lỗi khởi tạo AES-GCM: %w", err)
	}

	nonce := make([]byte, vaultNonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("lỗi tạo nonce ngẫu nhiên: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, plainBytes, nil)

	vf := certVaultFile{
		Version:    vaultFormatVersion,
		KDF:        "scrypt",
		N:          vaultScryptN,
		R:          vaultScryptR,
		P:          vaultScryptP,
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
	}
	out, err := json.MarshalIndent(vf, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func decryptCertVault(raw []byte, password string) (*certVaultPayload, error) {
	var vf certVaultFile
	if err := json.Unmarshal(raw, &vf); err != nil {
		return nil, fmt.Errorf("tệp vault không hợp lệ: %w", err)
	}
	if vf.Version != vaultFormatVersion || vf.KDF != "scrypt" {
		return nil, fmt.Errorf("định dạng vault không được hỗ trợ (version=%d, kdf=%s)", vf.Version, vf.KDF)
	}

	salt, err := base64.StdEncoding.DecodeString(vf.Salt)
	if err != nil {
		return nil, fmt.Errorf("lỗi giải mã salt: %w", err)
	}
	nonce, err := base64.StdEncoding.DecodeString(vf.Nonce)
	if err != nil {
		return nil, fmt.Errorf("lỗi giải mã nonce: %w", err)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(vf.Ciphertext)
	if err != nil {
		return nil, fmt.Errorf("lỗi giải mã ciphertext: %w", err)
	}

	key, err := scrypt.Key([]byte(password), salt, vf.N, vf.R, vf.P, vaultKeyLen)
	if err != nil {
		return nil, fmt.Errorf("lỗi dẫn xuất khóa scrypt: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("lỗi khởi tạo AES: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("lỗi khởi tạo AES-GCM: %w", err)
	}

	plainBytes, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("sai mật khẩu hoặc tệp vault đã bị sửa đổi")
	}

	var payload certVaultPayload
	if err := json.Unmarshal(plainBytes, &payload); err != nil {
		return nil, fmt.Errorf("lỗi đọc dữ liệu chứng chỉ sau khi giải mã: %w", err)
	}
	return &payload, nil
}

func runCertPackFlow(reader *bufio.Reader, certDir string, outPath string, password string) {
	certs := listSavedCerts(certDir)
	if len(certs) == 0 {
		fmt.Println(Err("Không tìm thấy chứng chỉ hợp lệ nào trong ", certDir))
		return
	}

	var payload certVaultPayload
	for _, c := range certs {
		if !c.Valid {
			fmt.Println(Warn("Bỏ qua chứng chỉ bị lỗi: ", c.Name))
			continue
		}
		crtBytes, err1 := os.ReadFile(c.CertPath)
		keyBytes, err2 := os.ReadFile(c.KeyPath)
		if err1 != nil || err2 != nil {
			continue
		}
		payload.Certs = append(payload.Certs, certVaultEntry{
			Name:    c.Name,
			CertPEM: string(crtBytes),
			KeyPEM:  string(keyBytes),
		})
	}
	if len(payload.Certs) == 0 {
		fmt.Println(Err("Không có chứng chỉ hợp lệ nào để đóng gói."))
		return
	}

	if outPath == "" {
		outPath = promptString(reader, "Đường dẫn lưu tệp mã hóa", "certs.vault")
	}

	pw := password
	if pw == "" {
		pw = promptString(reader, "Nhập mật khẩu bảo vệ kho chứng chỉ (ít nhất 4 ký tự)", "")
		pw2 := promptString(reader, "Nhập lại mật khẩu để xác nhận", "")
		if pw != pw2 {
			fmt.Println(Err("Hai lần nhập mật khẩu không khớp nhau!"))
			return
		}
	}

	encData, err := encryptCertVault(&payload, pw)
	if err != nil {
		fmt.Println(Err("Mã hóa thất bại: ", err))
		return
	}

	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}
	if err := os.WriteFile(outPath, encData, 0644); err != nil {
		fmt.Println(Err("Không thể ghi tệp vault: ", err))
		return
	}

	fmt.Println(Ok(fmt.Sprintf("Đã mã hóa thành công %d chứng chỉ (AES-256-GCM) vào: %s", len(payload.Certs), outPath)))
	fmt.Println(Info("Bạn có thể đẩy tệp này lên GitHub Public an toàn; lên VPS chỉ cần chạy 'v2bx cert unlock' rồi nhập mật khẩu."))
}

func runCertUnlockFlow(reader *bufio.Reader, certDir string, filePath string, url string, password string) int {
	var raw []byte
	var err error

	if url != "" {
		fmt.Println(Info("Đang tải tệp kho chứng chỉ từ: ", url))
		client := &http.Client{Timeout: 20 * time.Second}
		resp, reqErr := client.Get(url)
		if reqErr != nil {
			fmt.Println(Err("Tải tệp vault thất bại: ", reqErr))
			return 0
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			fmt.Println(Err(fmt.Sprintf("Máy chủ trả về mã lỗi HTTP %d khi tải tệp vault", resp.StatusCode)))
			return 0
		}
		raw, err = io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println(Err("Lỗi đọc dữ liệu tải về: ", err))
			return 0
		}
	} else {
		target := filePath
		if target == "" {
			target = findDefaultVaultFile()
		}
		if target == "" {
			target = promptString(reader, "Nhập đường dẫn tệp certs.vault (hoặc URL https://...)", "/etc/V2bX/certs.vault")
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
				return runCertUnlockFlow(reader, certDir, "", target, password)
			}
		}
		fmt.Println(Info("Đang đọc kho chứng chỉ mã hóa: ", target))
		raw, err = os.ReadFile(target)
		if err != nil {
			fmt.Println(Err("Không đọc được tệp vault ", target, ": ", err))
			return 0
		}
	}

	pw := password
	if pw == "" {
		pw = promptString(reader, "Nhập mật khẩu giải mã kho chứng chỉ", "")
	}
	if pw == "" {
		fmt.Println(Err("Chưa nhập mật khẩu giải mã."))
		return 0
	}

	fmt.Println(Info("Đang giải mã kho chứng chỉ..."))
	payload, err := decryptCertVault(raw, pw)
	if err != nil {
		fmt.Println(Err("Giải mã thất bại: ", err))
		return 0
	}

	unlocked := 0
	for _, item := range payload.Certs {
		saved, saveErr := saveValidatedCert(certDir, item.Name, []byte(item.CertPEM), []byte(item.KeyPEM))
		if saveErr != nil {
			fmt.Println(Warn("Bỏ qua chứng chỉ ", item.Name, " do lỗi: ", saveErr))
			continue
		}
		printCertDetail(saved)
		unlocked++
	}

	if unlocked > 0 {
		fmt.Println(Ok(fmt.Sprintf("\n=> Đã mở khóa thành công %d chứng chỉ vào %s!", unlocked, certDir)))
	} else {
		fmt.Println(Warn("Không giải mã được chứng chỉ hợp lệ nào."))
	}
	return unlocked
}
