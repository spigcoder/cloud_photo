package pkg

func GetPageOffset(page, size int64) int64 {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	return (page - 1) * size
}

func ConvertPageSize(page, size int32) (limit, offset int) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	limit = int(size)
	offset = int((page - 1) * size)
	return
}
