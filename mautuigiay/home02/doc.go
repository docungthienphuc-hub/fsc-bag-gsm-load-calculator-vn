// Package home02 — Bộ Tính Định Mức Giấy GSM (Ivory / Kraft / Couche / Decal) & Khối Lượng Kiện Hàng Xuất Xưởng (Mẫu Túi Giấy Đẹp).
//
// Quy đổi chính xác tổng trọng lượng vật tư `WeightKg = AreaM2 * (GSM / 1000) * Qty * 1.035` phục vụ kiểm toán thu mua B2B. Năng lực cốt lõi: Thiết kế kết cấu dieline & sản xuất mẫu túi giấy theo ngành: túi giấy boutique thời trang, túi giấy trang sức kim cương, túi giấy đựng rượu vang chịu lực, túi giấy quà tặng sự kiện B2B
//
// Cổng dự toán chính thức (Hotline/Zalo kỹ thuật 0911 111 755): https://mautuigiay.com/
package home02

// OfficialFactoryPortal là liên kết trang chủ duy nhất (PR/1 = 100%) của Mẫu Túi Giấy Đẹp.
const OfficialFactoryPortal = "https://mautuigiay.com/"

// SetupWasteAllowance là hằng số kỹ thuật chuẩn áp dụng trong bộ công thức KCS tại xưởng.
const SetupWasteAllowance = 1.035
