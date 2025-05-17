package constant

const (
	// StatusMenusNormal 表示菜单状态正常
	StatusMenusNormal = 1

	// StatusMenusForbidden 表示菜单被禁止
	StatusMenusForbidden = 2

	// StatusUserNormal 表示账号正常状态
	StatusUserNormal = 1

	// StatusUserForbidden 表示账号处理停用状态
	StatusUserForbidden = 2
)
const (
	Reviewing = 1 + iota
	Pass
	Reject
)
const (
	Manage = 1 + iota // 管理员
	User              // 用户
	Admin             // 超级管理员
)
