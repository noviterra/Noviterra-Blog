package validate

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type identityValidate interface {
	ValidateUserID(userID string) (string, error)
}
type ArticleValidate struct {
	identityValidate
}

func NewArticleValidate(identityValidate identityValidate) *ArticleValidate {
	return &ArticleValidate{
		identityValidate,
	}
}

const (
	TitleMaxLen       = 100
	InformationMaxLen = 200
	ContentMaxLen     = 50000
	TagMaxNumber      = 5
	TagMaxLen         = 20
	PageMinLen        = 1
	PageSizeMinLen    = 5
	PageSizeMaxLen    = 15
	QueryMaxLen       = 20
	MinCategoryLen    = 2
	MaxCategoryLen    = 10
	MaxFileSize       = 5 << 20
)

var (
	ErrSnowFlakeIDInvalid      = errors.New("ID格式错误！")
	ErrArticleTitleEmpty       = errors.New("标题为空！")
	ErrTitleOutRange           = errors.New("标题超出限制字数！")
	ErrArticleInformationEmpty = errors.New("简介为空！")
	ErrInformationOutRange     = errors.New("简介超出字数限制！")
	ErrArticleContentEmpty     = errors.New("文章正文为空！")
	ErrContentOutRange         = errors.New("文章正文超出字数限制！")
	ErrTagsOutNumberRange      = errors.New("标签个数超出限制！")
	ErrTagEmpty                = errors.New("标签为空！")
	ErrTagOutRange             = errors.New("标签内容超出限制！")
	ErrTagDuplicated           = errors.New("标签重复出现！")
	ErrPageOutRange            = errors.New("页数大小超出范围！")
	ErrQueryEmpty              = errors.New("查询参数为空")
	ErrQueryOutRange           = errors.New("查询参数超出了范围")
	ErrCategoryOutRange        = errors.New("文章类别超出了限制")
	errCategoryUnKnown         = errors.New("设置的文章类别不合法")
)

type InputValidateArticle struct {
	Title       string
	Information string
	Content     string
	Category    string
	Tags        []string
}

type OutputValidateArticle struct {
	Title       string
	Information string
	Content     string
	Category    string
	Tags        []string
}

// ValidateArticle 校验文章
func (av *ArticleValidate) ValidateArticle(in InputValidateArticle) (OutputValidateArticle, error) {
	title, err := av.CheckTitle(in.Title)
	if err != nil {
		return OutputValidateArticle{}, err
	}

	information, err := av.CheckInformation(in.Information)
	if err != nil {
		return OutputValidateArticle{}, err
	}

	content, err := av.CheckContent(in.Content)
	if err != nil {
		return OutputValidateArticle{}, err
	}

	tags, err := av.CheckTags(in.Tags)
	if err != nil {
		return OutputValidateArticle{}, err
	}

	category, err := av.CheckCategory(in.Category)
	if err != nil {
		return OutputValidateArticle{}, err
	}

	return OutputValidateArticle{
		Title:       title,
		Information: information,
		Content:     content,
		Tags:        tags,
		Category:    category,
	}, nil
}

type InputValidateUserArticleList struct {
	UserID   string
	Page     int32
	PageSize int32
}

type OuputValidateUserArticleList struct {
	UserID   string
	Page     int
	PageSize int
}

func (av *ArticleValidate) ValidateUserArticleList(in InputValidateUserArticleList) (OuputValidateUserArticleList, error) {
	page, pageSize, err := av.ValidatePage(in.Page, in.PageSize)
	if err != nil {
		return OuputValidateUserArticleList{}, err
	}

	userID, err := av.ValidateUserID(in.UserID)
	if err != nil {
		return OuputValidateUserArticleList{}, err
	}

	return OuputValidateUserArticleList{
		Page:     page,
		PageSize: pageSize,
		UserID:   userID,
	}, nil
}

const (
	epoch          = int64(1735689600000)
	timestampShift = 22
	workerIDShift  = 15
	maxWorkID      = 127
)

// ValidateSnowID 校验雪花生成器生产的ID 如文章ID、评论ID
func (av *ArticleValidate) ValidateSnowID(id int64) (int64, error) {
	if id <= 0 {
		return 0, ErrSnowFlakeIDInvalid
	}

	timestamp := id >> timestampShift
	if timestamp < 0 { // 时间戳不能早于epoch 即timestamp<0则表示该ID不是本项目生产
		return 0, ErrSnowFlakeIDInvalid
	}

	// 时间戳不能超过当前时间
	now := time.Now().UnixMilli()
	if epoch+timestamp > now+1000 {
		return 0, ErrSnowFlakeIDInvalid
	}

	// 提取wokerID并检查范围
	wokerID := (id >> workerIDShift) & maxWorkID
	if wokerID < 0 || wokerID > maxWorkID {
		return 0, ErrSnowFlakeIDInvalid
	}

	return id, nil
}

// ValidatePage 校验page、size
func (av *ArticleValidate) ValidatePage(page, pageSize int32) (int, int, error) {
	pg := int(page)
	pgs := int(pageSize)
	if pg >= PageMinLen && pgs >= PageSizeMinLen && pgs <= PageSizeMaxLen {
		return pg, pgs, nil
	}
	return 0, 0, ErrPageOutRange
}

// ValidateQuery 校验searchArticle.go中的参数query 返回一个模糊匹配字符串
func (av *ArticleValidate) ValidateQuery(query string) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return "", ErrQueryEmpty
	}
	if utf8.RuneCountInString(query) > QueryMaxLen {
		return "", ErrQueryOutRange
	}

	like := "%" + query + "%"
	return like, nil
}

// CheckTitle 校验标题
func (av *ArticleValidate) CheckTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", ErrArticleTitleEmpty
	}
	if utf8.RuneCountInString(title) > TitleMaxLen {
		return "", ErrTitleOutRange
	}
	return title, nil
}

// CheckInformation 校验文章题记（主题介绍）
func (av *ArticleValidate) CheckInformation(information string) (string, error) {
	information = strings.TrimSpace(information)
	if information == "" {
		return "", ErrArticleInformationEmpty
	}
	if utf8.RuneCountInString(information) > InformationMaxLen {
		return "", ErrInformationOutRange
	}
	return information, nil
}

// CheckContent 校验文章正文
func (av *ArticleValidate) CheckContent(content string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", ErrArticleContentEmpty
	}
	if utf8.RuneCountInString(content) > ContentMaxLen {
		return "", ErrContentOutRange
	}
	return content, nil
}

// CheckTags 检查标签 返回去重、去空格后的字符串切片
func (av *ArticleValidate) CheckTags(tags []string) ([]string, error) {
	if len(tags) <= 0 || len(tags) > TagMaxNumber {
		return nil, ErrTagsOutNumberRange
	}
	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			return nil, ErrTagEmpty
		}
		if utf8.RuneCountInString(tag) > TagMaxLen {
			return nil, ErrTagOutRange
		}
		if _, dup := seen[tag]; dup {
			return nil, ErrTagDuplicated
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	return result, nil
}

var articleCategories = map[string]struct{}{
	"学习": {}, "生活": {}, "游戏": {}, "阅读": {}, "分享": {},
}

// CheckCategory 校验文章类别
func (av *ArticleValidate) CheckCategory(category string) (string, error) {
	category = strings.TrimSpace(category)
	if category == "" {
		return "学习", nil
	}
	categoryLen := utf8.RuneCountInString(category)
	if categoryLen < MinCategoryLen || categoryLen > MaxCategoryLen {
		return "", ErrCategoryOutRange
	}
	if _, ok := articleCategories[category]; !ok {
		return "", errCategoryUnKnown
	}
	return category, nil
}

// CheckArticleCover 校验封面文件名由file服务按当前操作者生成。
func (av *ArticleValidate) CheckArticleCover(cover, operatorID string) (string, error) {
	cover = strings.TrimSpace(cover)
	if cover == "" {
		return "", errors.New("封面传入为空！")
	}
	if utf8.RuneCountInString(cover) > 50 {
		return "", errors.New("封面文件名超出长度限制！")
	}

	operatorID, err := av.ValidateUserID(operatorID)
	if err != nil {
		return "", err
	}
	// file服务统一命名 article_cover_<操作者ID>_time_<毫秒>.jpg
	prefix := fmt.Sprintf("article_cover_%s_time_", operatorID)
	if !strings.HasPrefix(cover, prefix) || !strings.HasSuffix(cover, ".jpg") {
		return "", errors.New("封面文件名格式不正确！")
	}

	timestamp := strings.TrimSuffix(strings.TrimPrefix(cover, prefix), ".jpg")
	if timestamp == "" {
		return "", errors.New("封面文件名格式不正确！")
	}
	for _, char := range timestamp {
		if char < '0' || char > '9' {
			return "", errors.New("封面文件名格式不正确！")
		}
	}
	return cover, nil
}
