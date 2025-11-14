package apis

import (
	"fmt"
	"github.com/samber/lo"
	"strings"
)

var mrs = newMenuResourceStore()

type MenuResourceStore struct {
	menuResources     []*MenuResource
	menuResourcesDict map[string]*MenuResource
	menuKeyLanDict    map[string]string
	actionToOperation map[string]string
}

type MenuResource struct {
	Path     string `json:"path"`
	Method   string `json:"method"`
	Action   string `json:"action"`
	Resource string `json:"resource"`
}

func newMenuResourceStore() *MenuResourceStore {
	return &MenuResourceStore{
		menuResources: make([]*MenuResource, 0),
		menuKeyLanDict: lo.SliceToMap(menuKeySlice, func(item []string) (string, string) {
			return item[0], item[1]
		}),
		menuResourcesDict: make(map[string]*MenuResource),
		actionToOperation: map[string]string{
			"管理": "manage",
			"查看": "display",
		},
	}
}

func Append(d *MenuResource) {
	mrs.menuResources = append(mrs.menuResources, d)
	mrs.menuResourcesDict[d.ID()] = d
}

func (p *MenuResource) ID() string {
	return fmt.Sprintf("%s%s", p.Path, p.Method)
}

// GetMenuResourceKey  查询接口的key，operation
func GetMenuResourceKey(path, method string) (string, []string, string) {
	key := fmt.Sprintf("%s%s", path, method)
	ms, ok := mrs.menuResourcesDict[key]
	if !ok {
		return "", nil, ""
	}
	msCN := strings.Split(ms.Resource, ",")
	msEN := lo.Times(len(msCN), func(index int) string {
		return mrs.menuKeyLanDict[msCN[index]]
	})
	//转换下operation
	operation, ok := mrs.actionToOperation[ms.Action]
	if !ok {
		return "", nil, ""
	}
	return ms.Resource, msEN, operation
}

var menuKeySlice = [][]string{
	{"数据目录", "DataCatalog"},
}
