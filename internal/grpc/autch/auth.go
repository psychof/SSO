package authgrpc

import (
	"context"
	"errors"
	"fmt"

	"github.com/psychof/SSO/internal/services"
	"github.com/psychof/SSO/internal/storage"

	ssov1 "github.com/psychof/protos/gen/go/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	emptyValue = 0
)

type serverApi struct {
	ssov1.UnimplementedAuthServer
	auth Auth
}

type Auth interface {
	LoginUser(ctx context.Context, email string, password string, app_id int64) (string, string, error)
	RegisterNewUser(ctx context.Context, user_email string, user_login string, user_name string, user_password string) (int64, error)
	RefreshTokens(ctx context.Context, refresh_token string, user_id int64, app_id int64) (string, string, error)
	RegisterApp(ctx context.Context, app_name string, app_secret []byte) (int64, error)
	LogoutUser(ctx context.Context, refresh_token string) (bool, error)
}

// Регистрация обработчика для сервера
func RegisterServerApi(gRPC *grpc.Server, auth Auth) {
	ssov1.RegisterAuthServer(gRPC, &serverApi{auth: auth})
}

func (s *serverApi) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {

	if err := s.ValidateLogin(ctx, req); err != nil {
		return nil, err
	}

	AccesToken, RefreshToken, err := s.auth.LoginUser(ctx, req.GetUserEmail(), req.GetUserPassword(), int64(req.GetAppId()))

	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			return nil, status.Error(codes.InvalidArgument, "Invalid Argumen")
		}
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &ssov1.LoginResponse{AccesToken: AccesToken, RefreshToken: RefreshToken}, nil
}

func (s *serverApi) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {

	if err := s.ValidateRegister(ctx, req); err != nil {
		return nil, err
	}

	userID, err := s.auth.RegisterNewUser(ctx, req.GetUserEmail(), req.GetUserLogin(), req.GetUserName(), req.GetUserPassword())

	if err != nil {
		if errors.Is(err, storage.ErrUserExists) {
			return nil, status.Error(codes.AlreadyExists, "User already exists")
		}
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &ssov1.RegisterResponse{UserId: int64(userID)}, nil
}

func (s *serverApi) RefreshToken(ctx context.Context, req *ssov1.RefreshTokenRequest) (*ssov1.RefreshTokenResponse, error) {

	accesToken, refreshToken, err := s.auth.RefreshTokens(ctx, req.GetRefreshToken(), req.GetUserId(), req.GetAppId())

	fmt.Print(req.GetRefreshToken(), req.GetUserId(), req.GetAppId())

	if err != nil {
		if errors.Is(err, storage.ErrorTokenExpired) {
			// logOut()
			return nil, fmt.Errorf("TOKEN_EXPIRED")
		}
		return nil, fmt.Errorf("INVALID_REFRESH_SESSION")
	}

	return &ssov1.RefreshTokenResponse{RefreshToken: refreshToken, AccesToken: accesToken}, nil
}

func (s *serverApi) RegisterApp(ctx context.Context, req *ssov1.RegistereAppRequest) (*ssov1.RegisterAppResponse, error) { // сделать доступ только администраторам и тд

	app_id, err := s.auth.RegisterApp(ctx, req.GetName(), req.GetSecret())
	if err != nil {
		return nil, fmt.Errorf("Error register app")
	}

	return &ssov1.RegisterAppResponse{AppId: app_id}, nil
}

//log out

func (s *serverApi) Logout(ctx context.Context, req *ssov1.LogoutRequest) (*ssov1.LogoutResponse, error) {
	ok, err := s.auth.LogoutUser(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, fmt.Errorf("Error logout user")
	}
	return &ssov1.LogoutResponse{Ok: ok}, nil
}

// todo
func (s *serverApi) ValidateLogin(ctx context.Context, req *ssov1.LoginRequest) error {

	return nil
}

func (s *serverApi) ValidateRegister(ctx context.Context, req *ssov1.RegisterRequest) error {

	return nil
}
