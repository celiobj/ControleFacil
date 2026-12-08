package model

type DashboardSummary struct {
	TotalInvested     float64              `json:"totalInvested"`
	TotalSold         float64              `json:"totalSold"`
	AccumulatedProfit float64              `json:"accumulatedProfit"`
	ProjectedProfit   float64              `json:"projectedProfit"`
	AverageROI        float64              `json:"averageRoi"`
	PropertyCount     int                  `json:"propertyCount"`
	ByStatus          map[string]int       `json:"byStatus"`
	Operations        []DashboardOperation `json:"operations"`
}

type DashboardOperation struct {
	PropertyID      string  `json:"propertyId"`
	Code            string  `json:"code"`
	Title           string  `json:"title"`
	CostTotal       float64 `json:"costTotal"`
	Sale            float64 `json:"sale"`
	NetProfit       float64 `json:"netProfit"`
	ROI             float64 `json:"roi"`
	ProjectedProfit float64 `json:"projectedProfit"`
	SaleDate        *string `json:"saleDate,omitempty"`
}

type ExpenseGroup struct {
	Category string            `json:"category"`
	Status   string            `json:"status"`
	Sum      ExpenseGroupSum   `json:"_sum"`
	Count    ExpenseGroupCount `json:"_count"`
}

type ExpenseGroupSum struct {
	Amount string `json:"amount"`
}

type ExpenseGroupCount struct {
	ID int64 `json:"id"`
}
