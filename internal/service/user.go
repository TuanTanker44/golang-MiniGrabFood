package service

import (
	"context"

	v1 "golang-MiniGrabFood/api/user/v1"
	"golang-MiniGrabFood/internal/biz"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserService struct {
	v1.UnimplementedUserServiceServer

	uc *biz.UserUsecase
}

// constructor
func NewUserService(uc *biz.UserUsecase) *UserService {
	return &UserService{uc: uc,}
}

func (s *UserService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserResponse, error) {
	user, err := s.uc.CreateUser(ctx, &biz.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateUserResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Status: user.Status,
		Role: user.Role,
		CreatedAt: timestamppb.New(user.Created_at),
	}, nil
}

func (s *UserService) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.GetUserDetailResponse, error) {
	user, err := s.uc.UpdateUser(ctx, &biz.User{
		ID:       req.Id,
		Name:     *req.Name,
		Email:    *req.Email,
		Status:   *req.Status,
		Role:     *req.Role,
	})
	if err != nil {
		return nil, err
	}
	return &v1.GetUserDetailResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Status: user.Status,
		Role: user.Role,
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, req *v1.DeleteUserRequest) (*v1.GetUserDetailResponse, error) {
	user, err := s.uc.DeleteUser(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetUserDetailResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Status: user.Status,
		Role: user.Role,
	}, nil
}

func (s *UserService) GetUserById(ctx context.Context, req *v1.GetUserByIdRequest) (*v1.GetUserDetailResponse, error) {
	user, err := s.uc.GetUserByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetUserDetailResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Status: user.Status,
		Role: user.Role,
	}, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, req *v1.GetUserByEmailRequest) (*v1.GetUserDetailResponse, error) {
	user, err := s.uc.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	return &v1.GetUserDetailResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Status: user.Status,
		Role: user.Role,
	}, nil
}

func (s *UserService) GetAllUsers(ctx context.Context, _ *emptypb.Empty) (*v1.ListUsersResponse, error) {
	users, err := s.uc.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}

	var response []*v1.GetUserResponse
	for _, user := range users {
		response = append(response, &v1.GetUserResponse{
			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		})
	}

	return &v1.ListUsersResponse{
		Users: response,
	}, nil
}
