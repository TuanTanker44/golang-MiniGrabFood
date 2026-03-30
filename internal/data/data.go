package data

import (
	"golang-MiniGrabFood/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo)

// Data .
type Data struct {
	DB *gorm.DB
	Log *log.Helper
}

// NewData .
func NewData(c *conf.Data) (*Data, func(), error) {
	dsn := 
	cleanup := func() {
		log.Info("closing the data resources")
	}
	return &Data{}, cleanup, nil
}
