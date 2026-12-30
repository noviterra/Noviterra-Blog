package dto

// Response 是使用 errcode 的接口共用的业务状态。
type Response struct {
	Status  int    `json:"status"`
	Code    int    `json:"errcode"`
	Message string `json:"message"`
}

// CodeResponse 保留文件和助手接口约定的 code 字段。
type CodeResponse struct {
	Status  int    `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}
