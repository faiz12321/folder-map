package main

import "testing"

func TestResultPaginationGeometry(t *testing.T) {
	for clientH := 535; clientH <= 1100; clientH++ {
		stride, height, navTop := resultListMetrics(clientH - 86)
		lastBottom := resultRowTop + (resultRowCount-1)*stride + height
		if height < 23 || stride-height < resultRowGap || navTop-lastBottom < resultNavGap {
			t.Fatalf("client %d: rows stride %d height %d, last bottom %d, pagination top %d", clientH, stride, height, lastBottom, navTop)
		}
	}
	stride, height, navTop := resultListMetrics(585 - 86)
	if stride != 34 || height != 31 || navTop != 458 {
		t.Fatalf("compact regression at client height 585: got (%d, %d, %d)", stride, height, navTop)
	}
	stride, height, _ = resultListMetrics(671 - 86)
	if stride != 40 || height != 33 {
		t.Fatalf("regular layout changed: got stride %d and height %d", stride, height)
	}
}
