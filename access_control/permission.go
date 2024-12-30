package access_control

// 追加额外的访问权限控制
func AddExtraAccessControl(userRoles []string, entry *AccessControl) (res *AccessControlRes) {
	infoResourceCatalogAccessControl := &InfoResourceCatalogAccessControl{
		InfoResourceCatalogFrontEnd: 1,
	}
	for _, role := range userRoles {
		if role != TCSystemMgm {
			infoResourceCatalogAccessControl.InfoResourceCatalogAudit = 1
		}
		if role == TCDataOperationEngineer || role == TCDataDevelopmentEngineer {
			infoResourceCatalogAccessControl.InfoResourceCatalogCataloging = 1
		}
	}
	res = new(AccessControlRes)
	res.Task = entry.Task
	res.Normal = &normalAccess{
		Normal:                           entry.Normal,
		InfoResourceCatalogAccessControl: *infoResourceCatalogAccessControl,
	}
	return
}

type AccessControlRes struct {
	AccessControl
	Normal *normalAccess `json:"normal"`
}

type normalAccess struct {
	Normal
	InfoResourceCatalogAccessControl
}

type InfoResourceCatalogAccessControl struct {
	InfoResourceCatalogFrontEnd   uint8 `json:"info_resource_catalog_frontend"`   // 信息资源目录前台（数据服务超市）
	InfoResourceCatalogCataloging uint8 `json:"info_resource_catalog_cataloging"` // 信息资源目录编目
	InfoResourceCatalogAudit      uint8 `json:"info_resource_catalog_audit"`      // 信息资源目录审核 // [/]
}
