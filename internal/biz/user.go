package biz

import (
	"context"
	"time"
)

type User struct {
	ID 			int64		`gorm:"primaryKey;autoIncrement"`
	Name 		string		`gorm:"name"`
	Email 		string		`gorm:"email"`
	Password 	string		`gorm:"password"`
	Status 		string		`gorm:"status"`	
	Role 		string		`gorm:"role"`
	Created_at 	time.Time		`gorm:"created_at"`
	Updated_at 	time.Time		`gorm:"updated_at"`
}

type UserRepo interface {
	Create(ctx context.Context, user *User) (*User, error)
	Update(ctx context.Context, user *User) (*User, error)
	Delete(ctx context.Context, id int64) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
}

type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo,}
}

func (uc *UserUsecase) CreateUser(ctx context.Context, user *User) (*User, error) {
	u := &User{
		Name: user.Name,
		Email: user.Email,
		Password: user.Password,
		Status: user.Status,
		Role: user.Role,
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
	if update_user.Role != "" {
		user.Role = update_user.Role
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

func (uc *UserUsecase) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUsecase) GetAllUsers(ctx context.Context) ([]*User, error) {
	users, err := uc.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return users, nil
}