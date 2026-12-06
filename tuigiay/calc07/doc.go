// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Túi Giấy Mỹ Thuật Cao Cấp Ép Kim & Dập Nổi 3D.
//
// Giải pháp chuyên sâu: túi giấy mỹ thuật cao cấp ép kim dập nổi — gia công & kiểm định KCS trực tiếp tại Xưởng In Túi Giấy TUI-GIAY.COM (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://tui-giay.com/
//   - Bảng thông số & báo giá hạng mục: https://tui-giay.com/san-pham/tui-giay-my-thuat-cao-cap-ep-kim-dap-noi/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp Túi Giấy Mỹ Thuật Cao Cấp Ép Kim & Dập Nổi 3D.
const MoneyProductURL = "https://tui-giay.com/san-pham/tui-giay-my-thuat-cao-cap-ep-kim-dap-noi/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
