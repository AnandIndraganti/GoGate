package logger

import "go.uber.org/zap"

var L *zap.SugaredLogger

func Init() error {
	base, err := zap.NewProduction(zap.WithCaller(false))
	if err != nil {
		return err
	}
	L = base.Sugar()
	return nil
}
