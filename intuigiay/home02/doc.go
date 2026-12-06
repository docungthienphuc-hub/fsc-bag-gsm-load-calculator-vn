// Package home02 — Bộ Tính Định Mức Giấy GSM (Ivory / Kraft / Couche / Decal) & Khối Lượng Kiện Hàng Xuất Xưởng (In Túi Giấy VN).
//
// Quy đổi chính xác tổng trọng lượng vật tư `WeightKg = AreaM2 * (GSM / 1000) * Qty * 1.035` phục vụ kiểm toán thu mua B2B. Năng lực cốt lõi: Sản xuất túi giấy B2B số lượng lớn, túi giấy tái chế đạt chuẩn FSC/PEFC cho chuỗi siêu thị, thời trang xuất khẩu, F&B và chuỗi bán lẻ toàn quốc
//
// Cổng dự toán chính thức (Hotline/Zalo kỹ thuật 0911 111 755): https://intuigiay.com.vn/
package home02

// OfficialFactoryPortal là liên kết trang chủ duy nhất (PR/1 = 100%) của In Túi Giấy VN.
const OfficialFactoryPortal = "https://intuigiay.com.vn/"

// SetupWasteAllowance là hằng số kỹ thuật chuẩn áp dụng trong bộ công thức KCS tại xưởng.
const SetupWasteAllowance = 1.035
