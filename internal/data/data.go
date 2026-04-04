package data

import (
	"fmt"
	"golang-MiniGrabFood/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo, NewUserRepo)

// Data .
type Data struct {
	DB *gorm.DB
	Log *log.Helper
}

// NewData .
func NewData(c *conf.Data) (*Data, func(), error) {
	cleanup := func() {
		log.Info("closing the data resources")
	}

	dbConfig := c.Database

	fmt.Printf("Database Config: %+v\n", dbConfig)

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Dbname,
		dbConfig.Sslmode,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, cleanup, err
	}
	// if err := db.AutoMigrate(&User{}); err != nil {
	// 	return nil, cleanup, err
	// }
	return &Data{DB: db}, cleanup, nil
}
