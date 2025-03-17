package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view"
	"encoding/json"
	"github.com/jinzhu/copier"
	"time"
)

func (d *DrivenImpl) GetExploreReport(ctx context.Context, id string) (*driven.ExploreReportResp, error) {
	urlStr := d.baseURL + "/api/data-view/v1/form-view/explore-report"
	args := struct {
		ID string `query:"id"`
	}{
		ID: id,
	}
	resp, err := base.GET[*driven.ExploreReportResp](ctx, d.httpClient, urlStr, args)
	return resp, err
}

func (d *DrivenImpl) GetViewBusinessUpdateTime(ctx context.Context, id string) (*driven.GetBusinessUpdateTimeResp, error) {
	urlStr := d.baseURL + "/api/data-view/v1/form-view/:id/business-update-time"
	args := struct {
		ID string `uri:"id"`
	}{
		ID: id,
	}
	resp, err := base.GET[*driven.GetBusinessUpdateTimeResp](ctx, d.httpClient, urlStr, args)
	return resp, err
}

// QueryViewExplore 查询整理探查结果
func (d *DrivenImpl) QueryViewExplore(ctx context.Context, formViewID string) (*driven.ViewExploreDetail, error) {
	exploreResult := &driven.ViewExploreDetail{}
	//step1:查询探查结果
	exportDetail, err := d.GetExploreReport(ctx, formViewID)
	if err != nil {
		return exploreResult, err
	}
	copier.Copy(exploreResult, exportDetail.Overview)
	if exploreResult.ConsistencyScore != nil {
		*exploreResult.ConsistencyScore *= float64(100)
	}
	if exploreResult.CompletenessScore != nil {
		*exploreResult.CompletenessScore *= float64(100)
	}
	if exploreResult.AccuracyScore != nil {
		*exploreResult.AccuracyScore *= float64(100)
	}
	if exploreResult.StandardizationScore != nil {
		*exploreResult.StandardizationScore *= float64(100)
	}
	if exploreResult.UniquenessScore != nil {
		*exploreResult.UniquenessScore *= float64(100)
	}
	//step2: 接下来解析及时性
	if len(exportDetail.ExploreViewDetails) <= 0 {
		return exploreResult, nil
	}
	var ruleResult *driven.RuleResult
	for _, ruleInfo := range exportDetail.ExploreViewDetails {
		if ruleInfo.Dimension != "timeliness" {
			continue
		}
		ruleResult = ruleInfo
	}
	if ruleResult == nil {
		return exploreResult, nil
	}
	//查询最后更修时间，确定及时性
	lastUpdateTimeInfo, err := d.GetViewBusinessUpdateTime(ctx, formViewID)
	if err != nil {
		return exploreResult, nil
	}
	ruleConfig := &driven.RuleConfig{}
	if err = json.Unmarshal([]byte(ruleResult.Result), &ruleConfig); err != nil {
		return exploreResult, nil
	}
	if ruleConfig.UpdatePeriod == nil {
		return exploreResult, nil
	}
	updateTime, err := time.Parse(base.LOCAL_TIME_MS_FORMAT, lastUpdateTimeInfo.BusinessUpdateTime)
	if err != nil {
		return exploreResult, nil
	}
	var latestTime time.Time
	switch *ruleConfig.UpdatePeriod {
	case "day":
		latestTime = time.Now().AddDate(0, 0, -1)
	case "week":
		latestTime = time.Now().AddDate(0, 0, -7)
	case "month":
		latestTime = time.Now().AddDate(0, -1, 0)
	case "quarter":
		latestTime = time.Now().AddDate(0, -3, 0)
	case "half_a_year":
		latestTime = time.Now().AddDate(0, -6, 0)
	case "year":
		latestTime = time.Now().AddDate(1, 0, 0)
	}
	if updateTime.After(latestTime) {
		score := float64(100)
		exploreResult.TimelinessScore = &score
	}
	if exploreResult.TimelinessScore != nil {
		*exploreResult.TimelinessScore *= float64(100)
	}

	return exploreResult, nil
}
