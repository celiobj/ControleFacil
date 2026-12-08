package model

import "time"

type EventInput struct {
	Type        Optional[string]
	Title       Optional[string]
	Description Optional[string]
	EventDate   Optional[time.Time]
}

type ChecklistItemCreateInput struct {
	Phase             Optional[string]
	Stage             Optional[string]
	Task              Optional[string]
	Responsible       Optional[string]
	ResponsibleUserID Optional[string]
	DueDate           Optional[time.Time]
	Notes             Optional[string]
}

type ChecklistItemUpdateInput struct {
	Status            Optional[string]
	Responsible       Optional[string]
	ResponsibleUserID Optional[string]
	DueDate           Optional[time.Time]
	Notes             Optional[string]
}

type RegularizationInput struct {
	Status      Optional[string]
	StartedAt   Optional[time.Time]
	CompletedAt Optional[time.Time]
	Notes       Optional[string]
}

type RegularizationTaskCreateInput struct {
	Category          Optional[string]
	Title             Optional[string]
	Description       Optional[string]
	Responsible       Optional[string]
	ResponsibleUserID Optional[string]
	DueDate           Optional[time.Time]
	Cost              Optional[string]
	Notes             Optional[string]
}

type RegularizationTaskUpdateInput struct {
	Category          Optional[string]
	Title             Optional[string]
	Description       Optional[string]
	Responsible       Optional[string]
	ResponsibleUserID Optional[string]
	DueDate           Optional[time.Time]
	Cost              Optional[string]
	Notes             Optional[string]
	Status            Optional[string]
}

type PossessionInput struct {
	Status           Optional[string]
	OccupationStatus Optional[string]
	PossessionDate   Optional[time.Time]
	KeyReceivedDate  Optional[time.Time]
	InspectionDate   Optional[time.Time]
	Notes            Optional[string]
}
