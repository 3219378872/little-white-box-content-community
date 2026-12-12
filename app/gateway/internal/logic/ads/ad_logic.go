package ads

import (
	"strconv"
	"strings"

	"esx/app/ad/rpc/adservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// ListAds 按十进制字符串游标分页列出当前广告主的广告。
func (l *Logic) ListAds(req *types.ListAdsReq) (*types.ListAdsResp, error) {
	userID, err := l.userID()
	if err != nil {
		return nil, err
	}
	var cursor int64
	if strings.TrimSpace(req.Cursor) != "" {
		cursor, err = strconv.ParseInt(req.Cursor, 10, 64)
		if err != nil || cursor < 0 {
			return nil, errx.NewWithCode(errx.ParamError)
		}
	}
	if req.PageSize < 0 || req.PageSize > 50 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	resp, err := l.svcCtx.AdService.ListAds(l.ctx, &adservice.ListAdsReq{UserId: userID, Cursor: cursor, PageSize: req.PageSize})
	if err != nil {
		return nil, l.rpcError(err, "AdService.ListAds")
	}
	out := &types.ListAdsResp{Ads: []types.AdItem{}, HasMore: resp.GetHasMore()}
	if resp.GetNextCursor() > 0 {
		out.NextCursor = strconv.FormatInt(resp.GetNextCursor(), 10)
	}
	for _, ad := range resp.GetAds() {
		out.Ads = append(out.Ads, adItem(ad))
	}
	return out, nil
}

// CreateAd 创建广告并自动送审（ADS-011）。
func (l *Logic) CreateAd(req *types.CreateAdReq) (*types.AdResp, error) {
	userID, err := l.userID()
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.AdService.CreateAd(l.ctx, &adservice.CreateAdReq{
		UserId: userID, IdempotencyKey: req.IdempotencyKey,
		Input: &adservice.AdInput{
			Title: req.Title, Body: req.Body, Cta: req.Cta, LandingUrl: req.LandingUrl, MediaIds: req.MediaIds,
			Market: req.Market, Industry: req.Industry, StartMs: req.StartMs, EndMs: req.EndMs,
		},
	})
	if err != nil {
		return nil, l.rpcError(err, "AdService.CreateAd")
	}
	return &types.AdResp{Ad: adItem(resp.GetAd())}, nil
}

// GetAd 读取当前广告主的一条广告；归属由广告服务校验。
func (l *Logic) GetAd(req *types.GetAdReq) (*types.AdResp, error) {
	userID, err := l.userID()
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.AdService.GetAd(l.ctx, &adservice.GetAdReq{UserId: userID, AdId: req.AdId})
	if err != nil {
		return nil, l.rpcError(err, "AdService.GetAd")
	}
	return &types.AdResp{Ad: adItem(resp.GetAd())}, nil
}

// UpdateAd 编辑产生新 revision；审核期间继续投放上一过审版本（ADS-011、ADS-013）。
func (l *Logic) UpdateAd(req *types.UpdateAdReq) (*types.AdResp, error) {
	userID, err := l.userID()
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.AdService.UpdateAd(l.ctx, &adservice.UpdateAdReq{
		UserId: userID, AdId: req.AdId, ExpectedRevision: req.ExpectedRevision, IdempotencyKey: req.IdempotencyKey,
		Input: &adservice.AdInput{
			Title: req.Title, Body: req.Body, Cta: req.Cta, LandingUrl: req.LandingUrl, MediaIds: req.MediaIds,
			Market: req.Market, Industry: req.Industry, StartMs: req.StartMs, EndMs: req.EndMs,
		},
	})
	if err != nil {
		return nil, l.rpcError(err, "AdService.UpdateAd")
	}
	return &types.AdResp{Ad: adItem(resp.GetAd())}, nil
}

// HideAd 隐藏广告（ADS-026）：已认证用户按用户；匿名用户按会话，不使用 anonymousId。
func (l *Logic) HideAd(req *types.HideAdReq) (*types.AdActionResp, error) {
	userID, _ := jwtx.GetOptionalUserIdFromContext(l.ctx)
	sessionID := strings.TrimSpace(req.SessionId)
	if req.AdId <= 0 || (userID <= 0 && sessionID == "") || len(sessionID) > 128 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if userID < 0 {
		userID = 0
	}
	if _, err := l.svcCtx.AdService.HideAd(l.ctx, &adservice.HideAdReq{UserId: userID, SessionId: sessionID, AdId: req.AdId}); err != nil {
		return nil, l.rpcError(err, "AdService.HideAd")
	}
	return &types.AdActionResp{Ok: true}, nil
}

// ReportAd 举报广告（ADS-030）：生成投后复审任务并对举报人隐藏（ADS-026）；匿名用户按会话识别。
func (l *Logic) ReportAd(req *types.ReportAdReq) (*types.ReportAdResp, error) {
	userID, _ := jwtx.GetOptionalUserIdFromContext(l.ctx)
	sessionID := strings.TrimSpace(req.SessionId)
	if req.AdId <= 0 || (userID <= 0 && sessionID == "") || len(sessionID) > 128 || len(req.Reason) > 32 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if userID < 0 {
		userID = 0
	}
	resp, err := l.svcCtx.AdService.ReportAd(l.ctx, &adservice.ReportAdReq{
		UserId: userID, SessionId: sessionID, AdId: req.AdId, Reason: strings.TrimSpace(req.Reason),
	})
	if err != nil {
		return nil, l.rpcError(err, "AdService.ReportAd")
	}
	return &types.ReportAdResp{Counted: resp.GetCounted()}, nil
}

// AppealAd 对被拒或被下线的 revision 申诉，每个 revision 一次（ADS-014）。
func (l *Logic) AppealAd(req *types.AppealAdReq) (*types.AdResp, error) {
	userID, err := l.userID()
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.AdService.AppealAd(l.ctx, &adservice.AppealAdReq{
		UserId: userID, AdId: req.AdId, IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, l.rpcError(err, "AdService.AppealAd")
	}
	return &types.AdResp{Ad: adItem(resp.GetAd())}, nil
}

// adItem 把广告视图映射为 REST 结构；仅在存在已过审版本时输出 Approved。
func adItem(ad *adservice.AdView) types.AdItem {
	if ad == nil {
		return types.AdItem{PolicyCodes: []string{}}
	}
	item := types.AdItem{
		AdId: ad.GetAdId(), Revision: ad.GetRevision(), ApprovedRevision: ad.GetApprovedRevision(),
		ReviewStatus: ad.GetReviewStatus(), ServingStatus: ad.GetServingStatus(), PolicyCodes: nonNil(ad.GetPolicyCodes()),
		Latest: adContent(ad.GetLatest()), StartMs: ad.GetStartMs(), EndMs: ad.GetEndMs(), Eligible: ad.GetEligible(),
		UpdatedAtMs: ad.GetUpdatedAtMs(), PauseReason: ad.GetPauseReason(),
		Appealable: ad.GetAppealable(), AppealedRevision: ad.GetAppealedRevision(),
	}
	if ad.GetApproved() != nil {
		approved := adContent(ad.GetApproved())
		item.Approved = &approved
	}
	return item
}

// adContent 把一个广告版本的内容映射为 REST 结构；nil 返回带空媒体列表的零值。
func adContent(content *adservice.AdContent) types.AdContentItem {
	out := types.AdContentItem{Media: []types.AdMediaItem{}}
	if content == nil {
		return out
	}
	out.Title, out.Body, out.Cta = content.GetTitle(), content.GetBody(), content.GetCta()
	out.LandingUrl, out.LandingDomain = content.GetLandingUrl(), content.GetLandingDomain()
	out.Market, out.Language, out.Industry = content.GetMarket(), content.GetLanguage(), content.GetIndustry()
	out.AdvertiserName, out.Revision = content.GetAdvertiserName(), content.GetRevision()
	for _, m := range content.GetMedia() {
		out.Media = append(out.Media, types.AdMediaItem{MediaId: m.GetMediaId(), Sha256: m.GetSha256(), PublicUrl: m.GetPublicUrl()})
	}
	return out
}
