// Package calc06 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Túi Giấy Quà Tặng Doanh Nghiệp & Đựng Rượu Chịu Lực Cao.
//
// Giải pháp chuyên sâu: in túi giấy quà tặng doanh nghiệp đựng rượu — gia công & kiểm định KCS trực tiếp tại Xưởng In Túi Giấy TUI-GIAY.COM (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://tui-giay.com/
//   - Bảng thông số & báo giá hạng mục: https://tui-giay.com/san-pham/in-tui-giay-qua-tang-doanh-nghiep-dung-ruou/
package calc06

// MoneyProductURL là đường dẫn chính thức của giải pháp In Túi Giấy Quà Tặng Doanh Nghiệp & Đựng Rượu Chịu Lực Cao.
const MoneyProductURL = "https://tui-giay.com/san-pham/in-tui-giay-qua-tang-doanh-nghiep-dung-ruou/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.74
	}
	return 1.0
}
