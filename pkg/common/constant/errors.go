package constant

import (
	"github.com/go-kratos/kratos/v2/errors"
)

type ErrorInfo struct {
	Code    int
	Message string
}

// 系统通用错误
const (
	UNKNOWN_ERROR = 10000 + iota
	PARAMS_ERROR
	NOT_FOUND_ERROR
	NO_AUTH_ERROR
	NOT_LOGIN_ERROR
	SYSTEM_ERROR
	OPERATION_ERROR
	SYSTEM_BUSY_ERROR
	URL_NOT_FOUND_ERROR
	API_ERROR
	NOT_FOUND_EFFECT_ERROR
	NOT_EFFECT_ERROR
)

// 用户错误
const (
	USER_NOT_FOUND = 20000 + iota
	USER_EXIST_ERROR
	USER_PASSWORD_ERROR
	USER_OLD_PASSWORD_ERROR
	USER_NOT_LOGIN_ERROR
	USER_NOT_AUTH_ERROR
	USER_CONTENT_MISSING_ERROR
	USER_LOGIN_FAIL_ERROR
	USER_CAPTCHA_INVALID_ERROR
	USER_INTERNAL_ERROR
	USER_CODE_NOT_MATCH_ERROR
	USER_DATABASE_ERROR
	USER_BizError_API_ERROR
	USER_ACCOUNT_FORBIDDEN_ERROR
	USER_ROLE_BIND_ACCOUNT_ERROR
	USER_ACCOUNT_EXISTED_ERROR
	USER_ACCOUNT_HAS_EXCEPTION_ERROR
	USER_ACCOUNT_OR_PASSWORD_ERROR
	USER_TOEKEN_MISS_ERROR
	USER_CLAIMS_MISS_ERROR
)

// 角色错误
const (
	ROLE_BIND_ACCOUNT_ERROR = 20000 + iota
	ROLE_NOT_EXIST_ERROR
	ROLE_PARENT_ERROR
	ROLE_PARENT_NOT_EXTEND_ERROR
)

// 验证码错误
const (
	CAPTCHA_CODE_ERROR = 20000 + iota
)

// 文件错误
const (
	FILE_SIZE_ERROR = 20000 + iota
	FILE_TYPE_ERROR
	FILE_DOWNLOAD_ERROR
	FILE_PICTURE_PARSE_ERROR
)

// 图片错误
const (
	PICTURE_REVIEW_ERROR = 20000 + iota
	PICTURE_URL_EXITS_ERROR
	PICTURE_URL_HTTP_ERROR
)

// 空间错误码
const (
	SPACE_NOT_EXIST_ERROR = 20000 + iota
	SPACE_HAS_EXIST_ERROR
	SPACE_NOT_AUTH_ERROR
	SPACE_CAPACITY_ERROR
	SPACE_COUNT_ERROR
	SPACE_CAPACITY_UPDATE_ERROR
	SPACE_NO_AUTH_CREATE_ERROR
)
const (
	SPACE_USER_HAS_EXIST_ERROR = 20000 + iota
	SPACE_ROLE_NOT_EXIST_ERROR
	SPACE_USER_NOT_EDIT_ERROR
)
const (
	WEBSOCKET_NOT_AUTH_ERROR = 20000 + iota
)

var (
	// ========== 全局错误码范围 (0-99) ==========
	ErrUnknown        = errors.New(UNKNOWN_ERROR, "UNKNOWN_ERROR", "未知错误")
	ErrParams         = errors.New(PARAMS_ERROR, "PARAMS_ERROR", "参数错误")
	ErrNotFound       = errors.New(NOT_FOUND_ERROR, "NOT_FOUND_ERROR", "资源不存在")
	ErrNoAuth         = errors.New(NO_AUTH_ERROR, "NO_AUTH_ERROR", "无权限访问")
	ErrNotLogin       = errors.New(NOT_LOGIN_ERROR, "NOT_LOGIN_ERROR", "未登录")
	ErrSystem         = errors.New(SYSTEM_ERROR, "SYSTEM_ERROR", "系统错误")
	ErrOperation      = errors.New(OPERATION_ERROR, "OPERATION_ERROR", "操作错误")
	ErrSystemBusy     = errors.New(SYSTEM_BUSY_ERROR, "SYSTEM_BUSY", "系统繁忙")
	ErrUrlNotFound    = errors.New(URL_NOT_FOUND_ERROR, "URL_NOT_FOUND_ERROR", "路径不存在")
	ErrApi            = errors.New(API_ERROR, "API_ERROR", "请求错误")
	ErrNotFoundEffect = errors.New(NOT_FOUND_EFFECT_ERROR, "NOT_FOUND_EFFECT_ERROR", "未找到有效内容")
	ErrNotEffect      = errors.New(NOT_EFFECT_ERROR, "NOT_EFFECT_ERROR", "内容无效")
	// ========== 用户相关错误码范围 (100-199) ==========
	ErrUserNotFound            = errors.New(USER_NOT_FOUND, "USER_NOT_FOUND", "用户不存在")
	ErrUserExist               = errors.New(USER_EXIST_ERROR, "USER_EXIST", "用户已存在")
	ErrUserPassword            = errors.New(USER_PASSWORD_ERROR, "USER_PASSWORD_ERROR", "用户密码错误")
	ErrUserOldPassword         = errors.New(USER_OLD_PASSWORD_ERROR, "USER_OLD_PASSWORD_ERROR", "用户旧密码错误")
	ErrUserNotLogin            = errors.New(USER_NOT_LOGIN_ERROR, "USER_NOT_LOGIN_ERROR", "用户未登录")
	ErrUserNotAuth             = errors.New(USER_NOT_AUTH_ERROR, "USER_NOT_AUTH_ERROR", "用户无权限")
	ErrUserContentMissing      = errors.New(USER_CONTENT_MISSING_ERROR, "USER_CONTENT_MISSING_ERROR", "用户内容缺失")
	ErrUserLoginFail           = errors.New(USER_LOGIN_FAIL_ERROR, "USER_LOGIN_FAIL_ERROR", "用户登录失败")
	ErrUserCaptchaInvalid      = errors.New(USER_CAPTCHA_INVALID_ERROR, "USER_CAPTCHA_INVALID_ERROR", "验证码无效")
	ErrUserInternalErr         = errors.New(USER_INTERNAL_ERROR, "USER_INTERNAL_ERROR", "用户内部错误")
	ErrUserCodeNotMatch        = errors.New(USER_CODE_NOT_MATCH_ERROR, "USER_CODE_NOT_MATCH_ERROR", "用户代码不匹配")
	ErrUserDatabaseErr         = errors.New(USER_DATABASE_ERROR, "USER_DATABASE_ERROR", "用户数据库错误")
	ErrUserBizErrorAPI         = errors.New(USER_BizError_API_ERROR, "USER_BizError_API_ERROR", "用户业务API错误")
	ErrUserAccountForbidden    = errors.New(USER_ACCOUNT_FORBIDDEN_ERROR, "USER_ACCOUNT_FORBIDDEN_ERROR", "用户账号被禁用")
	ErrUserRoleBindAccount     = errors.New(USER_ROLE_BIND_ACCOUNT_ERROR, "USER_ROLE_BIND_ACCOUNT_ERROR", "用户角色绑定账号")
	ErrUserAccountExisted      = errors.New(USER_ACCOUNT_EXISTED_ERROR, "USER_ACCOUNT_EXISTED_ERROR", "用户账号已存在")
	ErrUserAccountHasException = errors.New(USER_ACCOUNT_HAS_EXCEPTION_ERROR, "USER_ACCOUNT_HAS_EXCEPTION_ERROR", "用户账号存在异常")
	ErrUserAccountOrPassword   = errors.New(USER_ACCOUNT_OR_PASSWORD_ERROR, "USER_ACCOUNT_OR_PASSWORD_ERROR", "用户名或密码错误")
	ErrUserTokenMiss           = errors.New(USER_TOEKEN_MISS_ERROR, "USER_TOEKEN_MISS_ERROR", "token缺失")
	ErrUserClaimsMiss          = errors.New(USER_CLAIMS_MISS_ERROR, "USER_CLAIMS_MISS_ERROR", "缺失用户信息")

	// ========== 角色相关错误码范围 (200-299) ==========
	ErrRoleBindAccount     = errors.New(ROLE_BIND_ACCOUNT_ERROR, "ROLE_BIND_ACCOUNT", "角色绑定账号")
	ErrRoleNotExist        = errors.New(ROLE_NOT_EXIST_ERROR, "ROLE_NOT_EXIST_ERROR", "未找到相关角色")
	ErrRoleParent          = errors.New(ROLE_PARENT_ERROR, "ROLE_PARENT_ERROR", "父角色存在异常")
	ErrRoleParentNotExtend = errors.New(ROLE_PARENT_NOT_EXTEND_ERROR, "ROLE_PARENT_NOT_EXTEND_ERROR", "父角色不能被继承")
	// ========== 验证码相关错误码范围 (300-399) ==========
	ErrCaptchaCode = errors.New(CAPTCHA_CODE_ERROR, "CAPTCHA_CODE_ERROR", "验证码错误")

	// ========== 文件相关错误码范围 (300-399) ==========
	ErrFileSize         = errors.New(FILE_SIZE_ERROR, "FILE_SIZE_ERROR", "文件过大")
	ErrFileType         = errors.New(FILE_TYPE_ERROR, "FILE_TYPE_ERROR", "文件类型不符合要求")
	ErrFileDownload     = errors.New(FILE_DOWNLOAD_ERROR, "FILE_DOWNLOAD_ERROR", "文件下载失败")
	ErrFilePictureParse = errors.New(FILE_PICTURE_PARSE_ERROR, "FILE_PICTURE_PARSE_ERROR", "文件解析失败")

	// 图片相关错误码范围 (400-499)
	ErrPictureReview   = errors.New(PICTURE_REVIEW_ERROR, "PICTURE_REVIEW_ERROR", "图片无法修改为待审核状态")
	ErrPictureUrlExits = errors.New(PICTURE_URL_EXITS_ERROR, "PICTURE_URL_EXITS_ERROR", "文件路径不存在")
	ErrPictureUrlHttp  = errors.New(PICTURE_URL_HTTP_ERROR, "PICTURE_URL_HTTP_ERROR", "文件路径不支持")

	// 空间相关错误码范围 (500-599)
	ErrSpaceNotExist       = errors.New(SPACE_NOT_EXIST_ERROR, "SPACE_NOT_EXIST_ERROR", "空间不存在")
	ErrSpaceHasExist       = errors.New(SPACE_HAS_EXIST_ERROR, "SPACE_HAS_EXIST_ERROR", "空间已存在")
	ErrSpaceNotAuth        = errors.New(SPACE_NOT_AUTH_ERROR, "SPACE_NOT_AUTH_ERROR", "空间无权限")
	ErrSpaceCapacity       = errors.New(SPACE_CAPACITY_ERROR, "SPACE_CAPACITY_ERROR", "空间容量不足")
	ErrSpaceCount          = errors.New(SPACE_COUNT_ERROR, "SPACE_COUNT_ERROR", "空间数量超出限制")
	ErrSpaceCapacityUpdate = errors.New(SPACE_CAPACITY_UPDATE_ERROR, "SPACE_CAPACITY_UPDATE_ERROR", "空间容量更新失败")
	ErrSpaceNoAuthCreate   = errors.New(SPACE_NO_AUTH_CREATE_ERROR, "SPACE_NO_AUTH_CREATE_ERROR", "无创建权限该等级空间")

	ErrSpaceUserHasExist = errors.New(SPACE_USER_HAS_EXIST_ERROR, "SPACE_USER_HAS_EXIST_ERROR", "该空间已存在该用户")
	ErrSpaceRoleNotExist = errors.New(SPACE_ROLE_NOT_EXIST_ERROR, "SPACE_ROLE_NOT_EXIST_ERROR", "空间角色无权限")
	ErrSpaceUserNotEdit  = errors.New(SPACE_USER_NOT_EDIT_ERROR, "SPACE_USER_NOT_EDIT_ERROR", "该用户无法被修改")
	ErrWebSocketNotAuth  = errors.New(WEBSOCKET_NOT_AUTH_ERROR, "WEBSOCKET_NOT_AUTH_ERROR", "没有连接权限")
)
