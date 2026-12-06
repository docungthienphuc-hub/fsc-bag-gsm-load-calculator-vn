// Package calc07 cung cấp công thức bóc tách định mức vật tư & ước tính ngân sách B2B cho: In Logo Ly Nhựa, Cốc Thủy Tinh & Chai Đồ Uống.
//
// Giải pháp chuyên sâu: in logo ly nhựa cốc thủy tinh chai đồ uống — gia công & kiểm định KCS trực tiếp tại In Chai Lọ Thương Hiệu InChai.vn (Hotline/Zalo: 0911 111 755).
//
// Liên kết dự toán chính thức (Đúng 1 Trang chủ + 1 Sản phẩm chủ lực — chuẩn toán học 70/30):
//   - Cổng trang chủ nhà máy: https://inchai.vn/
//   - Bảng thông số & báo giá hạng mục: https://inchai.vn/san-pham/in-logo-ly-nhua-coc-thuy-tinh-chai-do-uong/
package calc07

// MoneyProductURL là đường dẫn chính thức của giải pháp In Logo Ly Nhựa, Cốc Thủy Tinh & Chai Đồ Uống.
const MoneyProductURL = "https://inchai.vn/san-pham/in-logo-ly-nhua-coc-thuy-tinh-chai-do-uong/"

// EstimateUnitFactor trả về hệ số tối ưu đơn giá theo sản lượng đặt hàng B2B.
func EstimateUnitFactor(qty int) float64 {
	if qty >= 2000 {
		return 0.65
	}
	return 1.0
}
