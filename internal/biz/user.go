package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

type User struct {
	ID 			int64
	Name 		string
	Email 		string
	Password 	string
	Status 		string
}

type UserRepo interface {
	Create(ctx context.Context, user *User) (*User, error)
	Update(ctx context.Context, user *User) (*User, error)
	Delete(ctx context.Context, id int64) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type UserUsecase struct {
	repo UserRepo
	log *log.Helper
}

func NewUserUsecase(repo UserRepo, logger log.Logger) *UserUsecase {
	return &UserUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

func (uc *UserUsecase) CreateUser(ctx context.Context, user *User) (*User, error) {
	u := &User{
		Name: user.Name,
		Email: user.Email,
		Password: user.Password,
		Status: user.Status,
	}
	return uc.repo.Create(ctx, u)
}

func (uc *UserUsecase) UpdateUser(ctx context.Context, update_user *User) (*User, error) {
	user, err := uc.repo.GetByID(ctx, update_user.ID)
	if err != nil {
		return nil, err
	}

	if update_user.Name != "" {
		user.Name = update_user.Name
	}
	if update_user.Email != "" {
		user.Email = update_user.Email
	}
	if update_user.Password != "" {
		user.Password = update_user.Password
	}
	if update_user.Status != "" {
		user.Status = update_user.Status
	}


	return uc.repo.Update(ctx, user)
}

func (uc *UserUsecase) DeleteUser(ctx context.Context, id int64) (*User, error) {
	user, error := uc.repo.GetByID(ctx, id)
	if error != nil {
		return nil, error
	}

	user.Status = "deleted"
	return uc.repo.Update(ctx, user)
}

func (uc *UserUsecase) GetUserByID(ctx context.Context, id int64) (*User, error) {
	user, error := uc.repo.GetByID(ctx, id)
	if error != nil {
		return nil, error
	}
	return user, nil
}