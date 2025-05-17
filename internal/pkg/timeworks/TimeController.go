package timeworks

import (
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/robfig/cron"
)

func Init() (err error) {
	//全局设置时区
	location, _ := time.LoadLocation("Asia/Shanghai")
	time.Local = location
	cr := cron.New()                          // 创建定时函数对象
	err = cr.AddFunc("0 5 15 5 * *", func() { //每周一晚上0点1分执行
		zap.L().Debug("正在执行任务调度")
		//var c gin.Context 声明这个类型传递给controller方法
	})
	if err != nil {
		return
	}
	var count int64 = 1
	err = cr.AddFunc("* * * * * ?", func() { //每秒执行一次
		zap.L().Debug("正在执行任务调度")
		//var c gin.Context 声明这个类型传递给controller方法
		test(count)
		count++
	})
	if err != nil {
		return
	}
	cr.Start()
	return
}

func test(count int64) {
	fmt.Printf("每秒显示一次的定时任务,这是第%d次\n", count)
}
