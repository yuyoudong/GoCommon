package standardization

import "context"

type Driven interface {
	GetDataElementDetailByCode(ctx context.Context, value ...string) ([]*DataResp, error)
	GetStandardMapByCode(ctx context.Context, value ...string) (map[string]*DataResp, error)
	GetDataElementDetailByID(ctx context.Context, value ...string) ([]*DataResp, error)
	GetStandardMapByID(ctx context.Context, value ...string) (map[string]*DataResp, error)
	GetStandardDict(ctx context.Context, ids []string) (data map[string]DictResp, err error) //码表ids批量获取码表信息
	// 删除标准文件
	DeleteStandFile(ctx context.Context, standFileID string) error
	GetStandardFiles(ctx context.Context, ids ...string) (data map[string]RuleResp, err error)
	GetStandardRule(ctx context.Context, ids []string) (data map[string]RuleResp, err error) //编码规则ids批量获取编码规则信息
}

const (
	IDType   = 1
	CodeType = 2
)

type GetDataElementDetailReq struct {
	IDS   string `query:"ids"`
	Codes string `query:"codes"`
}

type DataResp struct {
	ID            string `json:"id"`             // 标准id
	Code          string `json:"code"`           // 标准code
	NameCn        string `json:"name_cn"`        // 标准中文名
	NameEn        string `json:"name_en"`        // 标准英文名
	DataType      int    `json:"data_type"`      // 数据类型
	DataTypeName  string `json:"data_type_name"` // 数据类型名称
	DataLength    int    `json:"data_length"`    // 数据长度
	DataPrecision *int   `json:"data_precision"` // 数据精度
	DataRange     string `json:"data_range"`     // 值域
	StdType       int    `json:"std_type"`       // 制定依据
	StdTypeName   string `json:"std_type_name"`
	State         string `json:"state"`
	Deleted       bool   `json:"deleted"`
	DictID        string `json:"dict_id"`      // 码表id
	DictNameCN    string `json:"dict_name_cn"` // 码表中文名称
	DictNameEN    string `json:"dict_name_en"` // 码表英文名称
	DictState     string `json:"dict_state"`   // 码表状态
	DictDeleted   bool   `json:"dict_deleted"` // 码表状态
	RuleID        string `json:"rule_id"`      // 编码规则id
	RuleName      string `json:"rule_name"`    // 编码规则中文名称

}

type StandardDictResp struct {
	Code        string     `json:"code"`
	Description string     `json:"description"`
	Data        []DictResp `json:"data"`
}

type DictResp struct {
	ID      string `json:"id"`
	NameZh  string `json:"ch_name"`
	NameEN  string `json:"en_name"`
	State   string `json:"state"`
	Deleted bool   `json:"deleted"`
}

type StandardRuleResp struct {
	Code        string     `json:"code"`
	Description string     `json:"description"`
	Data        []RuleResp `json:"data"`
}

type RuleResp struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	State   string `json:"state"`
	Deleted bool   `json:"deleted"`
}
