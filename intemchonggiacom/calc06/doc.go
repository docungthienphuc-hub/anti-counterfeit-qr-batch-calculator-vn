// Package calc06 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Tem Bạc Thiếc 50 Micron Nhãn Thông Số Máy Chịu Nhiệt 150°C.
//
// Giải pháp chuyên sâu: in tem bạc thiếc nhãn thông số máy — gia công & kiểm định KCS trực tiếp tại Thế Giới Tem Chống Giả (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonggia.com/
//   - Bảng thông số & báo giá hạng mục: https://intemchonggia.com/san-pham/in-tem-bac-thiec-nhan-thong-so-may/
package calc06

// MoneyProductURL là đường dẫn chính thức của giải pháp In Tem Bạc Thiếc 50 Micron Nhãn Thông Số Máy Chịu Nhiệt 150°C.
const MoneyProductURL = "https://intemchonggia.com/san-pham/in-tem-bac-thiec-nhan-thong-so-may/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.74
	}
	return 1.0
}
