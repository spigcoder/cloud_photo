package pkg

import (
	"dream_cloud_chart/pkg/common/constant"
	"errors"

	"github.com/bufbuild/protovalidate-go"
	kerrors "github.com/go-kratos/kratos/v2/errors"
)

// ErrorValidateConvertKratos  将protovalidate的错误转换为kratos的错误
func ErrorValidateConvertKratos(err error) error {
	// validationError 校验错误类型 包含了对应字段的错误信息
	var validationError *protovalidate.ValidationError

	// runtimeError 运行时错误类型 一般用于表示表达式解析失败后的错误
	var runtimeError *protovalidate.RuntimeError

	// compilationError 编译错误类型 一般用于表示表达式编译失败后的错误
	var compilationError *protovalidate.CompilationError

	switch {
	case errors.As(err, &validationError):
		return kerrors.New(constant.PARAMS_ERROR,
			"ValidationError",
			analysisValidationError(err.(*protovalidate.ValidationError)))
	case errors.As(err, &runtimeError):
		return kerrors.New(constant.PARAMS_ERROR, "RuntimeError", err.Error())
	case errors.As(err, &compilationError):
		return kerrors.New(constant.PARAMS_ERROR, "RuntimeError", err.Error())
	default:
		return err
	}
}

// analysisValidationError 分析protovalidate的错误 取出错误信息
// 此处仅返回第一条错误 用户需要根据返回错误信息逐一调整 全部返回不利于用户理解
func analysisValidationError(err *protovalidate.ValidationError) string {
	// Violations包含了每个字段的校验信息 其中message就是我们定义的错误信息
	for _, v := range err.Violations {
		// 此处空校验其实理论上不需要 如果字段没有错误 也就不会进入此处
		if v.Proto.Message != nil {
			return *v.Proto.Message
		}
		return ""
	}
	return ""
}
