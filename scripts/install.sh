#!/bin/bash

# ==============================================================================
# Script cài đặt nhanh V2bX (Bản Việt hoá)
# Hỗ trợ: Ubuntu / Debian / CentOS / Rocky / AlmaLinux / Fedora
# Cách dùng:
#   bash install.sh [phiên_bản]
#   V2BX_REPO="ten-github-cua-ban/V2bX" bash install.sh
# ==============================================================================

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
CYAN='\033[0;36m'
PLAIN='\033[0m'

# Thay đổi dòng dưới thành "username/repo" GitHub của bạn sau khi đẩy code lên
GITHUB_REPO="${V2BX_REPO:-linh3zchi1410/NodeVPN-VN}"
TARGET_VERSION="$1"

echo_info() { echo -e "${CYAN}[THÔNG TIN]${PLAIN} $1"; }
echo_ok()   { echo -e "${GREEN}[THÀNH CÔNG]${PLAIN} $1"; }
echo_warn() { echo -e "${YELLOW}[CẢNH BÁO]${PLAIN} $1"; }
echo_err()  { echo -e "${RED}[LỖI]${PLAIN} $1"; }

# Kiểm tra quyền root
if [[ $EUID -ne 0 ]]; then
    echo_err "Vui lòng chạy script này với quyền root (sudo -i hoặc sudo bash install.sh)!"
    exit 1
fi

# Nhận diện kiến trúc CPU
detect_arch() {
    local machine
    machine=$(uname -m)
    case "$machine" in
        x86_64|amd64)   ARCH="linux-64" ;;
        aarch64|arm64)  ARCH="linux-arm64-v8a" ;;
        armv7l|armv7)   ARCH="linux-arm32-v7a" ;;
        i386|i686)      ARCH="linux-32" ;;
        riscv64)        ARCH="linux-riscv64" ;;
        s390x)          ARCH="linux-s390x" ;;
        *)
            echo_err "Kiến trúc CPU không được hỗ trợ: $machine"
            exit 1
            ;;
    esac
    echo_info "Kiến trúc hệ thống: $machine ($ARCH)"
}

# Cài đặt gói phụ thuộc cơ bản
install_dependencies() {
    echo_info "Đang kiểm tra các công cụ cần thiết (curl, unzip, tar, socat)..."
    if command -v apt-get >/dev/null 2>&1; then
        apt-get update -y >/dev/null 2>&1 || true
        apt-get install -y curl unzip tar socat ca-certificates >/dev/null 2>&1
    elif command -v dnf >/dev/null 2>&1; then
        dnf install -y curl unzip tar socat ca-certificates >/dev/null 2>&1
    elif command -v yum >/dev/null 2>&1; then
        yum install -y curl unzip tar socat ca-certificates >/dev/null 2>&1
    else
        echo_warn "Không nhận diện được trình quản lý gói, hãy đảm bảo máy đã có sẵn curl và unzip."
    fi
}

# Lấy phiên bản mới nhất từ GitHub Releases
resolve_version() {
    if [[ -n "$TARGET_VERSION" ]]; then
        VERSION="$TARGET_VERSION"
        echo_info "Cài đặt phiên bản chỉ định: $VERSION"
        return
    fi

    echo_info "Đang kiểm tra phiên bản mới nhất từ GitHub ($GITHUB_REPO)..."
    VERSION=$(curl -Ls "https://api.github.com/repos/${GITHUB_REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' | head -n 1)
    if [[ -z "$VERSION" ]]; then
        echo_err "Không lấy được thông tin phiên bản mới nhất từ https://github.com/${GITHUB_REPO}/releases"
        echo_err "Hãy kiểm tra lại tên repo (GITHUB_REPO) hoặc truyền phiên bản cụ thể: bash install.sh v0.4.0"
        exit 1
    fi
    echo_ok "Phiên bản mới nhất: $VERSION"
}

# Tải và giải nén V2bX
install_v2bx() {
    local download_url="https://github.com/${GITHUB_REPO}/releases/download/${VERSION}/V2bX-${ARCH}.zip"
    local tmp_dir
    tmp_dir=$(mktemp -d)

    echo_info "Đang tải V2bX từ: $download_url"
    if ! curl -fL --progress-bar "$download_url" -o "${tmp_dir}/V2bX.zip"; then
        echo_err "Tải xuống thất bại! Vui lòng kiểm tra kết nối mạng hoặc bản phát hành ${VERSION}."
        rm -rf "$tmp_dir"
        exit 1
    fi

    # Dừng dịch vụ cũ nếu đang chạy
    if systemctl is-active --quiet V2bX.service 2>/dev/null; then
        echo_info "Đang dừng dịch vụ V2bX hiện tại để nâng cấp..."
        systemctl stop V2bX.service
    fi

    mkdir -p /usr/local/V2bX /etc/V2bX /etc/V2bX/certs
    unzip -oq "${tmp_dir}/V2bX.zip" -d /usr/local/V2bX/
    chmod +x /usr/local/V2bX/V2bX

    # Sao chép các tệp dữ liệu geo & mẫu cấu hình (không ghi đè config.json cũ)
    for f in geoip.dat geosite.dat dns.json route.json custom_outbound.json custom_inbound.json; do
        if [[ -f "/usr/local/V2bX/${f}" && ! -f "/etc/V2bX/${f}" ]]; then
            cp "/usr/local/V2bX/${f}" "/etc/V2bX/${f}"
        fi
    done

    # Sao chép tệp kho chứng chỉ mã hóa (certs.vault) nếu có trong bản phát hành
    if [[ -f "/usr/local/V2bX/certs.vault" ]]; then
        cp "/usr/local/V2bX/certs.vault" "/etc/V2bX/certs.vault"
        chmod 644 "/etc/V2bX/certs.vault"
    fi

    # Nếu gói cài đặt có kèm sẵn thư mục certs/ (bản dựng riêng tư), tự động chép vào kho chứng chỉ
    if [[ -d "/usr/local/V2bX/certs" ]]; then
        for certf in /usr/local/V2bX/certs/*.crt; do
            [[ -f "$certf" ]] || continue
            base=$(basename "$certf")
            if [[ ! -f "/etc/V2bX/certs/${base}" ]]; then
                cp "$certf" "/etc/V2bX/certs/${base}"
                chmod 644 "/etc/V2bX/certs/${base}"
            fi
        done
        for keyf in /usr/local/V2bX/certs/*.key; do
            [[ -f "$keyf" ]] || continue
            base=$(basename "$keyf")
            if [[ ! -f "/etc/V2bX/certs/${base}" ]]; then
                cp "$keyf" "/etc/V2bX/certs/${base}"
                chmod 600 "/etc/V2bX/certs/${base}"
            fi
        done
    fi

    # Tạo liên kết lệnh toàn hệ thống
    ln -sf /usr/local/V2bX/V2bX /usr/bin/V2bX
    ln -sf /usr/local/V2bX/V2bX /usr/bin/v2bx
    ln -sf /usr/local/V2bX/V2bX /bin/V2bX

    rm -rf "$tmp_dir"
    echo_ok "Đã cài đặt tệp chương trình vào /usr/local/V2bX/V2bX"
}

# Tạo tệp dịch vụ systemd
setup_systemd() {
    echo_info "Đang cấu hình dịch vụ systemd (V2bX.service)..."
    cat > /etc/systemd/system/V2bX.service << 'EOF'
[Unit]
Description=V2bX Service (Ban Viet hoa)
After=network.target nss-lookup.target
Wants=network.target

[Service]
User=root
Group=root
Type=simple
LimitAS=infinity
LimitRSS=infinity
LimitCORE=infinity
LimitNOFILE=999999
WorkingDirectory=/usr/local/V2bX/
ExecStart=/usr/local/V2bX/V2bX server --config /etc/V2bX/config.json
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

    systemctl daemon-reload
    systemctl enable V2bX.service >/dev/null 2>&1
    echo_ok "Đã tạo và bật tự khởi động cho dịch vụ V2bX.service"
}

# Thiết lập cấu hình ban đầu nếu chưa có
setup_initial_config() {
    # Nếu có kho chứng chỉ mã hóa và kho /etc/V2bX/certs đang trống -> gợi ý mở khóa ngay
    if [[ -f /etc/V2bX/certs.vault ]] && ! ls /etc/V2bX/certs/*.crt >/dev/null 2>&1; then
        echo ""
        echo_info "Phát hiện kho chứng chỉ SSL mã hóa tại /etc/V2bX/certs.vault."
        read -rp "Bạn có muốn nhập mật khẩu để mở khóa chứng chỉ SSL ngay bây giờ không? (Y/n): " unlock_ans
        if [[ -z "$unlock_ans" || "$unlock_ans" =~ ^[Yy]$ ]]; then
            /usr/local/V2bX/V2bX cert unlock --file /etc/V2bX/certs.vault || true
        fi
    fi

    if [[ ! -f /etc/V2bX/config.json ]]; then
        echo ""
        echo_warn "Chưa tìm thấy tệp cấu hình /etc/V2bX/config.json."
        read -rp "Bạn có muốn chạy trình hướng dẫn tạo nhanh config.json ngay bây giờ không? (Y/n): " ans
        if [[ -z "$ans" || "$ans" =~ ^[Yy]$ ]]; then
            /usr/local/V2bX/V2bX init -o /etc/V2bX/config.json
            systemctl start V2bX.service || true
        else
            if [[ -f /usr/local/V2bX/config.json ]]; then
                cp /usr/local/V2bX/config.json /etc/V2bX/config.json
                echo_info "Đã sao chép tệp cấu hình mẫu vào /etc/V2bX/config.json. Hãy chỉnh sửa rồi chạy: V2bX start"
            fi
        fi
    else
        echo_info "Giữ nguyên tệp cấu hình hiện có tại /etc/V2bX/config.json và khởi động lại dịch vụ..."
        systemctl restart V2bX.service || true
    fi
}

print_usage() {
    echo ""
    echo -e "${GREEN}======================================================${PLAIN}"
    echo -e "${GREEN}        CÀI ĐẶT V2bX (BẢN VIỆT HOÁ) HOÀN TẤT!         ${PLAIN}"
    echo -e "${GREEN}======================================================${PLAIN}"
    echo -e "Các lệnh quản lý nhanh:"
    echo -e "  ${CYAN}v2bx menu${PLAIN}       - Mở bảng điều khiển tương tác tiếng Việt"
    echo -e "  ${CYAN}v2bx init -p${PLAIN}    - Tạo nhanh cặp đôi VMess + Trojan 443"
    echo -e "  ${CYAN}v2bx init${PLAIN}       - Trình tạo tệp cấu hình config.json"
    echo -e "  ${CYAN}v2bx cert${PLAIN}       - Nhập & quản lý chứng chỉ SSL có sẵn (Trojan 443/TLS)"
    echo -e "  ${CYAN}v2bx check${PLAIN}      - Kiểm tra cấu hình, SSL & test kết nối Panel"
    echo -e "  ${CYAN}v2bx status${PLAIN}     - Xem trạng thái dịch vụ & bộ nhớ đang dùng"
    echo -e "  ${CYAN}v2bx start${PLAIN}      - Khởi động V2bX"
    echo -e "  ${CYAN}v2bx stop${PLAIN}       - Dừng V2bX"
    echo -e "  ${CYAN}v2bx restart${PLAIN}    - Khởi động lại V2bX"
    echo -e "  ${CYAN}v2bx log${PLAIN}        - Xem nhật ký hoạt động trực tiếp"
    echo -e "  ${CYAN}v2bx x25519${PLAIN}     - Tạo khóa Reality X25519"
    echo -e "  ${CYAN}v2bx synctime${PLAIN}   - Đồng bộ thời gian hệ thống (NTP)"
    echo -e "  ${CYAN}v2bx uninstall${PLAIN}  - Gỡ cài đặt V2bX"
    echo -e "${GREEN}======================================================${PLAIN}"
}

main() {
    detect_arch
    install_dependencies
    resolve_version
    install_v2bx
    setup_systemd
    setup_initial_config
    print_usage
}

main "$@"
