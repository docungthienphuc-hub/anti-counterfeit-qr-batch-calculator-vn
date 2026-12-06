// Package calc05 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Tem Niêm Phong VOID Open Bám Dính Cao Chống Mở Máy.
//
// Giải pháp chuyên sâu: in tem niêm phong void open — gia công & kiểm định KCS trực tiếp tại Thế Giới Tem Chống Giả (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonggia.com/
//   - Bảng thông số & báo giá hạng mục: https://intemchonggia.com/san-pham/in-tem-niem-phong-void-open/
package calc05

// MoneyProductURL là đường dẫn chính thức của giải pháp In Tem Niêm Phong VOID Open Bám Dính Cao Chống Mở Máy.
const MoneyProductURL = "https://intemchonggia.com/san-pham/in-tem-niem-phong-void-open/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.84
	}
	return 1.0
}
