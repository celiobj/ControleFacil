package model

type ScenarioInput struct {
	Name             Optional[string]
	SalePrice        DecimalInput
	BrokeragePercent DecimalInput
	BrokerageAmount  DecimalInput
	Taxes            DecimalInput
	OtherSaleCosts   DecimalInput
	Status           Optional[string]
	Notes            Optional[string]
}
