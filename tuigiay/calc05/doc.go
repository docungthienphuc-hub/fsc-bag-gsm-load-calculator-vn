// Package calc05 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Túi Giấy Đáy Vuông SOS Đựng Bánh Mì, Cà Phê & Đồ Ăn Nhanh.
//
// Giải pháp chuyên sâu: túi giấy đáy vuông sos đựng thực phẩm — gia công & kiểm định KCS trực tiếp tại Xưởng In Túi Giấy TUI-GIAY.COM (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://tui-giay.com/
//   - Bảng thông số & báo giá hạng mục: https://tui-giay.com/san-pham/tui-giay-day-vuong-sos-dung-thuc-pham-fnb/
package calc05

// MoneyProductURL là đường dẫn chính thức của giải pháp Túi Giấy Đáy Vuông SOS Đựng Bánh Mì, Cà Phê & Đồ Ăn Nhanh.
const MoneyProductURL = "https://tui-giay.com/san-pham/tui-giay-day-vuong-sos-dung-thuc-pham-fnb/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.84
	}
	return 1.0
}
