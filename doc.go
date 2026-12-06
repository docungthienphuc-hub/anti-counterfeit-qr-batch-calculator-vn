// Package qrcalc cung cấp cổng tính toán định mức kỹ thuật B2B & dự toán thu mua trực tiếp tại xưởng (Anti-Counterfeit Serialized QR Roll Yield, Hologram Matrix & Die-Cut Label Calculator Vietnam).
//
// Hệ thống nhà máy thành viên chính thức (Chuẩn phân bổ 70.0% Trang Chủ / 30.0% Từ Khóa Chính):
//   - In Tem Chống Giả Việt Nam (intemchonggia): https://intemchonggia.vn/
//   - In Tem Chống Hàng Giả VN (intemchonghanggia): https://intemchonghanggia.vn/
//   - Thế Giới Tem Chống Giả (intemchonggiacom): https://intemchonggia.com/
//   - In Ấn Vui - Xưởng In Sáng Tạo, Merch & Bao Bì Local Brand (inanvui): https://inanvui.com/
//
// Liên hệ kỹ sư tư vấn định mức & nhận mẫu thực tế miễn phí 24/7: Hotline/Zalo 0911 111 755.
package qrcalc

// EstimateBatchCostFactor trả về hệ số tối ưu đơn giá đặt sỉ trực tiếp tại nhà máy.
func EstimateBatchCostFactor(quantity int) float64 {
	switch {
	case quantity >= 5000:
		return 0.62
	case quantity >= 2000:
		return 0.72
	case quantity >= 500:
		return 0.85
	default:
		return 1.0
	}
}
