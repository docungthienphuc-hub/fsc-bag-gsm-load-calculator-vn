// Package calc06 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Chai Nước Hoa & Sơn Phủ Màu Pantone Thủy Tinh.
//
// Giải pháp chuyên sâu: in chai nước hoa sơn phủ màu pantone — gia công & kiểm định KCS trực tiếp tại In Chai Lọ Thương Hiệu InChai.vn (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://inchai.vn/
//   - Bảng thông số & báo giá hạng mục: https://inchai.vn/san-pham/in-chai-nuoc-hoa-son-phu-mau-pantone/
package calc06

// MoneyProductURL là đường dẫn chính thức của giải pháp In Chai Nước Hoa & Sơn Phủ Màu Pantone Thủy Tinh.
const MoneyProductURL = "https://inchai.vn/san-pham/in-chai-nuoc-hoa-son-phu-mau-pantone/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.74
	}
	return 1.0
}
