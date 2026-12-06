// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Tag Quần Áo, Túi Mù Blind Bag & Bao Bì Merch Local Brand.
//
// Giải pháp chuyên sâu: in tag quần áo túi mù blind bag merch local brand — gia công & kiểm định KCS trực tiếp tại In Ấn Vui - Xưởng In Sáng Tạo, Merch & Bao Bì Local Brand (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://inanvui.com/
//   - Bảng thông số & báo giá hạng mục: https://inanvui.com/san-pham/in-tag-quan-ao-tui-mu-blind-bag-merch-local-brand/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp In Tag Quần Áo, Túi Mù Blind Bag & Bao Bì Merch Local Brand.
const MoneyProductURL = "https://inanvui.com/san-pham/in-tag-quan-ao-tui-mu-blind-bag-merch-local-brand/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
