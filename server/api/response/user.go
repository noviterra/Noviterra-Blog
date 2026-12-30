package response

import (
	"net/http"

	types "Noviterra/server/api/dto/user"
	"Noviterra/server/rpc/user/types/userrpc"

	"github.com/gin-gonic/gin"
)

func apiSelfLinks(links []*userrpc.SelfLink) []types.SelfLink {
	result := make([]types.SelfLink, 0, len(links))
	for _, item := range links {
		result = append(result, types.SelfLink{
			LinkName: item.GetLinkName(),
			Link:     item.GetLink(),
		})
	}

	return result
}

func ServerOwner(c *gin.Context, hostID string) {
	write(c, http.StatusOK, types.GetHostIDResponse{
		HostID: hostID,
		Resp:   success("站主ID返回成功！"),
	})
}

func PublicUserInfo(c *gin.Context, rep *userrpc.UserInfoResponse) {
	resp := new(types.PublicUserInfoResponse)

	data := rep.GetData()
	resp.Info = types.PublicUserInfo{
		ID:               data.GetID(),
		Role:             int(data.GetRole()),
		Username:         data.GetUserName(),
		Avatar:           data.GetAvatar(),
		Age:              int(data.GetAge()),
		Gender:           int(data.GetGender()),
		SelfIntroduction: data.GetSelfIntroduction(),
		SelfLink:         apiSelfLinks(data.GetSelfLink()),
	}

	resp.Info.Province, resp.Info.City = rep.Province, rep.City
	resp.Resp = success("用户资料加载完成")

	write(c, http.StatusOK, resp)
}

func FailPublicUserInfo(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.PublicUserInfoResponse{
		Resp: result(msg, status, code),
	})
}

func BatchUserInfo(c *gin.Context, rep *userrpc.GetMoreUsersInfoResponse) {
	resp := new(types.BatchUserInfoResponse)

	// 用户信息字段映射
	resp.Users = make([]types.UserInfo, 0)
	for _, userInfo := range rep.UsersInfo {
		user := types.UserInfo{
			ID:               userInfo.ID,
			Role:             int(userInfo.Role),
			IsBlacklisted:    userInfo.IsBlacklisted,
			Username:         userInfo.UserName,
			Email:            userInfo.Email,
			Avatar:           userInfo.Avatar,
			Gender:           int(userInfo.Gender),
			Age:              int(userInfo.Age),
			SelfIntroduction: userInfo.SelfIntroduction,
			SelfLink:         apiSelfLinks(userInfo.SelfLink),
		}
		resp.Users = append(resp.Users, user)
	}

	resp.Total = rep.Total

	resp.Resp = success("用户信息获取成功！")

	write(c, http.StatusOK, resp)
}

func FailBatchUserInfo(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.BatchUserInfoResponse{
		Resp: result(msg, status, code),
	})
}

func UserInfo(c *gin.Context, rep *userrpc.UserInfoResponse) {
	var weather []types.WeatherInfo
	for _, day := range rep.GetWeathers() {
		weather = append(weather, types.WeatherInfo{
			Date:         day.GetDate(),
			Week:         day.GetWeek(),
			Dayweather:   day.GetDayweather(),
			Daytemp:      day.GetDaytemp(),
			Daywind:      day.GetDaywind(),
			Daypower:     day.GetDaypower(),
			Nightweather: day.GetNightweather(),
			Nighttemp:    day.GetNighttemp(),
			Nightwind:    day.GetNightwind(),
			Nightpower:   day.GetNightpower(),
		})
	}

	data := rep.GetData()
	write(c, http.StatusOK, types.UserInfoResponse{
		Info: types.UserInfo{
			ID:               data.GetID(),
			Age:              int(data.GetAge()),
			Email:            data.GetEmail(),
			Avatar:           data.GetAvatar(),
			Gender:           int(data.GetGender()),
			SelfIntroduction: data.GetSelfIntroduction(),
			SelfLink:         apiSelfLinks(data.GetSelfLink()),
			Role:             int(data.GetRole()),
			Username:         data.GetUserName(),
			Province:         rep.GetProvince(),
			City:             rep.GetCity(),
			Weathers:         weather,
		},
		Resp: success("个人信息加载完成！"),
	})
}

func FailUserInfo(c *gin.Context, msg string, status, code int) {
	write(c, http.StatusOK, types.UserInfoResponse{
		Resp: result(msg, status, code),
	})
}
