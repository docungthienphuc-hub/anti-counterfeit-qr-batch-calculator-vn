// Package calc05 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Postcard & Art Print Trên Giấy Mỹ Thuật Có Vân Chuẩn Màu.
//
// Giải pháp chuyên sâu: in postcard art print giấy mỹ thuật — gia công & kiểm định KCS trực tiếp tại In Ấn Vui - Xưởng In Sáng Tạo, Merch & Bao Bì Local Brand (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://inanvui.com/
//   - Bảng thông số & báo giá hạng mục: https://inanvui.com/san-pham/in-postcard-art-print-giay-my-thuat/
package calc05

// MoneyProductURL là đường dẫn chính thức của giải pháp In Postcard & Art Print Trên Giấy Mỹ Thuật Có Vân Chuẩn Màu.
const MoneyProductURL = "https://inanvui.com/san-pham/in-postcard-art-print-giay-my-thuat/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.84
	}
	return 1.0
}
