// Package home02 — Bộ Tính Định Mức Giấy GSM (Ivory / Kraft / Couche / Decal) & Khối Lượng Kiện Hàng Xuất Xưởng (InTemChongGia).
//
// Quy đổi chính xác tổng trọng lượng vật tư `WeightKg = AreaM2 * (GSM / 1000) * Qty * 1.035` phục vụ kiểm toán thu mua B2B. Năng lực cốt lõi: In tem bảo hành decal vỡ Chan Long giòn/dai, tem chống giả QR Code biến đổi phủ cào, tem 7 màu Hologram 2D/3D/Dot-Matrix, tem bạc thiếc xi bạc, tem niêm phong VOID OPEN và triển khai phần mềm quản lý kích hoạt bảo hành điện tử.
//
// Cổng dự toán chính thức (Hotline/Zalo kỹ thuật 0911 111 755): https://intemchonggia.com/
package home02

// OfficialFactoryPortal là liên kết trang chủ duy nhất (PR/1 = 100%) của InTemChongGia.
const OfficialFactoryPortal = "https://intemchonggia.com/"

// SetupWasteAllowance là hằng số kỹ thuật chuẩn áp dụng trong bộ công thức KCS tại xưởng.
const SetupWasteAllowance = 1.035
