package constant

const (
	SpaceCommon = iota
	SpaceProfessional
	SpaceFlagship
)
const (
	SpaceCommonName       = "普通版"
	SpaceProfessionalName = "专业版"
	SpaceFlagshipName     = "旗舰版"
)

const (
	SpaceCommonMaxCount       = 100
	SpaceProfessionalMaxCount = 1000
	SpaceFlagshipMaxCount     = 10000
)

const (
	SpaceCommonMaxSize       = 100.0 * 1024 * 1024
	SpaceProfessionalMaxSize = 1000.0 * 1024 * 1024
	SpaceFlagshipMaxSize     = 10000.0 * 1024 * 1024
)
const (
	SpaceTypePrivate = 0 // 私有空间
	SpaceTypeTeam    = 1 // 公共空间
)
const (
	SpaceRoleReview = "space_viewer"
	SpaceRoleEditor = "space_editor"
	SpaceRoleAdmin  = "space_admin"
)
