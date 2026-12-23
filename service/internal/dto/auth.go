package dto

// AuthRequest 鉴权请求参数
type AuthRequest struct {
	AppKey    string `form:"app_key" json:"app_key"`
	AppSecret string `form:"app_secret" json:"app_secret"`
}
