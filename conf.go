package conf

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"

	"github.com/duke-git/lancet/v2/fileutil"
	"github.com/fsnotify/fsnotify"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	RequestIDKey = "X-Request-ID"
)

var (
	requestIDHook *RequestIDHook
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

	//1、设置命令行
	if !pflag.CommandLine.HasFlags() {
		pflag.String("confpath", "conf", "path to look for the config file in")
		pflag.String("confname", "app", "name of config file (without extension)")
		pflag.String("conftype", "yml", "type of config file")
		pflag.String("mode", "", "run mode")
		pflag.String("prefix", "APP", "env var prefix")
		pflag.Parse() //解析
		viper.BindPFlags(pflag.CommandLine)
	}

	confPath := viper.GetString("confpath")
	confName := viper.GetString("confname")
	confType := viper.GetString("conftype")
	mode := viper.GetString("mode")
	prefix := viper.GetString("prefix")

	// 配置文件目录
	dir, _ := os.Getwd()
	file, _ := exec.LookPath(os.Args[0])

	fmt.Println("exec path:", file)

	fmt.Println("cli-confPath: ", confPath, " confName: ", confName, " confType: ", confType, " mode: ", mode, " prefix: ", prefix)

	//2、设置环境变量
	viper.AutomaticEnv()       //检查所有环境变量
	viper.SetEnvPrefix(prefix) //设置环境变量前缀

	//3、读取app.yml配置文件

	// conf路径存在才增加
	if ok := fileutil.IsExist(path.Join(dir, confPath)); ok {
		viper.AddConfigPath(confPath) //添加配置文件查找路径
	}

	viper.AddConfigPath(".") // 添加当前路径

	hasConfigFile := false

	if ok := fileutil.IsExist(path.Join(dir, confPath, confName+"."+confType)); ok {
		hasConfigFile = true
		viper.SetConfigName(confName) //设置配置文件名称(不包含后缀)
		viper.SetConfigType(confType) //设置配置文件类型

		//读取配置文件
		if err := viper.ReadInConfig(); err != nil {
			panic("Fatal error config file: " + err.Error())
		}
	}

	//4、设置默认值
	//viper.SetDefault("mode", "prod")

	//5、读取其它配置文件
	mode = viper.GetString("mode")
	fmt.Println("Final conf mode: ", mode)

	if len(mode) > 0 {
		if ok := fileutil.IsExist(path.Join(dir, confPath, confName+"."+mode+"."+confType)); ok {
			hasConfigFile = true

			viper.SetConfigName(confName + "." + mode)

			if err := viper.ReadInConfig(); err != nil {
				panic("Fatal error config file: " + err.Error())
			}
		}
	}

	// 配置监听，在修改配置时候，会自动检查并做对应的回调事件处理
	if hasConfigFile {
		viper.WatchConfig()
		viper.OnConfigChange(func(e fsnotify.Event) {
			fmt.Println("Config file changed:", e.Name)

			// 重新设置日志级别
			SetLogLevel()
		})
	}

	// 日志配置
	SetLogLevel()

	//logrus.SetFormatter(&customFormatter{&logrus.JSONFormatter{}})
	logrus.SetFormatter(&customFormatter{})
	logrus.SetReportCaller(true) // 是否显示调用日志的文件名和行号

	requestIDHook = &RequestIDHook{Ctx: context.TODO()}
	logrus.AddHook(requestIDHook) // 绑定 Hook

	// 输出配置
	var writers []io.Writer

	if viper.GetBool("log.outputConsole") {
		writers = append(writers, os.Stdout)
	}

	if viper.GetBool("log.outputFile") {
		// 创建日志文件夹
		if err := os.MkdirAll("logs", os.ModePerm); err != nil {
			panic("Create logs folder error: " + err.Error())
		}

		rl, _ := rotatelogs.New("logs/app.%Y%m%d.log") // 每天一个日志文件
		writers = append(writers, rl)
	}

	mw := io.MultiWriter(writers...)

	logrus.SetOutput(mw)
}

type customFormatter struct {
	logrus.Formatter
}

// func (f *customFormatter) Format(entry *logrus.Entry) ([]byte, error) {
// 	// 如果 message 字段为空，使用 msg 字段的值填充 message
// 	if entry.Data["message"] == nil {
// 		entry.Data["message"] = entry.Message // 使用 entry.Message 而不是 entry.Data["msg"]
// 	}

// 	// 删除默认的 msg 字段
// 	delete(entry.Data, "msg")

// 	return f.Formatter.Format(entry)
// }

func (f *customFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	// 复制 entry.Data，避免修改原始数据
	data := make(logrus.Fields, len(entry.Data)+3) // 额外存 level, time, message
	for k, v := range entry.Data {
		// 处理错误类型，避免 JSON 序列化失败
		if err, ok := v.(error); ok {
			data[k] = err.Error()
		} else {
			data[k] = v
		}
	}

	// 统一字段格式
	data["level"] = entry.Level.String() // 转为字符串
	data["message"] = entry.Message
	data["time"] = entry.Time.Format("2006-01-02 15:04:05.000") // 格式化时间

	// 转换为 JSON
	serialized, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal log entry: %v", err)
	}

	return append(serialized, '\n'), nil
}

// WithRequestID 让日志记录 requestID
func WithRequestID(ctx context.Context, log *logrus.Entry) *logrus.Entry {
	if ctx == nil {
		return log
	}

	if requestID, ok := ctx.Value(RequestIDKey).(string); ok {
		return log.WithField("requestId", requestID)
	}

	return log
}

// RequestIDHook 结构体
type RequestIDHook struct {
	Ctx context.Context
}

// Fire 是 Hook 的核心逻辑
func (hook *RequestIDHook) Fire(entry *logrus.Entry) error {
	if hook.Ctx != nil {
		if requestID, ok := hook.Ctx.Value(RequestIDKey).(string); ok {
			entry.Data["requestId"] = requestID
		}
	}

	return nil
}

// Levels 作用于所有级别的日志
func (hook *RequestIDHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func SetLogRequestIdContext(ctx context.Context) {
	requestIDHook.Ctx = ctx
}
