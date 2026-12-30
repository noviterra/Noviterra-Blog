package repo

import (
	"context"
	"errors"
	"fmt"

	"Noviterra/server/domain/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(repoConfig RepoConfig, field string) *UserRepository {
	return &UserRepository{
		db: NewDB(repoConfig, field),
	}
}

func (ur *UserRepository) UpdateUsersInfo(userInfo model.UserInfo) error {
	err := ur.db.Model(&model.UserInfo{}).Where("id = ?", userInfo.ID).Updates(userInfo).Error
	if err != nil {
		return err
	}
	return nil
}

func (ur *UserRepository) GetUserInfoByID(id string) (*model.UserInfo, error) {
	var userInfo model.UserInfo
	err := ur.db.Model(&model.UserInfo{}).
		Where("id = ? AND is_deleted = ?", id, false).
		Take(&userInfo).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &userInfo, nil
}

// 获取用户全部信息
func (ur *UserRepository) GetAllUsersInfo(size, page int) ([]model.UserInfo, int64, error) {
	var userList []model.UserInfo
	var total int64

	// 统计总数
	if err := ur.db.Model(&model.UserInfo{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := ur.db.
		Order("id ASC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&userList).Error
	if err != nil {
		return nil, 0, err
	}
	if len(userList) == 0 {
		return userList, total, nil
	}
	ids := make([]string, 0, len(userList))
	for _, user := range userList {
		ids = append(ids, user.ID)
	}
	var accounts []model.UserAccount
	if err := ur.db.Select("id", "status").Where("id IN ?", ids).Find(&accounts).Error; err != nil {
		return nil, 0, err
	}
	blacklisted := make(map[string]bool, len(accounts))
	for _, account := range accounts {
		blacklisted[account.ID] = account.Status == model.AccountBlacklisted
	}
	for i := range userList {
		userList[i].IsBlacklisted = blacklisted[userList[i].ID]
	}
	return userList, total, nil
}

// GetAllUserID 获取全部用户ID
func (ur *UserRepository) GetAllUserID(ctx context.Context) ([]string, int64, error) {
	var ids []string
	var total int64

	if err := ur.db.Model(&model.UserInfo{}).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取用户数量失败：%w", err)
	}

	if err := ur.db.WithContext(ctx).
		Model(model.UserInfo{}).
		Where("is_deleted = ?", 0).
		Select("id").
		Find(&ids).Error; err != nil {
		return nil, 0, fmt.Errorf("获取用户ID列表失败：%w", err)
	}

	return ids, total, nil
}

// 获取用户密码
func (ur *UserRepository) GetUserPassword(id string) (string, error) {
	var u model.UserAccount
	err := ur.db.Model(&model.UserAccount{}).Where("id = ?", id).Take(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return u.Password, nil
}

// GetUserInfoInComment 得到展示在评论区中的用户信息
func (ur *UserRepository) GetUserInfoInComment(ctx context.Context, userIDs []string) (map[string]model.CommentSpeaker, error) {
	if len(userIDs) == 0 {
		return map[string]model.CommentSpeaker{}, nil
	}

	var speakerInfo []model.CommentSpeaker
	if err := ur.db.WithContext(ctx).
		Model(&model.UserInfo{}).
		Select([]string{"id", "name", "avatar"}).
		Where("id IN ? AND is_deleted = ?", userIDs, false).
		Find(&speakerInfo).Error; err != nil {
		return nil, err
	}

	// 转换为map[<userID>]<UserInfo>
	result := make(map[string]model.CommentSpeaker, len(speakerInfo))
	for _, speaker := range speakerInfo {
		result[speaker.ID] = speaker
	}

	return result, nil
}

// GetUserRole 查询有效用户的角色，供内部审核逻辑复用。
func (ur *UserRepository) GetUserRole(ctx context.Context, id string) (int, error) {
	var role int
	result := ur.db.WithContext(ctx).
		Model(&model.UserInfo{}).
		Where("id = ? AND is_deleted = ?", id, false).
		Limit(1).
		Pluck("role", &role)
	if result.RowsAffected == 0 {
		return model.RoleUser, nil
	}
	return role, result.Error
}
