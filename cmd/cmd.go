package cmd

import (
	log "github.com/sirupsen/logrus"

	_ "github.com/InazumaV/V2bX/core/imports"
	"github.com/spf13/cobra"
)

var command = &cobra.Command{
	Use:   "V2bX",
	Short: "V2bX - Máy chủ nút đa nhân cho V2Board / Xboard (Bản Việt hoá)",
	Long:  "V2bX là máy chủ nút (node backend) đa nhân (Xray, Sing-box, Hysteria2) dành cho V2Board / Xboard, phiên bản Việt hoá kèm công cụ quản lý tiện lợi.",
}

func Run() {
	err := command.Execute()
	if err != nil {
		log.WithField("err", err).Error("Thực thi lệnh thất bại")
	}
}
