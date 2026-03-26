package conf

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// 设置日志级别
func SetLogLevel() {
	if viper.IsSet("log.level") {
		if level, err := logrus.ParseLevel(viper.GetString("log.level")); err != nil {
			fmt.Println("Parse log level error: ", err)
			logrus.SetLevel(logrus.InfoLevel)
		} else {
			logrus.SetLevel(level)
			fmt.Println("Log level change to:", level)
		}
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
}
