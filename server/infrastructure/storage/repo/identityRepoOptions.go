package repo

import (
	"context"
	"errors"

	"Noviterra/server/domain/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type IdentityRepository struct {
	db *gorm.DB
}

func NewIdentityRespository(repoConfig RepoConfig, field string) *IdentityRepository {
	return &IdentityRepository{
		db: NewDB(repoConfig, field),
	}
}

func (ir *IdentityRepository) InsertUsersAccount(ctx context.Context,
	userAccount model.UserAccount, userInfo model.UserInfo) error {
	// 使用事务保证两张表结果保持一致
	return ir.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 插入用户信息表
		err := tx.Create(&userInfo).Error
		if err != nil {
			return err
		}

		// 插入账号表
		err = tx.Create(&userAccount).Error
		if err != nil {
			return err
		}

		return nil
	})
}

func (ir *IdentityRepository) GetUserIDByEmail(ctx context.Context, email string) (string, error) {
	var u model.UserAccount
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Where("email = ?", email).Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return u.ID, nil
}

func (ir *IdentityRepository) GetUserEmailByID(ctx context.Context, id string) (string, error) {
	var u model.UserAccount
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Where("id = ?", id).Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return u.Email, nil
}

// UpdateUsersAccount 解拉黑不支持 以结构体方式传入 不能设置零值
func (ir *IdentityRepository) UpdateUsersAccount(ctx context.Context,
	userAccount model.UserAccount) error {
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Where("id = ?", userAccount.ID).
		Updates(userAccount).Error
	if err != nil {
		return err
	}
	return nil
}

// UpdateUsersStatus 修改用户账号的状态
// 修复UpdateUsersAccount修复解封操作失效
// 结构体->map 支持批量传入操作
func (ir *IdentityRepository) UpdateUsersStatus(ctx context.Context,
	account map[string]int) error {
	if len(account) == 0 {
		return nil
	}
	group := make(map[int][]string, 2) // 0 与 1
	for id, status := range account {
		group[status] = append(group[status], id)
	}

	return ir.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for status, ids := range group {
			if err := tx.Model(&model.UserAccount{}).
				Where("id IN ?", ids).
				Update("status", status).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// 存储RefreshToken Create->Upset 有则更新 无则创建
func (ir *IdentityRepository) InsertUserToken(ctx context.Context,
	userToken model.UserRefreshToken) error {
	err := ir.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}}, // 主键
			DoUpdates: clause.AssignmentColumns([]string{
				"refresh_token", "expire_at", "updated_at", // 更新字段 不更新created_at
			}),
		}).
		Create(&userToken).Error

	if err != nil {
		return err
	}
	return nil
}

func (ir *IdentityRepository) GetUserPasswordByID(ctx context.Context, id string) (string, error) {
	var u model.UserAccount
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Where("id = ?", id).
		Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return u.Password, nil
}

func (ir *IdentityRepository) CheckIDExists(ctx context.Context, id string) (bool, error) {
	var u model.UserAccount
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Select("id").
		Where("id = ?", id).
		Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (ir *IdentityRepository) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	var u model.UserAccount
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Select("email").
		Where("email = ?", email).
		Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// RotateUserToken 仅轮换当前有效凭证，防止退出或已轮换的凭证再次刷新。
func (ir *IdentityRepository) RotateUserToken(ctx context.Context, oldToken string, userToken model.UserRefreshToken) (bool, error) {
	result := ir.db.WithContext(ctx).Model(&model.UserRefreshToken{}).
		Where("id = ? AND BINARY refresh_token = ? AND expire_at > ?", userToken.ID, oldToken, userToken.UpdatedAt).
		Updates(map[string]any{
			"refresh_token": userToken.RefreshToken,
			"updated_at":    userToken.UpdatedAt,
			"expire_at":     userToken.ExpireAt,
		})
	return result.RowsAffected == 1, result.Error
}

// RevokeUserToken 按原始凭证撤销；不误删同一用户随后登录或轮换的凭证。
func (ir *IdentityRepository) RevokeUserToken(ctx context.Context, id, token string) error {
	return ir.db.WithContext(ctx).Where("id = ? AND BINARY refresh_token = ?", id, token).
		Delete(&model.UserRefreshToken{}).Error
}

func (ir *IdentityRepository) RevokeAllUserTokens(ctx context.Context, id string) error {
	return ir.db.WithContext(ctx).Where("id = ?", id).Delete(&model.UserRefreshToken{}).Error
}

// 获取用户账号状态
func (ir *IdentityRepository) GetUserAccountStatus(ctx context.Context, id string) (int, error) {
	var u model.UserAccount
	err := ir.db.WithContext(ctx).
		Model(&model.UserAccount{}).
		Where("id = ?", id).
		Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return -1, nil
		}
		return -1, err
	}
	return u.Status, nil
}

// 获取用户身份
func (ir *IdentityRepository) GetUserRole(ctx context.Context, id string) (int, error) {
	var u model.UserInfo
	err := ir.db.WithContext(ctx).
		Model(&model.UserInfo{}).
		Where("id = ?", id).
		Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return -1, nil
		}
		return -1, err
	}
	return u.Role, nil
}
