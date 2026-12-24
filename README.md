# V2bX (Bản Việt Hoá)

Máy chủ nút (node backend) đa nhân dành cho **V2Board / Xboard**, hỗ trợ đầy đủ các giao thức **VMess, VLESS (XTLS/Reality), Trojan, Shadowsocks, Hysteria1/2, TUIC, AnyTLS**.

> **Nguồn gốc & Giấy phép:** Dự án này là bản Việt hoá và bổ sung tính năng tiện ích dựa trên mã nguồn mở gốc **V2bX** ([InazumaV/V2bX](https://github.com/InazumaV/V2bX) / [wyx2685/V2bX](https://github.com/wyx2685/V2bX)), được phát hành theo cùng giấy phép mã nguồn mở **MPL-2.0** (xem tệp [LICENSE](LICENSE)).

---

## Điểm nổi bật của bản Việt Hoá

Ngoài toàn bộ tính năng của V2bX gốc, phiên bản này được Việt hoá đầy đủ giao diện dòng lệnh (CLI), nhật ký vận hành (logs), và bổ sung thêm nhiều tiện ích thực tế cho người quản trị VPS:

* **Việt hoá toàn diện:** Toàn bộ lệnh CLI, thông báo trạng thái, log đồng bộ người dùng/lưu lượng/chứng chỉ và tài liệu hướng dẫn đều bằng tiếng Việt dễ hiểu.
* **Bảng điều khiển tương tác (`V2bX menu`):** Giao diện menu tiếng Việt tích hợp thẳng trong chương trình — không cần nhớ câu lệnh phức tạp.
* **Trình tạo cấu hình nhanh (`V2bX init`):** Hướng dẫn từng bước tạo tệp `config.json` chuẩn chỉnh (hỗ trợ nhiều nhân, nhiều nút, tự động sao lưu cấu hình cũ trước khi ghi đè). Khi tạo nút **Trojan 443** hoặc các giao thức TLS, có thể chọn thẳng chứng chỉ đã nhập sẵn trong kho.
* **Quản lý & nhập chứng chỉ SSL có sẵn (`V2bX cert`):** Hỗ trợ dán trực tiếp nội dung PEM (Certificate & Private Key) vào terminal hoặc nhập từ tệp trên VPS, **tự động kiểm tra xem cert và key có khớp nhau không & đọc ngày hết hạn**, lưu gọn vào `/etc/V2bX/certs/` (khóa riêng chuẩn quyền `0600`), và hỗ trợ gắn trực tiếp vào nút có sẵn trong `config.json` (`V2bX cert bind`).
* **Kiểm tra cấu hình & kết nối Panel (`V2bX check`):** Kiểm tra cú pháp `config.json`, xác thực chứng chỉ SSL (`CertMode: file`) và **thử kết nối API trực tiếp tới V2Board/Xboard** (đo độ trễ, hiển thị cổng, loại bảo mật, số người dùng đồng bộ được) trước khi khởi chạy.
* **Xem trạng thái chi tiết (`V2bX status`):** Hiển thị trạng thái dịch vụ, PID, lượng RAM đang tiêu thụ, thời gian hoạt động và số lượng nút đang cấu hình.
* **Nâng cấp tiện ích có sẵn:**
  * `V2bX enable` / `V2bX disable`: Bật/tắt tự khởi động cùng VPS.
  * `V2bX log -n 100 --no-follow`: Tùy chọn số dòng log và chế độ in nhanh không treo terminal.
  * `V2bX x25519 --random`: Tạo nhanh cặp khóa Reality không cần nhập tay.
  * `V2bX synctime`: Tự động thử nhiều máy chủ NTP dự phòng (bao gồm `vn.pool.ntp.org`) nếu máy chủ mặc định bị lỗi.
* **Sửa một số lỗi ở bản gốc:**
  * Sửa lỗi trong lệnh `uninstall` (bản gốc thiếu `return` khi người dùng chọn hủy).
  * Sửa lỗi trong lệnh `start` (bản gốc thiếu `return` khi dịch vụ đã chạy).
  * Sửa lỗi gán nhầm `PullInterval` thay vì `PushInterval` khi cập nhật chu kỳ báo cáo lưu lượng.
  * Đổi múi giờ mặc định trong `Dockerfile` sang Việt Nam (`Asia/Ho_Chi_Minh`).

---

## Tính năng cốt lõi

| Tính năng | V2Ray (VMess/VLESS) | Trojan | Shadowsocks | Hysteria 1/2 |
| --- | :---: | :---: | :---: | :---: |
| Tự động xin chứng chỉ TLS (HTTP/DNS) | ✓ | ✓ | ✓ | ✓ |
| Tự động gia hạn chứng chỉ TLS | ✓ | ✓ | ✓ | ✓ |
| Thống kê số thiết bị trực tuyến | ✓ | ✓ | ✓ | ✓ |
| Quy tắc kiểm duyệt (chặn tên miền/giao thức) | ✓ | ✓ | ✓ | ✓ |
| Tùy chỉnh DNS & Định tuyến (Routing) | ✓ | ✓ | ✓ | ✓ |
| Giới hạn số IP trực tuyến | ✓ | ✓ | ✓ | ✓ |
| Giới hạn số kết nối | ✓ | ✓ | ✓ | ✓ |
| Giới hạn IP xuyên nút (qua Panel) | ✓ | ✓ | ✓ | ✓ |
| Giới hạn băng thông theo người dùng | ✓ | ✓ | ✓ | ✓ |
| Tự động tải lại khi sửa `config.json` | ✓ | ✓ | ✓ | ✓ |

---

## Cài đặt nhanh trên VPS (Linux)

### 1. Cài đặt bằng script một chạm

Dự án đã tích hợp sẵn script cài đặt tiếng Việt tại `scripts/install.sh`. Sau khi đẩy mã nguồn lên kho GitHub của bạn và tạo bản phát hành (**Release**), sửa biến `GITHUB_REPO` trong `scripts/install.sh` (hoặc truyền biến `V2BX_REPO`), sau đó chạy trên VPS:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/linh3zchi1410/NodeVPN-VN/main/scripts/install.sh)
```

Hoặc chỉ định trực tiếp repo:

```bash
V2BX_REPO="linh3zchi1410/NodeVPN-VN" bash scripts/install.sh
```

### 2. Các lệnh quản lý thường dùng

```bash
v2bx menu                  # Mở bảng điều khiển tương tác bằng tiếng Việt
v2bx init --pair           # Tạo nhanh cặp đôi 2 nút VMess + Trojan (443) trên cùng 1 VPS
v2bx init                  # Tạo tệp cấu hình /etc/V2bX/config.json (chọn cặp đôi hoặc tùy chỉnh)
v2bx cert                  # Mở menu nhập & quản lý chứng chỉ SSL có sẵn
v2bx cert import           # Nhập nhanh chứng chỉ SSL & Key (dán PEM hoặc --cert / --key)
v2bx cert unlock           # Giải mã kho chứng chỉ certs.vault bằng mật khẩu vào /etc/V2bX/certs/
v2bx cert pack             # Đóng gói & mã hóa AES-256-GCM kho chứng chỉ thành tệp certs.vault
v2bx cert list             # Xem danh sách chứng chỉ SSL đã nhập và hạn sử dụng
v2bx cert bind             # Gắn chứng chỉ đã nhập vào nút (ví dụ Trojan 443) trong config.json
v2bx check                 # Kiểm tra tệp cấu hình, SSL và thử kết nối API tới Panel
v2bx status                # Xem trạng thái dịch vụ, PID và bộ nhớ đang dùng
v2bx start                 # Khởi động dịch vụ V2bX
v2bx stop                  # Dừng dịch vụ V2bX
v2bx restart               # Khởi động lại dịch vụ V2bX
v2bx enable / disable      # Bật / tắt tự khởi động cùng hệ thống
v2bx log                   # Xem nhật ký trực tiếp (thêm -n 100 --no-follow để in nhanh)
v2bx x25519                # Tạo cặp khóa Reality X25519 (thêm -r để tạo ngẫu nhiên nhanh)
v2bx synctime              # Đồng bộ thời gian hệ thống qua NTP
v2bx version               # Xem phiên bản và các nhân hỗ trợ
v2bx uninstall             # Gỡ cài đặt hoàn toàn V2bX
```

### 3. Quy trình nhanh để tạo cặp nút VMess + Trojan 443 dùng chứng chỉ SSL có sẵn

1. Nhập chứng chỉ SSL và Private Key của bạn vào kho `/etc/V2bX/certs/` (có thể dán trực tiếp từ Cloudflare Origin CA / ZeroSSL, hoặc chép sẵn 2 file `.crt` và `.key` vào `/etc/V2bX/certs/`):
   ```bash
   v2bx cert import
   ```
   *(Hoặc nhập nhanh từ 2 tệp đã upload lên VPS: `v2bx cert import --name jp.vpn5g.online --cert /root/jp.vpn5g.online.crt --key /root/jp.vpn5g.online.key`)*
2. Chạy chế độ tạo nhanh cặp đôi **VMess + Trojan 443** (chỉ cần nhập `ApiHost` và `ApiKey` **1 lần**, nhập NodeID của VMess, nhập NodeID của Trojan, rồi bấm số `1` chọn chứng chỉ trong kho):
   ```bash
   v2bx init --pair
   ```
3. Kiểm tra lại toàn bộ SSL + kết nối Panel cho cả 2 nút rồi khởi động:
   ```bash
   v2bx check && v2bx restart
   ```

> **Lưu ý bảo mật & Cách mang chứng chỉ theo GitHub Public an toàn (Kho mã hóa `.vault`):**
> * Không bao giờ đẩy tệp khóa riêng (`.key`) dạng trần lên kho GitHub **công khai (Public)** (`.gitignore` đã tự chặn `certs/*.key`, `certs/*.crt`).
> * Nếu muốn mang sẵn chứng chỉ theo repo Public để cài nhanh trên nhiều VPS Ubuntu:
>   1. Trên máy tính của bạn, đặt các cặp `<domain>.crt` + `<domain>.key` vào thư mục `certs/` rồi chạy:
>      ```bash
>      node scripts/pack-cert.mjs
>      ```
>      Nhập mật khẩu bí mật của riêng bạn -> hệ thống tạo tệp `certs/certs.vault` đã mã hóa **scrypt + AES-256-GCM**.
>   2. Đẩy code lên GitHub Public (chỉ `certs/certs.vault` được đẩy lên và tự động đóng gói vào bản Release).
>   3. Trên VPS Ubuntu, khi chạy `install.sh` (hoặc `v2bx cert unlock`), chỉ cần gõ mật khẩu của bạn là toàn bộ chứng chỉ tự giải mã vào `/etc/V2bX/certs/`!

---

## Hướng dẫn biên dịch (Build)

Yêu cầu **Go 1.25+** (hỗ trợ `GOEXPERIMENT=jsonv2`):

```bash
# Dùng tham số -tags để chọn nhân cần biên dịch (xray, sing, hysteria2)
GOEXPERIMENT=jsonv2 go build -v -o build_assets/V2bX \
  -tags "sing xray hysteria2 with_quic with_grpc with_utls with_wireguard with_acme with_gvisor" \
  -trimpath \
  -ldflags "-X 'github.com/InazumaV/V2bX/cmd.version=v0.4.0-vn' -s -w -buildid="
```

> **Tự động build trên GitHub Actions:** Repo đã có sẵn workflow `.github/workflows/release.yml`. Khi bạn đẩy code lên GitHub và tạo một **Release** mới (ví dụ tag `v0.4.0-vn`), GitHub Actions sẽ tự động biên dịch sẵn tệp `.zip` cho đầy đủ các hệ điều hành/CPU (Linux amd64, arm64, Windows, macOS...).

---

## Lưu ý khi tự phát hành lên GitHub

1. Giữ nguyên tệp `LICENSE` (**MPL-2.0**) và thông tin nguồn dự án gốc để tuân thủ đúng giấy phép mã nguồn mở.
2. Trong `cmd/install_linux.go`, thay hằng số `defaultInstallScriptURL` bằng đường dẫn raw tới `scripts/install.sh` trên kho GitHub của bạn để lệnh `v2bx update` luôn cập nhật đúng bản Việt hoá của bạn.
3. Trong `scripts/install.sh`, đổi `GITHUB_REPO` mặc định sang `<username>/<repo>` của bạn.

---

## Miễn trừ trách nhiệm

* Dự án được cung cấp phục vụ mục đích học tập, nghiên cứu và quản trị hạ tầng mạng hợp pháp.
* Người sử dụng tự chịu trách nhiệm tuân thủ pháp luật tại quốc gia/khu vực của mình khi triển khai và vận hành.

## Cảm ơn (Credits)

* [V2bX gốc (InazumaV / wyx2685)](https://github.com/wyx2685/V2bX)
* [Project X (Xray-core)](https://github.com/XTLS/)
* [sing-box (SagerNet)](https://github.com/SagerNet/sing-box)
* [Hysteria (apernet)](https://github.com/apernet/hysteria)
* [V2Fly](https://github.com/v2fly)
* [XrayR](https://github.com/XrayR/XrayR)
