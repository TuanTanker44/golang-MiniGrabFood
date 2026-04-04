package data

import (
	"context"

	"golang-MiniGrabFood/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

// NewUserRepo .
func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) Create(ctx context.Context, u *biz.User) (*biz.User, error) {
	user := &biz.User{
		Name: u.Name,
		Email: u.Email,
		Password: u.Password,
		Status: u.Status,
		Role: u.Role,
	}
	if err := r.data.DB.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) Update(ctx context.Context, u *biz.User) (*biz.User, error) {
	user, err := r.GetByID(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	user.Name = u.Name
	user.Email = u.Email
	user.Password = u.Password
	user.Status = u.Status
	user.Role = u.Role
	if err := r.data.DB.Save(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) Delete(ctx context.Context, id int64) (*biz.User, error) {
	user, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := r.data.DB.Delete(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) GetByID(ctx context.Context, id int64) (*biz.User, error) {
	user := &biz.User{}
	if err := r.data.DB.First(user, id).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*biz.User, error) {
	user := &biz.User{}
	if err := r.data.DB.Where("email = ?", email).First(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) GetAll(ctx context.Context) ([]*biz.User, error) {
	var users []*biz.User
	if err := r.data.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

