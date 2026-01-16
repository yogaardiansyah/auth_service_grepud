package utils

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendVerificationEmail(toEmail, code string) error {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	user := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASS")
	
	senderName := os.Getenv("SMTP_SENDER_NAME")
	if senderName == "" {
		senderName = user
	}

	subject := "Subject: Kode Verifikasi Food App\n"
	fromHeader := fmt.Sprintf("From: %s\n", senderName)
	toHeader := fmt.Sprintf("To: %s\n", toEmail)
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"

	body := fmt.Sprintf(`
		<html>
			<body style="font-family: Arial, sans-serif; padding: 20px;">
				<div style="background-color: #f4f4f4; padding: 20px; border-radius: 8px;">
					<h2 style="color: #333;">Verifikasi Akun</h2>
					<p>Terima kasih telah mendaftar. Gunakan kode berikut:</p>
					<h1 style="color: #0070f3; background: #fff; padding: 10px; display: inline-block;">%s</h1>
					<p>Kode berlaku selama 15 menit.</p>
				</div>
			</body>
		</html>
	`, code)

	msg := []byte(subject + fromHeader + toHeader + mime + body)
	addr := fmt.Sprintf("%s:%s", host, port)
	auth := smtp.PlainAuth("", user, password, host)

	return smtp.SendMail(addr, auth, user, []string{toEmail}, msg)
}
