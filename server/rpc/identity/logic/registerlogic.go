package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"go.uber.org/zap"
)

type RegisterLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 注册账号
func (l *RegisterLogic) Register(in *identityrpc.RegisterRequest) (*identityrpc.Response, error) {

	resp := new(identityrpc.Response)
	// 参数校验 账号唯一性 邮箱是否使用 验证码是否正确 密码格式限制（大小写数字与字符） 两次输入密码是否一致
	// 验证码获取与校验
	verificationCode, err := l.svcCtx.NoticeCache.GetVerificationCode(l.ctx, in.Email, "register")
	if err != nil {
		l.Error("缓存操作失败：查询注册验证码失败",
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "缓存操作异常！",
			errcode.InternalError, errcode.GetAuthVerificationCodeFail)
	}
	if verificationCode == "" {
		l.Error("读取到的注册验证码为空",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "无效的验证码，请重新发送！",
			errcode.InternalError, errcode.VerificationCodeExpired)
	}
	if in.VerificationCode != verificationCode {
		l.Error("输入验证码与缓存验证码不同",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "验证码有误，请检查后重新输入！",
			errcode.InternalError, errcode.VerificationCodeInvalid)
	}

	// 账号查重
	idExist, err := l.svcCtx.IdentityRepository.CheckIDExists(l.ctx, in.ID)
	if err != nil {
		l.Error("数据库操作失败：校验用户账号是否存在失败",
			zap.Any("user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "数据库操作异常，请联系管理员！",
			errcode.InternalError, errcode.GetAuthInfoFail)
	}
	if idExist {
		l.Error("用户账号已存在",
			zap.Any("user-info", in.ID),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "账号重复，请检查后查询输入！",
			errcode.InternalError, errcode.AccountExists)
	}

	// 邮箱查重
	emailExist, err := l.svcCtx.IdentityRepository.CheckEmailExists(l.ctx, in.Email)
	if err != nil {
		l.Error("数据库操作失败：校验用户邮箱是否存在失败",
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "数据库操作异常，请联系管理员！",
			errcode.InternalError, errcode.GetAuthInfoFail)
	}
	if emailExist {
		l.Error("用户邮箱已被其他账号绑定",
			zap.Any("email", in.Email),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "该邮箱已绑定其他账号，请检查后重新注册！",
			errcode.InternalError, errcode.EmailExists)
	}

	// 密码校验
	if in.Password != in.VerifPassword {
		l.Error("两次输入的密码不一致",
			zap.Any("user-info", in.ID),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "两次密码输入不一致，请检查后重试！",
			errcode.InternalError, errcode.PasswordNotMatch)
	}
	_, err = validate.NewIdentityValidate().ValidatePasswordFormat(in.Password)
	if err != nil {
		l.Error("校验密码格式失败",
			zap.Any("user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "密码格式错误，请检查后重试！",
			errcode.InternalError, errcode.PasswordInvalidFormat)
	}

	// 密码加密
	hashPwd, err := l.svcCtx.Crypt.HashPassword(in.Password)
	if err != nil {
		l.Error("密码加密失败",
			zap.Any("user-info", in.ID),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "数据加密异常，请联系管理员！",
			errcode.InternalError, errcode.PasswordHashFail)
	}

	// 账号存储到数据库中 并且创建用户实例存入到数据库中
	userAccount := model.UserAccount{
		ID:       in.ID,
		Password: hashPwd,
		Email:    in.Email,
	}
	userInfo := model.UserInfo{
		ID:    in.ID,
		Name:  in.ID,
		Email: in.Email,
	}
	err = l.svcCtx.IdentityRepository.InsertUsersAccount(l.ctx, userAccount, userInfo)
	if err != nil {
		l.Error("数据库操作失败：用户账号存储失败",
			zap.Any("user-info", in.ID),
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
		return l.svcCtx.IdentityResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.RegisterFail)
	}

	// 注册成功后删除缓存中的验证码
	err = l.svcCtx.NoticeCache.DeleteVerificationCode(l.ctx, in.Email, "register")
	if err != nil { // 删除失败不返回错误 后续会有特殊处理
		l.Error("缓存操作失败：删除注册验证码失败",
			zap.Any("email", in.Email),
			zap.Any("error", err),
		)
	}

	l.Info("用户账号注册成功",
		zap.Any("user-info", in.ID),
		zap.Any("email", in.Email),
	)
	return l.svcCtx.IdentityResponse.SuccessResponse(resp, "账号注册成功！")
}
