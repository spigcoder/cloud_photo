package data

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"
)

const MysqlConfig = "root:123456@tcp(127.0.0.1:3306)/c_picture?charset=utf8mb4&parseTime=True&loc=Local"

func main() {
	// 连接数据库
	db, err := gorm.Open(mysql.Open(MysqlConfig))
	if err != nil {
		panic(fmt.Errorf("cannot establish db connection: %w", err))
	}
	// 生成实例
	g := gen.NewGenerator(gen.Config{
		// 相对执行`go run`时的路径, 会自动创建目录
		// 如果使用go run会以当前目录为起点 如果编辑器运行会以项目工程目录(根目录)为起点
		OutPath:      "internal/data/dal/query", // 查询代码目录
		ModelPkgPath: "/model",                  // 模型代码目录 模型代码路径自动添加了一个前缀 ../OutPath 使用时注意
		// WithDefaultQuery 生成默认查询结构体(作为全局变量使用), 即`Q`结构体和其字段(各表模型)
		// WithoutContext 生成没有context调用限制的代码供查询
		// WithQueryInterface 生成interface形式的查询代码(可导出), 如`Where()`方法返回的就是一个可导出的接口类型
		Mode: gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	g.ApplyBasic()
	// 设置目标 db
	g.UseDB(db)
	// 生成所有表
	g.GenerateAllTable()
	// 生成所有表的查询代码
	g.ApplyBasic(
		g.GenerateAllTable()...)
	//g.ApplyBasic(g.GenerateModel("picture",
	//	gen.FieldType("review_at", "*time.Time"), // 让 review_at 支持插入null
	//))
	g.Execute()
}
