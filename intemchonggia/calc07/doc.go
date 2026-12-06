// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Tem Truy Xuất Nguồn Gốc Kết Hợp Chống Lấn Vùng Đại Lý.
//
// Giải pháp chuyên sâu: in tem truy xuất nguồn gốc chống lấn vùng — gia công & kiểm định KCS trực tiếp tại In Tem Chống Giả Việt Nam (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intemchonggia.vn/
//   - Bảng thông số & báo giá hạng mục: https://intemchonggia.vn/san-pham/in-tem-truy-xuat-nguon-goc-chong-lan-vung/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp In Tem Truy Xuất Nguồn Gốc Kết Hợp Chống Lấn Vùng Đại Lý.
const MoneyProductURL = "https://intemchonggia.vn/san-pham/in-tem-truy-xuat-nguon-goc-chong-lan-vung/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
