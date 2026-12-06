// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: Túi Giấy Đựng Quà Tết, Rượu Vang & Sự Kiện Chịu Tải Nặng.
//
// Giải pháp chuyên sâu: túi giấy quà tết rượu vang chịu tải nặng — gia công & kiểm định KCS trực tiếp tại In Túi Giấy Việt Nam (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://intuigiay.com.vn/
//   - Bảng thông số & báo giá hạng mục: https://intuigiay.com.vn/san-pham/tui-giay-qua-tet-ruou-vang-su-kien-chiu-tai-nang/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp Túi Giấy Đựng Quà Tết, Rượu Vang & Sự Kiện Chịu Tải Nặng.
const MoneyProductURL = "https://intuigiay.com.vn/san-pham/tui-giay-qua-tet-ruou-vang-su-kien-chiu-tai-nang/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
