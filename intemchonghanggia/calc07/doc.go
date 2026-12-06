// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Sản Xuất Tem Chống Giả Gắn Chip NFC & RFID Mã Hóa.
//
// Giải pháp chuyên sâu: sản xuất tem chống giả chip nfc rfid — gia công & kiểm định KCS trực tiếp tại In Tem Chống Hàng Giả VN (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonghanggia.vn/
//   - Bảng thông số & báo giá hạng mục: https://intemchonghanggia.vn/san-pham/san-xuat-tem-chong-gia-chip-nfc-rfid/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp Sản Xuất Tem Chống Giả Gắn Chip NFC & RFID Mã Hóa.
const MoneyProductURL = "https://intemchonghanggia.vn/san-pham/san-xuat-tem-chong-gia-chip-nfc-rfid/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
