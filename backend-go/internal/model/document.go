package model

type DocumentCreate struct {
	ID            string
	PropertyID    string
	Type          string
	Status        Optional[string]
	Title         string
	TitleProvided bool
	DocumentDate  Optional[string]
	Description   Optional[string]
	FileName      string
	FilePath      string
	MimeType      string
	FileSize      int64
}

type DocumentUpdate struct {
	Type         Optional[string] `json:"type"`
	Title        Optional[string] `json:"title"`
	Status       Optional[string] `json:"status"`
	DocumentDate Optional[string] `json:"documentDate"`
	Description  Optional[string] `json:"description"`
}

type DocumentRecord struct {
	ID           string  `json:"id"`
	PropertyID   string  `json:"propertyId"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
	Title        string  `json:"title"`
	FileName     *string `json:"fileName"`
	FilePath     *string `json:"filePath"`
	MimeType     *string `json:"mimeType"`
	FileSize     *int32  `json:"fileSize"`
	DocumentDate *string `json:"documentDate"`
}
