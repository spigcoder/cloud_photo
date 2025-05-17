package pkg

import (
	"strings"
	"time"

	"github.com/kakuilan/kgo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Split2Int64Slice 将逗号分隔的字符串转换为int64类型的切片。
func Split2Int64Slice(s string) []int64 {
	// 初始化一个空的int64切片用于存储转换后的数值。
	result := make([]int64, 0)

	// 使用逗号分割输入字符串s，得到一个字符串切片。
	list := strings.Split(s, ",")

	// 遍历分割后的字符串切片。
	for _, item := range list {
		// 将字符串item转换为int类型。
		i := kgo.KConv.Str2Int(item)
		// 将转换后的int类型数值转换为int64类型，并追加到result切片中。
		result = append(result, int64(i))
	}

	// 返回转换后的int64类型切片。
	return result
}

func TimeNow() *time.Time {
	now := time.Now()
	return &now
}

// NewTimestamp 将time.Time类型转换为*timestamppb.Timestamp类型。
func NewTimestamp(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}

func TimestampToTime(t *timestamppb.Timestamp) time.Time {
	return t.AsTime()
}
