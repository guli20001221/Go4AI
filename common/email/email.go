package email

import (
	"GopherAI/config"
	"fmt"

	"gopkg.in/gomail.v2"
)

const (
	CodeMsg     = "GopherAI 验证码如下（2 分钟内有效）："
	UserNameMsg = "GopherAI 账号信息如下，请妥善保存，后续可使用账号或邮箱登录："
)

func SendCaptcha(email, code, msg string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", config.GetConfig().EmailConfig.Email)
	m.SetHeader("To", email)
	m.SetHeader("Subject", "来自 GopherAI 的通知")
	m.SetBody("text/plain", msg+" "+code)

	d := gomail.NewDialer("smtp.qq.com", 587, config.GetConfig().EmailConfig.Email, config.GetConfig().EmailConfig.Authcode)
	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("DialAndSend err %v:\n", err)
		return err
	}

	fmt.Printf("send mail success\n")
	return nil
}
