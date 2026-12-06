// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Phần Mềm Quản Lý Kích Hoạt Bảo Hành Điện Tử Kèm Tem Serial.
//
// Giải pháp chuyên sâu: phần mềm quản lý kích hoạt bảo hành điện tử — gia công & kiểm định KCS trực tiếp tại Thế Giới Tem Chống Giả (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonggia.com/
//   - Bảng thông số & báo giá hạng mục: https://intemchonggia.com/san-pham/phan-mem-quan-ly-kich-hoat-bao-hanh-dien-tu/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp Phần Mềm Quản Lý Kích Hoạt Bảo Hành Điện Tử Kèm Tem Serial.
const MoneyProductURL = "https://intemchonggia.com/san-pham/phan-mem-quan-ly-kich-hoat-bao-hanh-dien-tu/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
