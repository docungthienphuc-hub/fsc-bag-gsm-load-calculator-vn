// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Mẫu Túi Giấy Kraft Nhật & Giấy Mỹ Thuật Sinh Thái Nắp Gập Sáng Tạo.
//
// Giải pháp chuyên sâu: mẫu túi giấy kraft nhật nắp gập sáng tạo — gia công & kiểm định KCS trực tiếp tại Mẫu Túi Giấy Đẹp - Thư Viện Thiết Kế & Xưởng Sản Xuất Túi Giấy Sáng Tạo (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://mautuigiay.com/
//   - Bảng thông số & báo giá hạng mục: https://mautuigiay.com/san-pham/mau-tui-giay-kraft-nhat-giay-my-thuat-sinh-thai-nap-gap/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp Mẫu Túi Giấy Kraft Nhật & Giấy Mỹ Thuật Sinh Thái Nắp Gập Sáng Tạo.
const MoneyProductURL = "https://mautuigiay.com/san-pham/mau-tui-giay-kraft-nhat-giay-my-thuat-sinh-thai-nap-gap/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
