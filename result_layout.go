package main

const (
	resultRowCount = 6
	resultRowTop   = 245
	resultRowGap   = 3
	resultNavGap   = 8
	resultNavInset = 41
)

// resultListMetrics keeps all six entries on the same page during resize.
// At the smallest supported client height, tighter rows still leave room
// for their single line of text and cannot intersect the page buttons.
func resultListMetrics(panelBottom int) (stride, height, navTop int) {
	navTop = panelBottom - resultNavInset
	stride = min(40, (navTop-resultNavGap-resultRowTop+resultRowGap)/resultRowCount)
	height = min(33, stride-resultRowGap)
	return
}
