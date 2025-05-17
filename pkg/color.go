package pkg

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// CalculateSimilarity 计算两个颜色的相似度
// 参数: color1, color2 - 要比较的两个颜色
// 返回值: 相似度 (0到1之间，1为完全相同)
func CalculateSimilarity(color1, color2 color.Color) float64 {
	r1, g1, b1, _ := color1.RGBA()
	r2, g2, b2, _ := color2.RGBA()

	// 将颜色值从 0-65535 缩放到 0-255
	r1, g1, b1 = r1>>8, g1>>8, b1>>8
	r2, g2, b2 = r2>>8, g2>>8, b2>>8

	// 计算欧氏距离
	distance := math.Sqrt(
		math.Pow(float64(r1)-float64(r2), 2) +
			math.Pow(float64(g1)-float64(g2), 2) +
			math.Pow(float64(b1)-float64(b2), 2))

	// 计算相似度
	return 1 - distance/math.Sqrt(3*math.Pow(255, 2))
}

// CalculateSimilarityHex 根据十六进制颜色代码计算相似度
// 参数: hexColor1, hexColor2 - 十六进制颜色字符串 (如 "#FF0000" 或 "0xFF0000")
// 返回值: 相似度 (0到1之间，1为完全相同)
func CalculateSimilarityHex(hexColor1, hexColor2 string) (float64, error) {
	color1, err := parseHexColor(hexColor1)
	if err != nil {
		return 0, err
	}

	color2, err := parseHexColor(hexColor2)
	if err != nil {
		return 0, err
	}
	return CalculateSimilarity(color1, color2), nil
}

// parseHexColor 解析十六进制颜色字符串
func parseHexColor(s string) (color.RGBA, error) {
	// 去除前缀
	s = strings.TrimPrefix(s, "#")
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")

	// 根据长度处理
	var r, g, b uint8
	var err error

	switch len(s) {
	case 3: // 简写格式如 "FFF"
		_, err = fmt.Sscanf(s, "%1x%1x%1x", &r, &g, &b)
		// 扩展简写格式
		r |= r << 4
		g |= g << 4
		b |= b << 4
	case 6: // 完整格式如 "FFFFFF"
		_, err = fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b)
	default:
		return color.RGBA{}, fmt.Errorf("无效的颜色格式: %s", s)
	}

	if err != nil {
		return color.RGBA{}, err
	}

	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}
