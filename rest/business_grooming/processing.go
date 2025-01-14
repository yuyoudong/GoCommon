package business_grooming

type TableNameCheckResp struct {
	Name   string `json:"name"`
	Repeat bool   `json:"repeat"`
}
type DataTableFieldInfo struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	RawType     string `json:"rawType"`
	OrigType    string `json:"origType"`
}
