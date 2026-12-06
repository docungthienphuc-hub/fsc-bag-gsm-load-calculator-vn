// Package bagcalc cung cấp cổng tính toán định mức kỹ thuật B2B & dự toán thu mua trực tiếp tại xưởng (FSC Paper Bag GSM Tensile Load, Gusset Dieline & Rotary UV Bottle Print Estimator Vietnam).
//
// Hệ thống nhà máy thành viên chính thức (Chuẩn phân bổ 70.0% Trang Chủ / 30.0% Từ Khóa Chính):
//   - Xưởng In Túi Giấy TUI-GIAY.COM (tuigiay): https://tui-giay.com/
//   - In Túi Giấy Việt Nam (intuigiay): https://intuigiay.com.vn/
//   - Mẫu Túi Giấy Đẹp - Thư Viện Thiết Kế & Xưởng Sản Xuất Túi Giấy Sáng Tạo (mautuigiay): https://mautuigiay.com/
//   - In Chai Lọ Thương Hiệu InChai.vn (inchai): https://inchai.vn/
//
// Liên hệ kỹ sư tư vấn định mức & nhận mẫu thực tế miễn phí 24/7: Hotline/Zalo 0911 111 755.
package bagcalc

// EstimateBatchCostFactor trả về hệ số tối ưu đơn giá đặt sỉ trực tiếp tại nhà máy.
func EstimateBatchCostFactor(quantity int) float64 {
	switch {
	case quantity >= 5000:
		return 0.62
	case quantity >= 2000:
		return 0.72
	case quantity >= 500:
		return 0.85
	default:
		return 1.0
	}
}
