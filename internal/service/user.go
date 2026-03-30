package service

import (
	"context"

	v1 "golang-MiniGrabFood/api/user/v1"
	"golang-MiniGrabFood/internal/biz"
)

type UserService struct {
	v1.UnimplementedUserServiceServer

	// uc *biz.UserUseCase
}

// constructor
func NewUserService(uc *biz.UserUseCase) *UserService {
	return &UserService{
		uc: uc,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserResponse, error) {
    return &v1.CreateUserResponse{}, nil
}
func (s *UserService) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.GetUserResponse, error) {
    return &v1.GetUserResponse{}, nil
}
func (s *UserService) DeleteUser(ctx context.Context, req *v1.DeleteUserRequest) (*v1.GetUserResponse, error) {
    return &v1.GetUserResponse{}, nil
}
func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserResponse, error) {
    return &v1.GetUserResponse{}, nil
}
