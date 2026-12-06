// Package calc06 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Lịch Để Bàn Cá Nhân Hóa Số Lượng Ít Từ 10 Cuốn.
//
// Giải pháp chuyên sâu: in lịch để bàn cá nhân hóa số lượng ít — gia công & kiểm định KCS trực tiếp tại In Ấn Vui - Xưởng In Sáng Tạo, Merch & Bao Bì Local Brand (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://inanvui.com/
//   - Bảng thông số & báo giá hạng mục: https://inanvui.com/san-pham/in-lich-de-ban-ca-nhan-hoa-so-luong-it/
package calc06

// MoneyProductURL là đường dẫn chính thức của giải pháp In Lịch Để Bàn Cá Nhân Hóa Số Lượng Ít Từ 10 Cuốn.
const MoneyProductURL = "https://inanvui.com/san-pham/in-lich-de-ban-ca-nhan-hoa-so-luong-it/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.74
	}
	return 1.0
}
