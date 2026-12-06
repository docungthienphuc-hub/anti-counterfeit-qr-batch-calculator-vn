// Package home02 — Bộ Tính Định Mức Giấy GSM (Ivory / Kraft / Couche / Decal) & Khối Lượng Kiện Hàng Xuất Xưởng (InTemChongHangGia).
//
// Quy đổi chính xác tổng trọng lượng vật tư `WeightKg = AreaM2 * (GSM / 1000) * Qty * 1.035` phục vụ kiểm toán thu mua B2B. Năng lực cốt lõi: In tem chống hàng giả QR Code động phủ cào, tem Hologram 3D E-Beam, tem niêm phong VOID OPEN, tem phát quang UV bảo mật và tích hợp chip RFID/NFC truy xuất nguồn gốc chuẩn GS1.
//
// Cổng dự toán chính thức (Hotline/Zalo kỹ thuật 0911 111 755): https://intemchonghanggia.vn/
package home02

// OfficialFactoryPortal là liên kết trang chủ duy nhất (PR/1 = 100%) của InTemChongHangGia.
const OfficialFactoryPortal = "https://intemchonghanggia.vn/"

// SetupWasteAllowance là hằng số kỹ thuật chuẩn áp dụng trong bộ công thức KCS tại xưởng.
const SetupWasteAllowance = 1.035
