package model

type AcquisitionInput struct {
	PropertyID           Optional[string]
	PurchasePrice        DecimalInput
	PurchaseDate         Optional[string]
	AuctioneerCommission DecimalInput
	OwnResourcesAmount   DecimalInput
	FGTSAmount           DecimalInput
	FinancingAmount      DecimalInput
	OtherResourcesAmount DecimalInput
	AcquisitionDate      Optional[string]
	PaymentDate          Optional[string]
	PaymentMethod        Optional[string]
	Status               Optional[string]
	Source               Optional[string]
	Notes                Optional[string]
}

type PartnerInput struct {
	Type     Optional[string]
	Name     Optional[string]
	Document Optional[string]
	Email    Optional[string]
	Phone    Optional[string]
	Company  Optional[string]
	Notes    Optional[string]
}

type PartnerFilters struct {
	Type         string
	TypeProvided bool
	Search       string
}

type AuctionInput struct {
	PropertyID          Optional[string]
	AuctioneerPartnerID Optional[string]
	BrokerPartnerID     Optional[string]
	Auctioneer          Optional[string]
	Broker              Optional[string]
	Portal              Optional[string]
	ProcessNumber       Optional[string]
	AppraisalValue      DecimalInput
	MinimumValue        DecimalInput
	AuctionValue        DecimalInput
	AuctionDate         Optional[string]
	AcquisitionDate     Optional[string]
	Notes               Optional[string]
}

type ExpenseInput struct {
	PropertyID          Optional[string]
	Category            Optional[string]
	Status              Optional[string]
	FinancialCategory   Optional[string]
	RenovationID        Optional[string]
	ContractorPartnerID Optional[string]
	Description         Optional[string]
	Amount              DecimalInput
	Date                Optional[string]
	ReceiptPath         Optional[string]
	Contractor          Optional[string]
	Notes               Optional[string]
}

type RenovationInput struct {
	PropertyID        Optional[string]
	Description       Optional[string]
	Supplier          Optional[string]
	PlannedAmount     DecimalInput
	ContractedAmount  DecimalInput
	ActualAmount      DecimalInput
	SupplierPartnerID Optional[string]
	StartDate         Optional[string]
	EndDate           Optional[string]
	Status            Optional[string]
}

type SaleInput struct {
	PropertyID     Optional[string]
	BuyerPartnerID Optional[string]
	Buyer          Optional[string]
	SaleAmount     DecimalInput
	SaleDate       Optional[string]
	Brokerage      DecimalInput
	Taxes          DecimalInput
	Notes          Optional[string]
}
