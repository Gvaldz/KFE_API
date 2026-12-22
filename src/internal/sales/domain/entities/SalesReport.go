package entities

type SalesReport struct {
	From         string
	To           string
	TotalUnits   int32
	TotalRevenue float64
	Products     []ProductReportItem
}

func NewSalesReport(from, to string, totalUnits int32, totalRevenue float64, products []ProductReportItem) *SalesReport {
	return &SalesReport{
		From:         from,
		To:           to,
		TotalUnits:   totalUnits,
		TotalRevenue: totalRevenue,
		Products:     products,
	}
}