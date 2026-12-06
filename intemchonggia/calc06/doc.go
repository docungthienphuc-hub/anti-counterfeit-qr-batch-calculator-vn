// Package calc06 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Tem Bảo An Phát Quang Kép & Mực Cảm Biến Nhiệt Độ.
//
// Giải pháp chuyên sâu: in tem bảo an phát quang cảm biến nhiệt — gia công & kiểm định KCS trực tiếp tại In Tem Chống Giả Việt Nam (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonggia.vn/
//   - Bảng thông số & báo giá hạng mục: https://intemchonggia.vn/san-pham/in-tem-bao-an-phat-quang-cam-bien-nhiet/
package calc06

// MoneyProductURL là đường dẫn chính thức của giải pháp In Tem Bảo An Phát Quang Kép & Mực Cảm Biến Nhiệt Độ.
const MoneyProductURL = "https://intemchonggia.vn/san-pham/in-tem-bao-an-phat-quang-cam-bien-nhiet/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.74
	}
	return 1.0
}
