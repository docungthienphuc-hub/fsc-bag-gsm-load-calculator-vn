package mautuigiay

import "math"

// DielineCalculator mô tả kích thước thành phẩm (mm), định lượng giấy GSM, chỉ số ECT và sản lượng đặt in B2B.
type DielineCalculator struct {
	LengthMM  float64
	WidthMM   float64
	HeightMM  float64
	PaperGSM  float64
	ECTKnPerM float64
	Quantity  int
}

// FlatDielineM2 tính diện tích khổ trải khuôn bế (m2) gồm tai dán 18mm và tràn lề kỹ thuật 24mm.
func (d DielineCalculator) FlatDielineM2() float64 {
	flatW := 2*(d.LengthMM+d.WidthMM) + 18.0
	flatH := d.HeightMM + d.WidthMM + 24.0
	return math.Round((flatW*flatH/1_000_000.0)*10000) / 10000
}

// BatchSubstrateWeightKg tính tổng khối lượng vật tư giấy/decal (kg) cộng bù hao canh bài 3.5%.
func (d DielineCalculator) BatchSubstrateWeightKg() float64 {
	kgPerUnit := d.FlatDielineM2() * (d.PaperGSM / 1000.0)
	return math.Round(kgPerUnit*float64(d.Quantity)*1.035*100) / 100
}

// McKeeBCTCompressionKgf ước tính tải trọng nén xếp chồng BCT (kgf) theo công thức McKee chuẩn KCS.
func (d DielineCalculator) McKeeBCTCompressionKgf() float64 {
	if d.ECTKnPerM <= 0 {
		return 0
	}
	perimeterCm := 2 * (d.LengthMM + d.WidthMM) / 10.0
	return math.Round(5.87*d.ECTKnPerM*math.Sqrt(0.32*perimeterCm)*10.197*10) / 10
}
