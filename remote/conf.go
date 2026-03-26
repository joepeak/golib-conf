package remote

import (
	"fmt"

	conf "github.com/joepeak/golib-conf"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
)

func init() {

	/*
		Viper配置键不区分大小写, Viper读取配置顺序（优先级从高到低）:
		1. explicit call to Set   //显式设置
		2. flag					  //命令行
		3. env                    //环境变量
		4. config                 //配置文件
		5. key/value store        //远程K/V存储
		6. default                //默认值
	*/

	//设置环境变量
	viper.AutomaticEnv()      //检查所有环境变量
	viper.SetEnvPrefix("APP") //设置环境变量前缀

	// 读取环境变量
	consulUrl := viper.GetString("consul_url")
	confKey := viper.GetString("conf_key")

	fmt.Println("consulUrl: ", consulUrl, " confKey: ", confKey)
	if consulUrl == "" || confKey == "" {
		panic("consul_url or conf_key is empty")
	}

	viper.AddRemoteProvider("consul", consulUrl, confKey)
	viper.SetConfigType("yaml") // 需要显示设置成yaml

	if err := viper.ReadRemoteConfig(); err != nil {
		fmt.Println("Read remote config error:", err)
	}

	// 配置监听，在修改配置时候，会自动检查并做对应的回调事件处理
	if err := viper.WatchRemoteConfig(); err != nil {
		fmt.Println("Watch remote config error:", err)
	} else {
		fmt.Println("Remote config changed")
		conf.SetLogLevel()
	}

	// 日志配置
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// 日志配置
	conf.SetLogLevel()
}
