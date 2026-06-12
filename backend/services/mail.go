package services

import (
	"crypto/rand"
	"math/big"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

// 生成 6 位随机验证码
func GenerateVerificationCode() string { //它不接收任何参数，但返回一个 string 类型的值（即 6 位验证码）写法就是这样
	code := "" //定义一个字符串变量 code，初始值为空。
	for i := 0; i < 6; i++ {
		num, _ := rand.Int(rand.Reader, big.NewInt(10)) //生成一个 [0,9] 之间的随机整数。rand.Int使用 rand.Reader 生成一个 big.Int 类型的随机数。下划线表示可能出现错误，一般不会

		code += strconv.Itoa(int(num.Int64())) //num.Int64() 把 num 转换成 int64 类型。
		//strconv.Itoa()把整数转换成字符串。
	}
	return code
}

// 发送验证码邮件
func SendEmail(to, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("MAIL_FROM_ADDRESS"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(
		os.Getenv("MAIL_HOST"),
		465,
		os.Getenv("MAIL_USERNAME"),
		os.Getenv("MAIL_PASSWORD"),
	)

	return d.DialAndSend(m)
}
