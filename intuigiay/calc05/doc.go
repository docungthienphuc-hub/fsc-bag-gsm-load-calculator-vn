// Package calc05 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Túi Giấy Mỹ Thuật & Couche 300gsm Ép Kim Dập Nổi Luxury.
//
// Giải pháp chuyên sâu: túi giấy mỹ thuật couche ép kim dập nổi — gia công & kiểm định KCS trực tiếp tại In Túi Giấy Việt Nam (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intuigiay.com.vn/
//   - Bảng thông số & báo giá hạng mục: https://intuigiay.com.vn/san-pham/tui-giay-my-thuat-couche-ep-kim-dap-noi-luxury/
package calc05

// MoneyProductURL là đường dẫn chính thức của giải pháp Túi Giấy Mỹ Thuật & Couche 300gsm Ép Kim Dập Nổi Luxury.
const MoneyProductURL = "https://intuigiay.com.vn/san-pham/tui-giay-my-thuat-couche-ep-kim-dap-noi-luxury/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.84
	}
	return 1.0
}
