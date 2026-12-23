package email

import (
	"fmt"

	"gin-web.github.com/global"
	"gopkg.in/gomail.v2"
)

type SMTPInfo struct {
	Host     string
	Port     int
	IsSSL    bool
	Username string
	Password string
	From     string
}

type Email struct {
	*SMTPInfo
}

func NewEmail(info *SMTPInfo) *Email {
	return &Email{info}
}

func (e *Email) SendEmail(to []string, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", e.From)
	m.SetHeader("To", to...)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	// gomail 按端口自动选择加密方式：465 走 SSL/TLS，587 走 STARTTLS，
	// 并使用系统证书链校验证书，不再跳过校验。
	dialer := gomail.NewDialer(e.Host, e.Port, e.Username, e.Password)
	return dialer.DialAndSend(m)

}

// Send 使用全局邮件配置发送邮件。
// 调用方只需传入收件人、主题和正文，配置自动取自 global.EmailSetting。
func Send(to []string, subject, body string) error {
	if global.EmailSetting == nil {
		return fmt.Errorf("email: 邮件配置未初始化")
	}
	m := NewEmail(&SMTPInfo{
		Host:     global.EmailSetting.Host,
		Port:     global.EmailSetting.Port,
		IsSSL:    global.EmailSetting.IsSSL,
		Username: global.EmailSetting.Username,
		Password: global.EmailSetting.Password,
		From:     global.EmailSetting.From,
	})
	return m.SendEmail(to, subject, body)
}
