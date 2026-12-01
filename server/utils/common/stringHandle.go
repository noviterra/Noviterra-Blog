package common

import (
	"fmt"
	"net"
)

type StringHandle struct {
}

func NewStringHandle() *StringHandle {
	return &StringHandle{}
}

// BuildBaseURL 传入url的各个部分组装为完整的url
func (sh *StringHandle) BuildBaseURL(scheme, host string, port int) string {
	if _, _, err := net.SplitHostPort(host); err == nil {
		return scheme + "://" + host
	}
	return fmt.Sprintf("%s://%s:%d", scheme, host, port)
}
