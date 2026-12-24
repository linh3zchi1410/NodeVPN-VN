package cmd

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/InazumaV/V2bX/common/crypt"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/curve25519"
)

var x25519Random bool

var x25519Command = cobra.Command{
	Use:   "x25519",
	Short: "Tạo cặp khóa X25519 dùng cho VLESS Reality",
	Run: func(cmd *cobra.Command, args []string) {
		executeX25519()
	},
}

func init() {
	x25519Command.Flags().BoolVarP(&x25519Random, "random", "r", false, "Tạo cặp khóa ngẫu nhiên ngay lập tức không cần hỏi")
	command.AddCommand(&x25519Command)
}

func executeX25519() {
	var output string
	var err error
	defer func() {
		fmt.Println(output)
	}()
	var privateKey []byte
	var publicKey []byte

	useNodeInfo := false
	if !x25519Random {
		var yes string
		fmt.Print("Bạn có muốn tạo khóa dựa trên thông tin nút (Node) không? (y/N): ")
		fmt.Scanln(&yes)
		useNodeInfo = strings.ToLower(strings.TrimSpace(yes)) == "y"
	}

	if useNodeInfo {
		var key, temp string
		fmt.Print("Nhập Node ID: ")
		fmt.Scanln(&temp)
		key = strings.TrimSpace(temp)
		fmt.Print("Nhập loại nút (ví dụ: vless): ")
		fmt.Scanln(&temp)
		key += strings.ToLower(strings.TrimSpace(temp))
		fmt.Print("Nhập ApiKey (Token): ")
		fmt.Scanln(&temp)
		key += strings.TrimSpace(temp)
		privateKey = crypt.GenX25519Private([]byte(key))
	} else {
		privateKey = make([]byte, curve25519.ScalarSize)
		if _, err = rand.Read(privateKey); err != nil {
			output = Err("Lỗi tạo dữ liệu ngẫu nhiên: ", err)
			return
		}
	}
	if publicKey, err = curve25519.X25519(privateKey, curve25519.Basepoint); err != nil {
		output = Err("Lỗi tạo khóa X25519: ", err)
		return
	}
	p := base64.RawURLEncoding.EncodeToString(privateKey)
	pub := base64.RawURLEncoding.EncodeToString(publicKey)
	output = fmt.Sprintf("%s\nKhóa bí mật (Private key): %s\nKhóa công khai (Public key): %s",
		Ok("Tạo cặp khóa X25519 thành công!"), p, pub)
}
