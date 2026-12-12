package login

import (
	"esx/app/gateway/internal/logic/rpcx"
	gatewaymiddleware "esx/app/gateway/internal/middleware"
	"esx/app/user/rpc/userservice"
	"esx/pkg/validator"

	"esx/app/gateway/internal/types"
)

// SendVerifyCode 透传客户端 IP，供用户服务按 IP 频控验证码发送。
func (l *Logic) SendVerifyCode(req *types.SendVerifyCodeReq) (resp *types.SendVerifyCodeResp, err error) {
	// 校验手机号是否合法
	err = validator.ValidatePhone(req.Phone)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.UserService.SendVerifyCode(l.ctx, &userservice.SendVerifyCodeReq{
		Phone:    req.Phone,
		Type:     req.Type,
		ClientIp: gatewaymiddleware.ClientIPFromContext(l.ctx),
	})

	if err != nil {
		return nil, rpcx.Error(l.Logger, "UserService.SendVerifyCode", err)
	}
	return &types.SendVerifyCodeResp{}, nil
}
