package validate

import (
	"errors"
	"net"
	"strings"
)

type ThirdpartyValidate struct{}

func NewThirdpartyValidate() *ThirdpartyValidate { return &ThirdpartyValidate{} }

// ValidateIP 空值表示由高德定位当前主机。IP 定位接口只支持公网 IPv4。
func (v *ThirdpartyValidate) ValidateIP(ip string) (string, error) {
	if ip == "" {
		return "", nil
	}
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed.To4() == nil || !parsed.IsGlobalUnicast() || parsed.IsPrivate() {
		return "", errors.New("客户端 IP 需要是公网 IPv4 地址！")
	}
	return parsed.String(), nil
}
