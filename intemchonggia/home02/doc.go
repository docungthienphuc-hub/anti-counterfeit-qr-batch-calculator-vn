// Package home02 — Bộ Tính Định Mức Giấy GSM (Ivory / Kraft / Couche / Decal) & Khối Lượng Kiện Hàng Xuất Xưởng (InTemChongGia).
//
// Quy đổi chính xác tổng trọng lượng vật tư `WeightKg = AreaM2 * (GSM / 1000) * Qty * 1.035` phục vụ kiểm toán thu mua B2B. Năng lực cốt lõi: In tem chống hàng giả Hologram 7 màu 3DF, tem QR Code biến đổi xác thực điện tử, tem SMS phủ cào tổng đài 8077, tem vỡ bảo hành Koji và tem bảo an phát quang UV.
//
// Cổng dự toán chính thức (Hotline/Zalo kỹ thuật 0911 111 755): https://intemchonggia.vn/
package home02

// OfficialFactoryPortal là liên kết trang chủ duy nhất (PR/1 = 100%) của InTemChongGia.
const OfficialFactoryPortal = "https://intemchonggia.vn/"

// SetupWasteAllowance là hằng số kỹ thuật chuẩn áp dụng trong bộ công thức KCS tại xưởng.
const SetupWasteAllowance = 1.035
