package cmd

import (
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/InazumaV/V2bX/conf"
	vCore "github.com/InazumaV/V2bX/core"
	"github.com/InazumaV/V2bX/limiter"
	"github.com/InazumaV/V2bX/node"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	config string
	watch  bool
)

var serverCommand = cobra.Command{
	Use:   "server",
	Short: "Chạy máy chủ V2bX",
	Run:   serverHandle,
	Args:  cobra.NoArgs,
}

func init() {
	serverCommand.PersistentFlags().
		StringVarP(&config, "config", "c",
			"/etc/V2bX/config.json", "Đường dẫn tệp cấu hình (config.json)")
	serverCommand.PersistentFlags().
		BoolVarP(&watch, "watch", "w",
			true, "Tự động theo dõi và tải lại khi tệp cấu hình thay đổi")
	command.AddCommand(&serverCommand)
}

func serverHandle(_ *cobra.Command, _ []string) {
	showVersion()
	c := conf.New()
	err := c.LoadFromPath(config)
	if err != nil {
		log.WithField("err", err).Error("Tải tệp cấu hình thất bại")
		return
	}
	switch c.LogConfig.Level {
	case "debug":
		log.SetLevel(log.DebugLevel)
	case "info":
		log.SetLevel(log.InfoLevel)
	case "warn":
		log.SetLevel(log.WarnLevel)
	case "error":
		log.SetLevel(log.ErrorLevel)
	}
	if c.LogConfig.Output != "" {
		f, err := os.OpenFile(c.LogConfig.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			log.WithField("err", err).Error("Mở tệp nhật ký thất bại, chuyển sang xuất ra màn hình (stdout)")
		} else {
			log.SetOutput(f)
		}
	}
	limiter.Init()
	log.Info("Đang khởi động V2bX...")
	vc, err := vCore.NewCore(c.CoresConfig)
	if err != nil {
		log.WithField("err", err).Error("Khởi tạo nhân (core) thất bại")
		return
	}
	err = vc.Start()
	if err != nil {
		log.WithField("err", err).Error("Khởi chạy nhân (core) thất bại")
		return
	}
	defer vc.Close()
	log.Info("Nhân ", vc.Type(), " đã khởi động")
	nodes := node.New()
	err = nodes.Start(c.NodeConfig, vc)
	if err != nil {
		log.WithField("err", err).Error("Khởi chạy các nút (nodes) thất bại")
		return
	}
	log.Info("Tất cả các nút đã khởi động thành công")
	xdns := os.Getenv("XRAY_DNS_PATH")
	sdns := os.Getenv("SING_DNS_PATH")
	if watch {
		err = c.Watch(config, xdns, sdns, func() {
			nodes.Close()
			err = vc.Close()
			if err != nil {
				log.WithField("err", err).Error("Khởi động lại nút thất bại")
				return
			}
			vc, err = vCore.NewCore(c.CoresConfig)
			if err != nil {
				log.WithField("err", err).Error("Khởi tạo lại nhân (core) thất bại")
				return
			}
			err = vc.Start()
			if err != nil {
				log.WithField("err", err).Error("Khởi chạy lại nhân (core) thất bại")
				return
			}
			log.Info("Nhân ", vc.Type(), " đã khởi động lại")
			err = nodes.Start(c.NodeConfig, vc)
			if err != nil {
				log.WithField("err", err).Error("Khởi chạy lại các nút thất bại")
				return
			}
			log.Info("Các nút đã khởi động lại thành công")
			runtime.GC()
		})
		if err != nil {
			log.WithField("err", err).Error("Bắt đầu theo dõi tệp cấu hình thất bại")
			return
		}
	}
	// giải phóng bộ nhớ
	runtime.GC()
	// chờ tín hiệu thoát
	{
		osSignals := make(chan os.Signal, 1)
		signal.Notify(osSignals, syscall.SIGINT, syscall.SIGTERM)
		<-osSignals
	}
}
