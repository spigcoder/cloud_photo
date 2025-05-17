package responseUtil

type ResCode int64

const (
	CODE_SUCCESS      ResCode = 0
	CODE_PARAMS_ERROR ResCode = 1000 + iota
	CODE_NOT_LOGIN_ERROR
	CODE_NO_AUTH_ERROR
	CODE_NOT_FOUND_ERROR
	CODE_FORBIDDEN_ERROR
	CODE_SYSTEM_ERROR
	CODE_OPERATION_ERROR
	CODE_CAPTCHA_ERROR
	CODE_CAPTCHA_TIME_ERROR
	CODE_ADMIN_HAS_ERROR
	CODE_ADMIN_NOT_HAS_ERROR
	CODE_ACTIVE_TIME_ERROR
	CODE_UPDATE_PASSWORD_COUNT_ERROR
	CODE_UPDATE_PASSWORD_NULL_ERROR
	CODE_UPDATE_PASSWORD_EQUALS_ERROR
	CODE_UPDATE_PASSWORD_PHONE_ERROR
	CODE_WE_XIN_GET_PHONE_ERROR
	CODE_WE_XIN_PHONE_LOGIN_ERROR
	CODE_DYNAMIC_FOUND_ERROR
	CODE_DYNAMIC_ADD_ERROR
	CODE_AI_HAS_LOCK
	CODE_SYSTEM_BUSY
)

var codeMsgMap = map[ResCode]string{
	CODE_SUCCESS:                      "ok",
	CODE_PARAMS_ERROR:                 "请求参数错误",
	CODE_NOT_LOGIN_ERROR:              "未登录",
	CODE_NO_AUTH_ERROR:                "无权限",
	CODE_NOT_FOUND_ERROR:              "请求数据不存在",
	CODE_FORBIDDEN_ERROR:              "禁止访问",
	CODE_SYSTEM_ERROR:                 "系统内部异常",
	CODE_OPERATION_ERROR:              "操作失败",
	CODE_CAPTCHA_ERROR:                "验证码错误",
	CODE_CAPTCHA_TIME_ERROR:           "验证码过期",
	CODE_ADMIN_HAS_ERROR:              "账号已存在",
	CODE_ADMIN_NOT_HAS_ERROR:          "账号不存在",
	CODE_ACTIVE_TIME_ERROR:            "活动结束时间不能在开始时间之前!",
	CODE_UPDATE_PASSWORD_COUNT_ERROR:  "您本月修改密码次数已用尽",
	CODE_UPDATE_PASSWORD_NULL_ERROR:   "新密码不能为空!",
	CODE_UPDATE_PASSWORD_EQUALS_ERROR: "新密码不能与旧密码相同!",
	CODE_UPDATE_PASSWORD_PHONE_ERROR:  "未使用手机号登录不可以设置密码!",
	CODE_WE_XIN_GET_PHONE_ERROR:       "微信本身原因,获取手机号失败!",
	CODE_WE_XIN_PHONE_LOGIN_ERROR:     "系统原因未能登录成功!",
	CODE_DYNAMIC_FOUND_ERROR:          "未能找到相关动态!",
	CODE_DYNAMIC_ADD_ERROR:            "不要忘记填写标题或图片",
	CODE_AI_HAS_LOCK:                  "AI测评已被他人占用,请重新尝试",
	CODE_SYSTEM_BUSY:                  "系统繁忙",
}

func (c ResCode) Msg() string {
	msg, ok := codeMsgMap[c]
	if !ok {
		msg = codeMsgMap[CODE_SYSTEM_ERROR]
	}
	return msg
}
