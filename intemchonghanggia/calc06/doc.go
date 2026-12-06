// Package calc06 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Tem Chống Hàng Giả SMS Kích Hoạt Bảo Hành Điện Tử.
//
// Giải pháp chuyên sâu: in tem chống hàng giả sms kích hoạt bảo hành điện tử — gia công & kiểm định KCS trực tiếp tại In Tem Chống Hàng Giả VN (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonghanggia.vn/
//   - Bảng thông số & báo giá hạng mục: https://intemchonghanggia.vn/san-pham/in-tem-chong-hang-gia-sms-kich-hoat-bao-hanh-dien-tu/
package calc06

// MoneyProductURL là đường dẫn chính thức của giải pháp In Tem Chống Hàng Giả SMS Kích Hoạt Bảo Hành Điện Tử.
const MoneyProductURL = "https://intemchonghanggia.vn/san-pham/in-tem-chong-hang-gia-sms-kich-hoat-bao-hanh-dien-tu/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.74
	}
	return 1.0
}
