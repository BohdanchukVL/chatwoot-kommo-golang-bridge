package log

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New(env string) (*zap.SugaredLogger, error) {
	var config zap.Config
	if env == "prod" {
		config = zap.NewProductionConfig()
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return logger.Sugar(), nil
}

func MaskEmail(email string) string {
	if email == "" || len(email) < 3 {
		return "***"
	}
	return email[:1] + "***" + email[len(email)-1:]
}

func MaskPhone(phone string) string {
	if phone == "" || len(phone) < 4 {
		return "***"
	}
	return "***" + phone[len(phone)-4:]
}

func MaskTGID(tgID int64) string {
	if tgID == 0 {
		return "0"
	}
	s := string(rune(tgID))
	if len(s) < 4 {
		return "***"
	}
	return "***" + s[len(s)-4:]
}

